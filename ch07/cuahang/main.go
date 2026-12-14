// Kịch bản: Alice bán 70 token cho Bob qua hợp đồng Shop, gọi bằng mã Go do abigen sinh ra.
package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	alice, bob := bind.NewKeyedTransactor(mang.AliceKey, n.ChainID), bind.NewKeyedTransactor(mang.BobKey, n.ChainID)
	mine := func(tx *types.Transaction, err error) *types.Receipt {
		mang.Must(0, err)
		n.Commit()
		return mang.Must(bind.WaitMined(ctx, n, tx.Hash()))
	}

	tk, sh := hopdong.NewToken(), hopdong.NewShop()
	tokenAddr, tx, err := bind.DeployContract(alice, common.FromHex(hopdong.TokenMetaData.Bin), n, tk.PackConstructor(big.NewInt(1000)))
	fmt.Println("triển khai Token", tokenAddr, "gas", mine(tx, err).GasUsed)
	shopAddr, tx, err := bind.DeployContract(alice, common.FromHex(hopdong.ShopMetaData.Bin), n, nil)
	r := mine(tx, err)
	fmt.Println("triển khai Shop ", shopAddr, "gas", r.GasUsed, "mã", len(mang.Must(n.CodeAt(ctx, shopAddr, nil))), "byte")
	token, shop := tk.Instance(n, tokenAddr), sh.Instance(n, shopAddr)

	balance := func(a common.Address) *big.Int {
		return mang.Must(bind.Call(token, nil, tk.PackBalanceOf(a), tk.UnpackBalanceOf))
	}
	show := func(when string) {
		p := func(a common.Address) *big.Int {
			return mang.Must(bind.Call(shop, nil, sh.PackPending(a), sh.UnpackPending))
		}
		eth := mang.Must(n.BalanceAt(ctx, shopAddr, nil))
		fmt.Printf("%-18s token: Alice %d, Bob %d, Shop %d | ETH trong Shop %d | chờ rút: Alice %d\n", when, balance(mang.Alice), balance(mang.Bob), balance(shopAddr), eth, p(mang.Alice))
	}
	price := big.NewInt(1e15)
	show("ban đầu")

	// Chưa cho phép: list phải thất bại. Giao dịch không được gửi vì ước lượng gas báo lỗi.
	_, err = bind.Transact(shop, alice, sh.PackList(tokenAddr, big.NewInt(70), price))
	explain := func(err error) {
		var de rpc.DataError
		if errors.As(err, &de) {
			raw := common.FromHex(de.ErrorData().(string))
			fmt.Printf("lỗi %q, dữ liệu %d byte %x\n", err, len(raw), raw[:4])
			if e, err := tk.UnpackError(raw); err == nil {
				fmt.Printf("   giải mã theo ABI của Token: %+v\n", e)
			} else if e, err := sh.UnpackError(raw); err == nil {
				fmt.Printf("   giải mã theo ABI của Shop: %T %+v\n", e, e)
			}
			return
		}
		fmt.Println("lỗi", err)
	}
	explain(err)

	r = mine(bind.Transact(token, alice, tk.PackApprove(shopAddr, big.NewInt(70))))
	fmt.Println("approve gas", r.GasUsed, "allowance", mang.Must(bind.Call(token, nil, tk.PackAllowance(mang.Alice, shopAddr), tk.UnpackAllowance)))
	r = mine(bind.Transact(shop, alice, sh.PackList(tokenAddr, big.NewInt(70), price)))
	fmt.Println("list gas", r.GasUsed, "sự kiện", len(r.Logs))
	for i, l := range r.Logs {
		fmt.Printf("   %d từ %s: %d chủ đề, %d byte dữ liệu\n", i, l.Address, len(l.Topics), len(l.Data))
	}
	show("sau list")

	// Trả sai số tiền.
	bob.Value = big.NewInt(5)
	_, err = bind.Transact(shop, bob, sh.PackBuy(new(big.Int)))
	explain(err)
	bob.Value = price
	r = mine(bind.Transact(shop, bob, sh.PackBuy(new(big.Int))))
	bob.Value = nil
	fmt.Println("buy gas", r.GasUsed, "sự kiện", len(r.Logs))
	show("sau buy")
	_, err = bind.Transact(shop, bob, sh.PackSetPaused(true))
	explain(err)
	r = mine(bind.Transact(shop, alice, sh.PackWithdraw()))
	fmt.Println("withdraw gas", r.GasUsed)
	show("sau withdraw")

	// Đọc sự kiện Sold bằng bộ lọc có kiểu.
	it := mang.Must(bind.FilterEvents(shop, &bind.FilterOpts{Start: 0, Context: ctx}, sh.UnpackSoldEvent, nil, []any{mang.Bob}))
	for it.Next() {
		e := it.Value()
		fmt.Printf("sự kiện Sold: đơn %d, người mua %s, khối %d\n", e.Id, e.Buyer, e.Raw.BlockNumber)
	}
	_ = ethereum.CallMsg{}
}
