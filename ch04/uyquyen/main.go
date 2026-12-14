// EIP-7702: tài khoản của Bob chạy mã gộp lời gọi; Alice trả phí hộ.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/holiman/uint256"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	u := uint256.MustFromBig
	tk, bc := hopdong.NewToken(), hopdong.NewGoiNhieu()
	fee := func() (*big.Int, *big.Int) { return big.NewInt(1e9), big.NewInt(20e9) }
	tip, cap := fee()
	create := func(nonce uint64, code []byte) common.Address {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: tip, GasFeeCap: cap, Gas: 2_000_000, Data: code})
		return r.ContractAddress
	}
	token := create(0, append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...))
	batch := create(1, common.FromHex(hopdong.GoiNhieuMetaData.Bin))
	n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 2, GasTipCap: tip, GasFeeCap: cap, Gas: 100000, To: &token, Data: tk.PackTransfer(mang.Bob, big.NewInt(100))})
	show := func(when string) {
		code := mang.Must(n.CodeAt(ctx, mang.Bob, nil))
		nonce := mang.Must(n.NonceAt(ctx, mang.Bob, nil))
		bal := new(big.Int).SetBytes(mang.Must(n.StorageAt(ctx, token, common.Hash{}, nil)))
		fmt.Printf("%-28s nonce Bob %d, mã Bob %x (tổng cung %v)\n", when, nonce, code, bal)
	}
	fmt.Println("token", token, "\nmã gộp", batch)
	show("trước khi ủy quyền:")

	// Bob ký ủy quyền; Alice gửi giao dịch và trả phí.
	auth := mang.Must(types.SignSetCode(mang.BobKey, types.SetCodeAuthorization{ChainID: *u(n.ChainID), Address: batch, Nonce: 0}))
	fmt.Printf("hash ủy quyền %x, người ủy quyền %s\n", auth.SigHash(), mang.Must(auth.Authority()))
	_, r := n.Send(mang.AliceKey, &types.SetCodeTx{ChainID: u(n.ChainID), Nonce: 3, GasTipCap: u(tip), GasFeeCap: u(cap), Gas: 100000, To: mang.Bob, AuthList: []types.SetCodeAuthorization{auth}})
	fmt.Println("giao dịch ủy quyền: trạng thái", r.Status, "gas", r.GasUsed)
	show("sau khi ủy quyền:")

	// Bob tự gọi tài khoản của mình để gộp hai lệnh chuyển token.
	calls := []hopdong.GoiNhieuCall{
		{To: token, Value: new(big.Int), Data: tk.PackTransfer(mang.Carol, big.NewInt(30))},
		{To: token, Value: new(big.Int), Data: tk.PackTransfer(mang.Alice, big.NewInt(20))},
	}
	_, r = n.Send(mang.BobKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 1, GasTipCap: tip, GasFeeCap: cap, Gas: 300000, To: &mang.Bob, Data: bc.PackExecute(calls)})
	fmt.Println("giao dịch gộp: trạng thái", r.Status, "gas", r.GasUsed, "số sự kiện", len(r.Logs))
	// Người khác gọi vào tài khoản Bob bị mã từ chối.
	_, r = n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 4, GasTipCap: tip, GasFeeCap: cap, Gas: 300000, To: &mang.Bob, Data: bc.PackExecute(calls)})
	fmt.Println("Alice gọi mã của Bob: trạng thái", r.Status)
	// Dùng lại ủy quyền cũ: giao dịch vẫn vào khối nhưng ủy quyền bị bỏ qua.
	_, r = n.Send(mang.AliceKey, &types.SetCodeTx{ChainID: u(n.ChainID), Nonce: 5, GasTipCap: u(tip), GasFeeCap: u(cap), Gas: 100000, To: mang.Carol, AuthList: []types.SetCodeAuthorization{auth}})
	fmt.Println("phát lại ủy quyền cũ: trạng thái", r.Status, "gas", r.GasUsed)
	show("sau khi phát lại:")
	// Hủy ủy quyền bằng địa chỉ 0.
	off := mang.Must(types.SignSetCode(mang.BobKey, types.SetCodeAuthorization{ChainID: *u(n.ChainID), Nonce: 2}))
	n.Send(mang.AliceKey, &types.SetCodeTx{ChainID: u(n.ChainID), Nonce: 6, GasTipCap: u(tip), GasFeeCap: u(cap), Gas: 100000, To: mang.Carol, AuthList: []types.SetCodeAuthorization{off}})
	show("sau khi hủy ủy quyền:")
}
