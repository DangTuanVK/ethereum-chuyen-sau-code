// Giao dịch blob thật trên mạng thử: nộp lô cho hợp đồng RollupNho, kiểm tra điểm KZG, rút tiền.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/big"
	"time"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/kzg4844"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"
)

var ctx = context.Background()

func word(v *big.Int) []byte { return common.BigToHash(v).Bytes() }

func main() {
	n := mang.New()
	nonce := map[common.Address]uint64{}
	tip, cap := big.NewInt(1e9), big.NewInt(20e9)
	dyn := func(a common.Address, to *common.Address, v *big.Int, d []byte) types.TxData {
		k := nonce[a]
		nonce[a]++
		return &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: k, GasTipCap: tip, GasFeeCap: cap, Gas: 3e6, To: to, Value: v, Data: d}
	}
	c := hopdong.NewRollupNho()
	_, r := n.Send(mang.AliceKey, dyn(mang.Alice, nil, nil, common.FromHex(hopdong.RollupNhoMetaData.Bin)))
	addr := r.ContractAddress
	eth := func(x int64) *big.Int { return new(big.Int).Mul(big.NewInt(x), big.NewInt(params.Ether)) }
	n.Send(mang.AliceKey, dyn(mang.Alice, &addr, eth(10), c.PackDeposit()))

	// Trạng thái lớp 2: 4 tài khoản; Carol có 3 ETH ở vị trí 2.
	to := []common.Address{mang.Alice, mang.Bob, mang.Carol, mang.Bob}
	amt := []*big.Int{eth(4), eth(2), eth(3), eth(1)}
	var l [4]common.Hash
	for i := range l {
		l[i] = crypto.Keccak256Hash(word(big.NewInt(int64(i))), common.LeftPadBytes(to[i][:], 32), word(amt[i]))
	}
	a, b := crypto.Keccak256Hash(l[0][:], l[1][:]), crypto.Keccak256Hash(l[2][:], l[3][:])
	root := crypto.Keccak256Hash(a[:], b[:])

	// Dữ liệu lô: 10 byte mỗi giao dịch, 31 byte hữu ích mỗi phần tử trường.
	var blob kzg4844.Blob
	data := []byte{}
	for i := 0; i < 12697; i++ {
		data = binary.BigEndian.AppendUint64(append(data, byte(i%4), byte((i+1)%4)), uint64(i))
	}
	for i := 0; i*31 < len(data); i++ {
		copy(blob[32*i+1:32*i+32], data[i*31:min(len(data), (i+1)*31)])
	}
	com := mang.Must(kzg4844.BlobToCommitment(&blob))
	vh := common.Hash(kzg4844.CalcBlobHashV1(sha256.New(), &com))
	R, _ := new(big.Int).SetString("73eda753299d7d483339d80809a1d80553bda402fffe5bfeffffffff00000001", 16)
	z := common.BigToHash(new(big.Int).Mod(crypto.Keccak256Hash(vh[:], root[:]).Big(), R))
	proof, y, err := kzg4844.ComputeProof(&blob, kzg4844.Point(z))
	mang.Must(0, err)
	fmt.Printf("lô: %d byte dữ liệu, versioned hash %s...\n", len(data), vh.Hex()[:12])

	side := types.NewBlobTxSidecar(types.BlobSidecarVersion1, []kzg4844.Blob{blob}, []kzg4844.Commitment{com}, mang.Must(kzg4844.ComputeCellProofs(&blob)))
	u := uint256.MustFromBig
	submit := func(rt common.Hash, yy kzg4844.Claim) *types.Receipt {
		k := nonce[mang.Bob]
		nonce[mang.Bob]++
		tx := &types.BlobTx{ChainID: u(n.ChainID), Nonce: k, GasTipCap: u(tip), GasFeeCap: u(cap), Gas: 400000, To: addr, Data: c.PackSubmit(rt, yy, com[:], proof[:]), BlobFeeCap: u(big.NewInt(1e9)), BlobHashes: side.BlobHashes(), Sidecar: side}
		t, r := n.Send(mang.BobKey, tx)
		fmt.Printf("giao dịch loại %d: trạng thái %d, %d gas thực thi, %d blob gas, giá blob %v wei, %d byte khi truyền, %d byte trong khối\n", t.Type(), r.Status, r.GasUsed, r.BlobGasUsed, r.BlobGasPrice, t.Size(), t.WithoutBlobTxSidecar().Size())
		return r
	}
	submit(root, y)
	bad := y
	bad[31] ^= 1
	fmt.Print("y sai: ")
	submit(root, bad)
	fmt.Print("đổi gốc nhưng giữ bằng chứng cũ: ")
	submit(common.Hash{1}, y)

	wd := func(what string, i int64, v *big.Int) {
		path := [][32]byte{l[3], a}
		if i == 3 {
			path = [][32]byte{l[2], a}
		}
		before := mang.Must(n.BalanceAt(ctx, mang.Carol, nil))
		_, r := n.Send(mang.AliceKey, dyn(mang.Alice, &addr, nil, c.PackWithdraw(new(big.Int), big.NewInt(i), mang.Carol, v, path)))
		after := mang.Must(n.BalanceAt(ctx, mang.Carol, nil))
		d, _ := new(big.Rat).SetFrac(new(big.Int).Sub(after, before), eth(1)).Float64()
		fmt.Printf("%-34s trạng thái %d, %6d gas, Carol nhận %.0f ETH\n", what, r.Status, r.GasUsed, d)
	}
	wd("rút trước khi hết 7 ngày:", 2, amt[2])
	n.AdjustTime(7*24*time.Hour + time.Minute)
	wd("khai số tiền lớn hơn:", 2, eth(5))
	wd("Carol khai vị trí của Bob:", 3, amt[3])
	wd("rút đúng, sau 7 ngày:", 2, amt[2])
	wd("rút lần hai:", 2, amt[2])
}
