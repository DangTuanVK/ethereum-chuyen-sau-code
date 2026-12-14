// Rà soát hợp đồng đấu giá: khai thác thử từng lỗi trên bản gốc và bản đã sửa; xổ số; approve.
package main

import (
	"encoding/binary"
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var zero = new(big.Int)

func eth(n int64) *big.Int { return thu.Eth(n) }

func dauGia(name, bin string) {
	fmt.Println("==", name)
	d, k := hopdong.NewDauGiaDung(), hopdong.NewKeXau()
	id0, id1 := big.NewInt(0), big.NewInt(1)
	fresh := func() (*thu.E, common.Address, common.Address) {
		e := thu.New()
		e.Time = geth.OsakaTime + 1000
		a := e.Deploy(name, mang.Alice, zero, bin, nil)
		x := e.Deploy("KeXau", mang.Carol, zero, hopdong.KeXauMetaData.Bin, k.PackConstructor(a))
		return e, a, x
	}
	// 1. Từ chối hoàn tiền.
	e, a, x := fresh()
	e.Must(mang.Alice, a, zero, d.PackOpen(100))
	e.Must(mang.Carol, x, eth(1), k.PackBidRefuse(id0))
	_, err := e.Call(mang.Bob, a, eth(5), d.PackBid(id0))
	fmt.Println("1. Carol đặt 1 ETH từ hợp đồng không nhận tiền; Bob đặt 5 ETH:", err)
	// 2. close nhiều lần.
	e, a, _ = fresh()
	e.Must(mang.Alice, a, zero, d.PackOpen(1000))
	e.Must(mang.Bob, a, eth(9), d.PackBid(id0))
	e.Must(mang.Carol, a, zero, d.PackOpen(10))
	e.Must(mang.Carol, a, eth(3), d.PackBid(id1))
	e.Time += 10
	b := e.Balance(mang.Carol)
	for i := 0; i < 4; i++ {
		e.Call(mang.Carol, a, zero, d.PackClose(id1))
	}
	e.Call(mang.Carol, a, zero, d.PackWithdraw())
	fmt.Println("2. Carol đặt 3 ETH cho phiên của mình, gọi close bốn lần: nhận", thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), b)), "| hợp đồng còn", thu.Show(e.Balance(a)), "| đang giữ hộ Bob 9 ETH")
	// 3. tx.origin trong cancel: Alice gọi một hợp đồng của Carol.
	e, a, x = fresh()
	e.Must(mang.Alice, a, zero, d.PackOpen(100))
	e.Must(mang.Bob, a, eth(5), d.PackBid(id0))
	_, err = e.Call(mang.Alice, x, zero, k.PackCancelLoop(id0, zero))
	fmt.Println("3. Alice gọi một hàm của hợp đồng KeXau, hàm này gọi cancel(0):", err, "| hợp đồng còn", thu.Show(e.Balance(a)))
	// 4. Tái nhập cancel.
	e, a, x = fresh()
	e.Must(mang.Alice, a, zero, d.PackOpen(1000))
	e.Must(mang.Bob, a, eth(9), d.PackBid(id0))
	e.Must(mang.Carol, a, zero, d.PackOpen(1000))
	e.Must(mang.Carol, x, eth(3), k.PackBidSelf(id1))
	b = e.Balance(mang.Carol)
	_, err = e.Call(mang.Carol, x, zero, k.PackCancelLoop(id1, big.NewInt(3)))
	fmt.Println("4. cancel gọi lại ba lần:", err, "| Carol nhận", thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), b)), "| hợp đồng còn", thu.Show(e.Balance(a)))
	// 5. Biên thời gian: close và bid cùng ở thời điểm end.
	e, a, _ = fresh()
	e.Must(mang.Carol, a, zero, d.PackOpen(12))
	e.Time += 12
	e.Must(mang.Carol, a, zero, d.PackClose(id0))
	b = e.Balance(mang.Carol)
	_, err = e.Call(mang.Bob, a, eth(5), d.PackBid(id0))
	e.Call(mang.Carol, a, zero, d.PackClose(id0))
	fmt.Println("5. trong cùng khối: Carol close, Bob đặt 5 ETH, Carol close lần nữa:", err, "| Carol nhận thêm", thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), b)))
}

func xoSo() {
	fmt.Println("== xổ số theo blockhash")
	e := thu.New()
	e.Num = 26620000
	e.Hash = func(n uint64) common.Hash {
		return crypto.Keccak256Hash(binary.BigEndian.AppendUint64(nil, n))
	}
	x := e.Deploy("XoSo", mang.Alice, eth(90), hopdong.XoSoMetaData.Bin, nil)
	l := e.Deploy("LuonThang", mang.Carol, zero, hopdong.LuonThangMetaData.Bin, nil)
	c, b := e.Balance(mang.Carol), e.Balance(mang.Bob)
	win, wait, lost := 0, 0, 0
	for i := 0; i < 80; i++ {
		e.Num++
		if _, err := e.Call(mang.Carol, l, eth(1), hopdong.NewLuonThang().PackPlay(x)); err == nil {
			win++
		} else {
			wait++
		}
	}
	for i := 0; i < 80; i++ {
		e.Num++
		if _, err := e.Call(mang.Bob, x, eth(1), hopdong.NewXoSo().PackPlay()); err == nil {
			lost++
		}
	}
	fmt.Printf("Carol thử %d khối: chơi và thắng %d, không chơi %d, lãi %s\n", win+wait, win, wait, thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), c)))
	fmt.Printf("Bob chơi thẳng %d lượt: lãi %s\n", lost, thu.Show(new(big.Int).Sub(e.Balance(mang.Bob), b)))
}

func approve() {
	fmt.Println("== đổi hạn mức approve")
	e, tk := thu.New(), hopdong.NewToken()
	t := e.Deploy("Token", mang.Alice, zero, hopdong.TokenMetaData.Bin, tk.PackConstructor(big.NewInt(1000)))
	n := func(v int64) *big.Int { return big.NewInt(v) }
	e.Must(mang.Alice, t, zero, tk.PackApprove(mang.Carol, n(100)))
	e.Must(mang.Carol, t, zero, tk.PackTransferFrom(mang.Alice, mang.Carol, n(100))) // chen trước
	e.Must(mang.Alice, t, zero, tk.PackApprove(mang.Carol, n(50)))
	e.Must(mang.Carol, t, zero, tk.PackTransferFrom(mang.Alice, mang.Carol, n(50)))
	fmt.Println("Carol có", new(big.Int).SetBytes(e.Must(mang.Carol, t, zero, tk.PackBalanceOf(mang.Carol))))
}

func main() {
	dauGia("DauGia", hopdong.DauGiaMetaData.Bin)
	dauGia("DauGiaDung", hopdong.DauGiaDungMetaData.Bin)
	xoSo()
	approve()
}
