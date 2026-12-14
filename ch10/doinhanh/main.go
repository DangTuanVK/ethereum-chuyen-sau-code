// Đổi nhánh trong Geth: giao dịch ở nhánh cũ trở lại hàng đợi và được đưa vào nhánh mới.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	tip, fee := big.NewInt(1e9), big.NewInt(10e9)
	tk := hopdong.NewToken()
	_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 0, GasTipCap: tip, GasFeeCap: fee, Gas: 2e6,
		Data: append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...)})
	token := r.ContractAddress
	parent := mang.Must(n.HeaderByNumber(ctx, nil))

	logs := make(chan types.Log, 16)
	mang.Must(n.SubscribeFilterLogs(ctx, ethereum.FilterQuery{Addresses: []common.Address{token}}, logs))
	bal := func() *big.Int {
		return new(big.Int).SetBytes(mang.Must(n.CallContract(ctx, ethereum.CallMsg{To: &token, Data: tk.PackBalanceOf(mang.Bob)}, nil)))
	}
	show := func(t string, tx *types.Transaction) {
		h := mang.Must(n.HeaderByNumber(ctx, nil))
		where := "chưa có biên nhận"
		if r, err := n.TransactionReceipt(ctx, tx.Hash()); err == nil {
			where = fmt.Sprintf("trong khối %v (%s...)", r.BlockNumber, r.BlockHash.Hex()[:10])
		}
		_, pending, err := n.TransactionByHash(ctx, tx.Hash())
		fmt.Printf("%-34s đầu chuỗi %v (%s...), Bob có %3v token, giao dịch: %s, trong hàng đợi: %v\n", t, h.Number, h.Hash().Hex()[:10], bal(), where, err == nil && pending)
	}
	tx, _ := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 1, GasTipCap: tip, GasFeeCap: fee, Gas: 1e5, To: &token, Data: tk.PackTransfer(mang.Bob, big.NewInt(50))})
	show("nhánh cũ, sau khi chuyển 50 token", tx)

	if err := n.Fork(parent.Hash()); err != nil {
		panic(err)
	}
	show("quay về khối cha", tx)
	n.Commit()
	show("nhánh mới, khối thứ nhất", tx)
	n.Commit()
	show("nhánh mới, khối thứ hai", tx)
	for len(logs) > 0 {
		l := <-logs
		fmt.Printf("sự kiện Transfer: khối %d (%s...), bị hủy: %v\n", l.BlockNumber, l.BlockHash.Hex()[:10], l.Removed)
	}
}
