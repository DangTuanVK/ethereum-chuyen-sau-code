// Tính từng bước giao dịch mẫu của EIP-155.
package main

import (
	"fmt"
	"math/big"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

func main() {
	to := mang.Carol
	one := big.NewInt(1)
	fields := []any{uint64(9), big.NewInt(20e9), uint64(21000), to, big.NewInt(1e18), []byte{}}
	data := mang.Must(rlp.EncodeToBytes(append(fields[:6:6], one, uint(0), uint(0))))
	hash := crypto.Keccak256(data)
	fmt.Printf("dữ liệu ký: %x\nhash để ký: %x\n", data, hash)
	sig := mang.Must(crypto.Sign(hash, mang.AliceKey))
	r, s := new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:64])
	v := uint64(sig[64]) + 1*2 + 35
	fmt.Printf("r = %x\ns = %x\nbit chẵn lẻ = %d, v = %d\n", r, s, sig[64], v)
	raw := mang.Must(rlp.EncodeToBytes(append(fields[:6:6], v, r, s)))
	fmt.Printf("giao dịch (%d byte): %x\nhash giao dịch: %x\n", len(raw), raw, crypto.Keccak256(raw))

	var tx types.Transaction
	if err := tx.UnmarshalBinary(raw); err != nil {
		panic(err)
	}
	for _, id := range []int64{1, 11155111} {
		from, err := types.Sender(types.LatestSignerForChainID(big.NewInt(id)), &tx)
		fmt.Printf("xác minh trên chuỗi %d: người gửi %s, lỗi %v\n", id, from, err)
	}
	// Trước EIP-155: chỉ ký sáu trường, v là 27 hoặc 28.
	old := crypto.Keccak256(mang.Must(rlp.EncodeToBytes(fields)))
	osig := mang.Must(crypto.Sign(old, mang.AliceKey))
	otx := types.NewTx(&types.LegacyTx{Nonce: 9, GasPrice: big.NewInt(20e9), Gas: 21000, To: &to, Value: big.NewInt(1e18),
		V: big.NewInt(int64(osig[64]) + 27), R: new(big.Int).SetBytes(osig[:32]), S: new(big.Int).SetBytes(osig[32:64])})
	for _, id := range []int64{1, 11155111} {
		from, err := types.Sender(types.LatestSignerForChainID(big.NewInt(id)), otx)
		fmt.Printf("không có EIP-155, chuỗi %d: người gửi %s, lỗi %v\n", id, from, err)
	}
}
