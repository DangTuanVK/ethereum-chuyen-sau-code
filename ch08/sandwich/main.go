// Giao dịch kẹp trên sàn tích không đổi: công thức và chạy trên hợp đồng.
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

var zero = new(big.Int)

func milli(n int64) *big.Int { return new(big.Int).Mul(big.NewInt(n), big.NewInt(1e15)) }

// setup: sàn có 100 ETH và 100000 token; mỗi bên có thêm 1000 ETH.
func setup() (*thu.E, common.Address, common.Address) {
	e := thu.New()
	for _, a := range []common.Address{mang.Alice, mang.Bob, mang.Carol} {
		e.State.AddBalance(a, uint256.MustFromBig(thu.Eth(1000)), tracing.BalanceChangeUnspecified)
	}
	tk := hopdong.NewToken()
	t := e.Deploy("Token", mang.Alice, zero, hopdong.TokenMetaData.Bin, tk.PackConstructor(thu.Eth(100000)))
	s := hopdong.NewSan()
	san := e.Deploy("San", mang.Alice, thu.Eth(100), hopdong.SanMetaData.Bin, s.PackConstructor(t))
	e.Must(mang.Alice, t, zero, tk.PackTransfer(san, thu.Eth(100000)))
	e.Must(mang.Carol, t, zero, tk.PackApprove(san, new(big.Int).Lsh(big.NewInt(1), 250)))
	return e, t, san
}

// run: Carol mua trước a, Bob mua 10 ETH với mức tối thiểu min, Carol bán lại hết.
func run(a, min *big.Int) (bob, profit *big.Int, err error) {
	e, t, san := setup()
	tk, s := hopdong.NewToken(), hopdong.NewSan()
	start := e.Balance(mang.Carol)
	if a.Sign() > 0 {
		e.Must(mang.Carol, san, a, s.PackBuy(zero))
	}
	_, err = e.Call(mang.Bob, san, thu.Eth(10), s.PackBuy(min))
	bal := func(x common.Address) *big.Int {
		return new(big.Int).SetBytes(e.Must(x, t, zero, tk.PackBalanceOf(x)))
	}
	bob = bal(mang.Bob)
	if c := bal(mang.Carol); c.Sign() > 0 {
		e.Must(mang.Carol, san, zero, s.PackSell(c, zero))
	}
	return bob, new(big.Int).Sub(e.Balance(mang.Carol), start), err
}

func main() {
	fair, _, _ := run(zero, zero)
	fmt.Println("không bị kẹp: Bob nhận", thu.Show(fair), "(đơn vị token)")
	for _, pc := range []int64{0, 1, 5, 10, 50, 100} { // mức trượt giá chấp nhận, phần trăm
		min := new(big.Int).Div(new(big.Int).Mul(fair, big.NewInt(100-pc)), big.NewInt(100))
		// Tìm a lớn nhất mà Bob vẫn chấp nhận, sau đó chọn a cho lợi nhuận cao nhất.
		best, bestA, bestBob := zero, zero, fair
		for m := int64(100); m <= 120000; m += step(m) {
			b, p, err := run(milli(m), min)
			if err != nil {
				break
			}
			if p.Cmp(best) > 0 {
				best, bestA, bestBob = p, milli(m), b
			}
		}
		loss := new(big.Rat).SetFrac(new(big.Int).Sub(fair, bestBob), fair)
		l, _ := loss.Float64()
		fmt.Printf("trượt giá %3d%%: mua trước %-12s Bob nhận %-22s mất %5.2f%%, lợi nhuận %s\n", pc, thu.Show(bestA), thu.Show(bestBob), 100*l, thu.Show(best))
	}
}

func step(m int64) int64 {
	switch {
	case m < 2000:
		return 20
	case m < 20000:
		return 200
	}
	return 2000
}
