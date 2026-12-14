// Va chạm lưu trữ của hợp đồng ủy nhiệm, khởi tạo hai lần và sai thứ tự biến khi nâng cấp.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/holiman/uint256"
)

var slot = common.HexToHash("0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc")

func main() {
	zero := new(big.Int)
	e := thu.New()
	p, l := hopdong.NewUyNhiemLoi(), hopdong.NewLogicSo()
	logic := e.Deploy("LogicSo", mang.Alice, zero, hopdong.LogicSoMetaData.Bin, nil)
	px := e.Deploy("UyNhiemLoi", mang.Alice, zero, hopdong.UyNhiemLoiMetaData.Bin, p.PackConstructor(logic))
	read := func(what string) {
		fmt.Printf("%-34s slot 0 %x\n", what, e.State.GetState(px, common.Hash{}))
	}
	fmt.Println("== va chạm slot 0")
	fmt.Println("địa chỉ logic", logic)
	read("ban đầu")
	fmt.Println("limit() qua ủy nhiệm =", new(big.Int).SetBytes(e.Must(mang.Bob, px, zero, l.PackLimit())))
	// Carol triển khai logic riêng: mã 33ff chuyển toàn bộ ETH cho người gọi.
	e.State.AddBalance(px, uint256.MustFromBig(thu.Eth(5)), tracing.BalanceChangeUnspecified)
	bad := common.HexToAddress("0xbadbad")
	e.State.SetCode(bad, common.FromHex("33ff"), 0)
	e.Must(mang.Carol, px, zero, l.PackSetLimit(new(big.Int).SetBytes(bad[:])))
	read("sau khi Carol gọi setLimit")
	c0 := e.Balance(mang.Carol)
	e.Must(mang.Carol, px, zero, []byte{1})
	fmt.Println("Carol gọi tiếp và nhận", thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), c0)))

	fmt.Println("== nâng cấp sai thứ tự biến")
	v1, v2, v2d := hopdong.NewLogicV1(), hopdong.NewLogicV2(), hopdong.NewLogicV2Dung()
	i1 := e.Deploy("V1", mang.Alice, zero, hopdong.LogicV1MetaData.Bin, nil)
	i2 := e.Deploy("V2", mang.Alice, zero, hopdong.LogicV2MetaData.Bin, nil)
	i3 := e.Deploy("V2Dung", mang.Alice, zero, hopdong.LogicV2DungMetaData.Bin, nil)
	u := e.Deploy("UyNhiem", mang.Alice, zero, hopdong.UyNhiemMetaData.Bin, hopdong.NewUyNhiem().PackConstructor(i1))
	e.Must(mang.Alice, u, zero, v1.PackInit(mang.Alice))
	e.Must(mang.Alice, u, zero, v1.PackAdd(big.NewInt(500)))
	show := func(n string, total, owner []byte) {
		t := new(big.Int).SetBytes(e.Must(mang.Bob, u, zero, total))
		o := common.BytesToAddress(e.Must(mang.Bob, u, zero, owner))
		fmt.Printf("%-8s total = %v, owner = %s\n", n, t, o)
	}
	show("V1", v1.PackTotal(), v1.PackOwner())
	e.State.SetState(u, slot, common.BytesToHash(i2[:]))
	show("V2", v2.PackTotal(), v2.PackOwner())
	fmt.Println("         paused =", new(big.Int).SetBytes(e.Must(mang.Bob, u, zero, v2.PackPaused())))
	e.State.SetState(u, slot, common.BytesToHash(i3[:]))
	show("V2Dung", v2d.PackTotal(), v2d.PackOwner())
	fmt.Println("         paused =", new(big.Int).SetBytes(e.Must(mang.Bob, u, zero, v2d.PackPaused())))

	fmt.Println("== khởi tạo hai lần")
	e.State.SetState(u, slot, common.BytesToHash(i1[:]))
	e.Must(mang.Carol, u, zero, v1.PackInit(mang.Carol))
	show("V1", v1.PackTotal(), v1.PackOwner())
	fmt.Println("owner của chính hợp đồng logic, chưa ai khởi tạo:", common.BytesToAddress(e.Must(mang.Bob, i1, zero, v1.PackOwner())))
}
