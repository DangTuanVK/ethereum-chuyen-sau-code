// tx.origin, tràn số, vòng lặp trả thưởng và khởi tạo ví theo EIP-7702.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/holiman/uint256"
)

var ctx = context.Background()

func main() {
	zero := new(big.Int)
	fmt.Println("== tx.origin")
	e := thu.New()
	vi := e.Deploy("ViOrigin", mang.Alice, zero, hopdong.ViOriginMetaData.Bin, nil)
	e.Must(mang.Alice, vi, thu.Eth(5), nil)
	ld := e.Deploy("LuaDao", mang.Carol, zero, hopdong.LuaDaoMetaData.Bin, nil)
	v := hopdong.NewViOrigin()
	_, err := e.Call(mang.Carol, vi, zero, v.PackPay(mang.Carol, thu.Eth(5)))
	fmt.Println("Carol gọi thẳng pay:", err)
	fmt.Println("Alice gọi claim của LuaDao:", e.Trace(mang.Alice, ld, zero, hopdong.NewLuaDao().PackClaim(vi), nil), "| ví còn", thu.Show(e.Balance(vi)), "LuaDao có", thu.Show(e.Balance(ld)))

	fmt.Println("== tràn số")
	e = thu.New()
	tk := hopdong.NewTokenTran()
	t := e.Deploy("TokenTran", mang.Alice, zero, hopdong.TokenTranMetaData.Bin, nil)
	half := new(big.Int).Lsh(big.NewInt(1), 255)
	bal := func(a common.Address) *big.Int {
		return new(big.Int).SetBytes(e.Must(a, t, zero, tk.PackBalanceOf(a)))
	}
	fmt.Println("Carol trước:", bal(mang.Carol))
	_, err = e.Call(mang.Carol, t, zero, tk.PackBatchTransfer([]common.Address{mang.Carol, mang.Bob}, half))
	fmt.Printf("batchTransfer([Carol, Bob], 2^255): %v; Carol có 2^%d, Bob có 2^%d\n", err, bal(mang.Carol).BitLen()-1, bal(mang.Bob).BitLen()-1)

	fmt.Println("== vòng lặp trả thưởng")
	ct := hopdong.NewChiaThuong()
	for _, n := range []int64{10, 100, 300} {
		e = thu.New()
		c := e.Deploy("ChiaThuong", mang.Alice, zero, hopdong.ChiaThuongMetaData.Bin, nil)
		e.Must(mang.Alice, c, zero, ct.PackJoinMany(big.NewInt(n)))
		_, err := e.Call(mang.Alice, c, thu.Eth(1), ct.PackPayAll())
		fmt.Printf("%4d người mới: gas khung %9d, %v, %.0f gas mỗi người\n", n, e.Gas, err, float64(e.Gas)/float64(n))
	}
	// Một người nhận là hợp đồng không có receive.
	e = thu.New()
	c := e.Deploy("ChiaThuong", mang.Alice, zero, hopdong.ChiaThuongMetaData.Bin, nil)
	e.Must(mang.Alice, c, zero, ct.PackJoinMany(big.NewInt(3)))
	e.State.SetCode(common.HexToAddress("0x1000001"), common.FromHex("5f5ffd"), 0)
	_, err = e.Call(mang.Alice, c, thu.Eth(1), ct.PackPayAll())
	fmt.Println("một người nhận từ chối ETH:", err)

	fmt.Println("== EIP-7702: khởi tạo bị chiếm")
	n := mang.New()
	u := hopdong.NewViUyQuyen()
	nonce := map[common.Address]uint64{}
	send := func(who string, in types.TxData) *types.Receipt {
		key, a := mang.AliceKey, mang.Alice
		if who == "Bob" {
			key, a = mang.BobKey, mang.Bob
		}
		nonce[a]++
		_, r := n.Send(key, in)
		return r
	}
	tip, cap := big.NewInt(1e9), big.NewInt(10e9)
	dyn := func(a common.Address, to *common.Address, data []byte) types.TxData {
		return &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce[a], GasTipCap: tip, GasFeeCap: cap, Gas: 2e6, To: to, Data: data}
	}
	impl := send("Alice", dyn(mang.Alice, nil, common.FromHex(hopdong.ViUyQuyenMetaData.Bin))).ContractAddress
	// Bob ký ủy quyền cho mã ví và nhờ người khác trả phí. Alice đóng vai bên lấy được ủy quyền này trước.
	auth := mang.Must(types.SignSetCode(mang.BobKey, types.SetCodeAuthorization{ChainID: *uint256.MustFromBig(n.ChainID), Address: impl}))
	r := send("Alice", &types.SetCodeTx{ChainID: uint256.MustFromBig(n.ChainID), Nonce: nonce[mang.Alice], GasTipCap: uint256.MustFromBig(tip), GasFeeCap: uint256.MustFromBig(cap), Gas: 300000, To: mang.Bob, Data: u.PackInit(mang.Alice), AuthList: []types.SetCodeAuthorization{auth}})
	fmt.Println("bên thứ ba gửi ủy quyền của Bob kèm init(mình): trạng thái", r.Status)
	before := mang.Must(n.BalanceAt(ctx, mang.Carol, nil))
	r = send("Alice", dyn(mang.Alice, &mang.Bob, u.PackRun(mang.Carol, thu.Eth(99), nil)))
	after := mang.Must(n.BalanceAt(ctx, mang.Carol, nil))
	fmt.Println("gọi run trên tài khoản của Bob: trạng thái", r.Status, "| Bob còn", thu.Show(mang.Must(n.BalanceAt(ctx, mang.Bob, nil))), "| người nhận được", thu.Show(new(big.Int).Sub(after, before)))
}
