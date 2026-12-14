// Số liệu cho mục bài toán có lời giải của chương 4.
package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"math/big"
	"os"
	"strconv"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

func main() {
	ctx := context.Background()
	fmt.Println("== 1. giao dịch loại 4")
	token := crypto.CreateAddress(mang.Alice, 0)
	auth := mang.Must(types.SignSetCode(mang.BobKey, types.SetCodeAuthorization{ChainID: *uint256.NewInt(1), Address: token, Nonce: 0}))
	tx := mang.Must(types.SignNewTx(mang.AliceKey, types.LatestSignerForChainID(big.NewInt(1)), &types.SetCodeTx{ChainID: uint256.NewInt(1), Nonce: 7, GasTipCap: uint256.NewInt(1e9), GasFeeCap: uint256.NewInt(20e9), Gas: 60000, To: mang.Bob, AuthList: []types.SetCodeAuthorization{auth}}))
	raw := mang.Must(tx.MarshalBinary())
	fmt.Printf("%d byte %x\nhash %x\nhash ủy quyền %x người ủy quyền %s\n", len(raw), raw, tx.Hash(), auth.SigHash(), mang.Must(auth.Authority()))

	fmt.Println("== 2. hạch toán phí")
	n := mang.New()
	tk := hopdong.NewToken()
	tip, cap := big.NewInt(2e9), big.NewInt(10e9)
	_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: tip, GasFeeCap: cap, Gas: 2e6, Data: append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...)})
	addr := r.ContractAddress
	bal := func(a common.Address, b *big.Int) *big.Int { return mang.Must(n.BalanceAt(ctx, a, b)) }
	_, r = n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 1, GasTipCap: tip, GasFeeCap: cap, Gas: 100000, To: &addr, Data: tk.PackTransfer(mang.Bob, big.NewInt(70))})
	h := mang.Must(n.HeaderByNumber(ctx, r.BlockNumber))
	prev := new(big.Int).Sub(r.BlockNumber, big.NewInt(1))
	spent := new(big.Int).Sub(bal(mang.Alice, prev), bal(mang.Alice, r.BlockNumber))
	got := new(big.Int).Sub(bal(h.Coinbase, r.BlockNumber), bal(h.Coinbase, prev))
	u := new(big.Int).SetUint64(r.GasUsed)
	fmt.Println("base fee", h.BaseFee, "giá thực trả", r.EffectiveGasPrice, "gas", r.GasUsed)
	fmt.Println("Alice mất", spent, "bên tạo khối nhận", got, "bị đốt", new(big.Int).Mul(u, h.BaseFee), "cân bằng", new(big.Int).Add(got, new(big.Int).Mul(u, h.BaseFee)).Cmp(spent) == 0)
	// Giao dịch thất bại: Bob chuyển nhiều hơn số dư.
	_, r = n.Send(mang.BobKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: tip, GasFeeCap: cap, Gas: 100000, To: &addr, Data: tk.PackTransfer(mang.Carol, big.NewInt(500))})
	fmt.Println("Bob chuyển 500: trạng thái", r.Status, "gas", r.GasUsed, "nonce Bob", mang.Must(n.NonceAt(ctx, mang.Bob, nil)), "số sự kiện", len(r.Logs))

	fmt.Println("== 3. tự ủy quyền")
	for _, d := range []uint64{0, 1} {
		nonce := mang.Must(n.NonceAt(ctx, mang.Alice, nil))
		a := mang.Must(types.SignSetCode(mang.AliceKey, types.SetCodeAuthorization{ChainID: *uint256.MustFromBig(n.ChainID), Address: addr, Nonce: nonce + d}))
		_, r := n.Send(mang.AliceKey, &types.SetCodeTx{ChainID: uint256.MustFromBig(n.ChainID), Nonce: nonce, GasTipCap: uint256.MustFromBig(tip), GasFeeCap: uint256.MustFromBig(cap), Gas: 100000, To: mang.Carol, AuthList: []types.SetCodeAuthorization{a}})
		fmt.Printf("nonce giao dịch %d, nonce ủy quyền %d: gas %d, mã %x, nonce sau %d\n", nonce, nonce+d, r.GasUsed, mang.Must(n.CodeAt(ctx, mang.Alice, nil)), mang.Must(n.NonceAt(ctx, mang.Alice, nil)))
	}

	fmt.Println("== 4. kiểm nghiệm cách chọn phí tối đa trên khối thật")
	f := mang.Must(os.Open("ch04/ket-qua/basefee.csv"))
	rows := mang.Must(csv.NewReader(f).ReadAll())[1:]
	b := make([]float64, len(rows))
	for i, x := range rows {
		b[i] = mang.Must(strconv.ParseFloat(x[4], 64))
	}
	for _, c := range []float64{1, 1.05, 1.125, 1.25, 1.5, 2} {
		fmt.Printf("F = %.3f b:", c)
		for _, k := range []int{1, 5, 10, 25, 50} {
			ok, all := 0, 0
			for i := 0; i+k < len(b); i++ {
				all++
				good := true
				for j := 1; j <= k; j++ {
					good = good && b[i+j] <= c*b[i]
				}
				if good {
					ok++
				}
			}
			fmt.Printf("  k=%d %.1f%%", k, 100*float64(ok)/float64(all))
		}
		fmt.Println()
	}
}
