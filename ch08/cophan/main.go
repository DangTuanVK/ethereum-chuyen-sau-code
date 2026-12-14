// Lỗi làm tròn khi tính cổ phần của quỹ góp vốn.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"
)

func main() {
	q := hopdong.NewQuyCoPhan()
	zero := new(big.Int)
	for _, virt := range []int64{0, 1, 1000} {
		for _, dep := range []int64{5, 10, 15, 25} {
			e := thu.New()
			quy := e.Deploy("QuyCoPhan", mang.Alice, zero, hopdong.QuyCoPhanMetaData.Bin, q.PackConstructor(big.NewInt(virt)))
			c0, b0 := e.Balance(mang.Carol), e.Balance(mang.Bob)
			e.Must(mang.Carol, quy, big.NewInt(1), q.PackDeposit()) // 1 wei
			e.Must(mang.Carol, quy, thu.Eth(10), nil)               // gửi thẳng 10 ETH
			s := new(big.Int).SetBytes(e.Must(mang.Bob, quy, thu.Eth(dep), q.PackDeposit()))
			e.Must(mang.Bob, quy, zero, q.PackWithdraw())
			e.Must(mang.Carol, quy, zero, q.PackWithdraw())
			fmt.Printf("phần ảo %4d, Bob gửi %2d ETH: nhận %4d cổ phần, Bob lãi %-15s Carol lãi %s\n", virt, dep, s,
				thu.Show(new(big.Int).Sub(e.Balance(mang.Bob), b0)), thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), c0)))
		}
	}
}
