// Gửi các giao dịch gần hợp lệ vào hàng đợi của Geth và ghi lại thông báo lỗi.
package main

import (
	"bytes"
	"context"
	"fmt"
	"math/big"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	// Tài khoản D có đúng 0,001 ETH và nonce 0.
	key := mang.Must(crypto.ToECDSA(bytes.Repeat([]byte{0x48}, 32)))
	d := crypto.PubkeyToAddress(key.PublicKey)
	n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: big.NewInt(2e9), GasFeeCap: big.NewInt(10e9), Gas: 21000, To: &d, Value: big.NewInt(1e15)})
	h := mang.Must(n.HeaderByNumber(ctx, nil))
	fmt.Println("D", d, "số dư", mang.Must(n.BalanceAt(ctx, d, nil)), "base fee khối cuối", h.BaseFee)
	gwei := func(x float64) *big.Int { return big.NewInt(int64(x * 1e9)) }
	for _, c := range []struct {
		ten      string
		chain    *big.Int
		nonce    uint64
		tip, cap float64
		gas      uint64
		value    int64
		data     int
	}{
		{"A gas 20000", n.ChainID, 0, 1, 10, 20000, 1e14, 0},
		{"B 1000 byte, gas 40000", n.ChainID, 0, 1, 10, 40000, 0, 1000},
		{"C t = 5 > F = 2", n.ChainID, 0, 5, 2, 21000, 1e14, 0},
		{"D gas 100000, F = 10", n.ChainID, 0, 1, 10, 100000, 1e14, 0},
		{"E chuỗi khác", big.NewInt(11155111), 0, 1, 10, 21000, 1e14, 0},
		{"F gas 2^24+1", n.ChainID, 0, 0.00001, 0.00001, 1<<24 + 1, 0, 0},
		{"G nonce 2", n.ChainID, 2, 1, 10, 21000, 1e14, 0},
		{"H F = 0,1", n.ChainID, 0, 0.1, 0.1, 21000, 1e14, 0},
		{"I thay H, F = 10", n.ChainID, 0, 1, 10, 21000, 1e14, 0},
	} {
		tx := mang.Must(types.SignNewTx(key, types.LatestSignerForChainID(c.chain), &types.DynamicFeeTx{ChainID: c.chain, Nonce: c.nonce, GasTipCap: gwei(c.tip), GasFeeCap: gwei(c.cap), Gas: c.gas, To: &mang.Carol, Value: big.NewInt(c.value), Data: bytes.Repeat([]byte{0xff}, c.data)}))
		err := n.Client.SendTransaction(ctx, tx)
		n.Commit()
		r, _ := n.Client.TransactionReceipt(ctx, tx.Hash())
		fmt.Printf("%-24s lỗi: %v | vào khối: %v\n", c.ten, err, r != nil)
	}
	h = mang.Must(n.HeaderByNumber(ctx, nil))
	fmt.Println("nonce cuối", mang.Must(n.NonceAt(ctx, d, nil)), "base fee", h.BaseFee)
}
