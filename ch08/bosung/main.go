// Các thí nghiệm của phần bài toán: định giá tức thời, chữ ký biến đổi, hàm chỉ đọc, ép gửi ETH.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

var zero = new(big.Int)

func num(b []byte) *big.Int { return new(big.Int).SetBytes(b) }

func fund(e *thu.E, n int64) {
	e.State.AddBalance(mang.Alice, uint256.MustFromBig(thu.Eth(n)), tracing.BalanceChangeUnspecified)
}

func vayNhanh() {
	fmt.Println("== định giá tức thời: sàn 100 ETH và 100000 token, bên cho vay có 1000 ETH")
	for _, a := range []int64{50, 100, 110, 150, 200, 300} {
		e := thu.New()
		fund(e, 5000)
		tk, s := hopdong.NewToken(), hopdong.NewSan()
		t := e.Deploy("Token", mang.Alice, zero, hopdong.TokenMetaData.Bin, tk.PackConstructor(thu.Eth(100000)))
		san := e.Deploy("San", mang.Alice, thu.Eth(100), hopdong.SanMetaData.Bin, s.PackConstructor(t))
		e.Must(mang.Alice, t, zero, tk.PackTransfer(san, thu.Eth(100000)))
		cv := e.Deploy("ChoVay", mang.Alice, thu.Eth(1000), hopdong.ChoVayMetaData.Bin, hopdong.NewChoVay().PackConstructor(t, san))
		vn := e.Deploy("VayNhanh", mang.Alice, thu.Eth(1000), hopdong.VayNhanhMetaData.Bin, nil)
		d := hopdong.NewDayGia()
		x := e.Deploy("DayGia", mang.Carol, zero, hopdong.DayGiaMetaData.Bin, d.PackConstructor(t, san, cv))
		b := e.Balance(mang.Carol)
		data := d.PackAttack(vn, thu.Eth(a))
		if a == 150 {
			sigs := map[string]string{}
			for _, m := range []string{"attack(address,uint256)", "loan(uint256)", "onLoan()", "buy(uint256)", "deposit(uint256)", "limit(address)", "borrow(uint256)", "approve(address,uint256)", "transferFrom(address,address,uint256)", "transfer(address,uint256)", "balanceOf(address)", "reserves()"} {
				sigs[common.Bytes2Hex(crypto.Keccak256([]byte(m))[:4])] = m
			}
			e.Trace(mang.Carol, x, zero, data, sigs)
		}
		var err error
		if a != 150 {
			_, err = e.Call(mang.Carol, x, zero, data)
		}
		cvN := hopdong.NewChoVay()
		debt := num(e.Must(mang.Carol, cv, zero, cvN.PackDebt(x)))
		col := num(e.Must(mang.Carol, cv, zero, cvN.PackCollateral(x)))
		f := float64(a)
		fmt.Printf("vay nhanh %3d ETH: lỗi %v, thế chấp %s token, nợ %s, Carol lãi %s (công thức không phí: %.1f)\n", a, err, thu.Show(col), thu.Show(debt), thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), b)), f*(f-100)/200)
	}
}

func chuKy() {
	fmt.Println("== chữ ký biến đổi")
	n := crypto.S256().Params().N
	p := hopdong.NewPhieuThuong()
	A := func(s string) abi.Type { return mang.Must(abi.NewType(s, "", nil)) }
	for _, fixed := range []bool{false, true} {
		e := thu.New()
		c := e.Deploy("PhieuThuong", mang.Alice, thu.Eth(5), hopdong.PhieuThuongMetaData.Bin, p.PackConstructor(fixed))
		args := abi.Arguments{{Type: A("uint256")}, {Type: A("address")}, {Type: A("address")}, {Type: A("uint256")}, {Type: A("uint256")}}
		h := crypto.Keccak256(mang.Must(args.Pack(big.NewInt(1), c, mang.Carol, thu.Eth(1), big.NewInt(7))))
		sig := mang.Must(crypto.Sign(h, mang.AliceKey))
		r, s, v := sig[:32], num(sig[32:64]), sig[64]
		s2 := new(big.Int).Sub(n, s)
		call := func(v byte, s *big.Int) error {
			_, err := e.Call(mang.Carol, c, zero, p.PackClaim(mang.Carol, thu.Eth(1), big.NewInt(7), v+27, [32]byte(r), [32]byte(common.BigToHash(s))))
			return err
		}
		fmt.Printf("đánh dấu theo thông điệp = %v: lần 1 %v; cùng chữ ký %v; (r, n-s) %v; quỹ còn %s\n", fixed, call(v, s), call(v, s), call(1-v, s2), thu.Show(e.Balance(c)))
		if !fixed {
			fmt.Printf("  s  = %064x, v = %d\n  s' = %064x, v = %d\n  s <= n/2: %v\n", s, v+27, s2, 1-v+27, s.Cmp(new(big.Int).Rsh(n, 1)) <= 0)
		}
	}
}

func chiDoc() {
	fmt.Println("== tái nhập qua hàm chỉ đọc")
	for _, own := range []int64{5, 10, 20, 30, 60} {
		e := thu.New()
		q, t, x := hopdong.NewQuyDoc(), hopdong.NewThanhLy(), hopdong.NewDocGiuaChung()
		quy := e.Deploy("QuyDoc", mang.Alice, zero, hopdong.QuyDocMetaData.Bin, nil)
		e.Must(mang.Alice, quy, thu.Eth(20), q.PackDeposit())
		tl := e.Deploy("ThanhLy", mang.Alice, zero, hopdong.ThanhLyMetaData.Bin, t.PackConstructor(quy))
		e.Must(mang.Bob, tl, thu.Eth(10), t.PackOpen(thu.Eth(5)))
		_, err := e.Call(mang.Carol, tl, thu.Eth(5), t.PackLiquidate())
		a := e.Deploy("DocGiuaChung", mang.Carol, zero, hopdong.DocGiuaChungMetaData.Bin, x.PackConstructor(quy, tl))
		b := e.Balance(mang.Carol)
		_, err2 := e.Call(mang.Carol, a, thu.Eth(own+5), x.PackAttack())
		seen := num(e.Must(mang.Carol, a, zero, x.PackSeen()))
		fmt.Printf("Carol gửi %2d ETH: thanh lý trực tiếp %v; tấn công %v; giá đọc giữa chừng %s; lãi %s\n", own, err, err2, thu.Show(seen), thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), b)))
	}
}

func epGui() {
	fmt.Println("== ép gửi ETH")
	e := thu.New()
	g := hopdong.NewTroChoi()
	c := e.Deploy("TroChoi", mang.Alice, zero, hopdong.TroChoiMetaData.Bin, nil)
	for i := 0; i < 3; i++ {
		e.Must(mang.Bob, c, thu.Eth(1), g.PackPlay())
	}
	_, err := e.Call(mang.Carol, c, big.NewInt(1), nil)
	fmt.Println("gửi thẳng 1 wei:", err)
	e.Deploy("EpGui", mang.Carol, big.NewInt(1), hopdong.EpGuiMetaData.Bin, hopdong.NewEpGui().PackConstructor(c))
	fmt.Println("sau SELFDESTRUCT 1 wei, số dư", e.Balance(c), "wei")
	for i := 4; i <= 8; i++ {
		_, err := e.Call(mang.Bob, c, thu.Eth(1), g.PackPlay())
		fmt.Printf("lượt %d: %v, số dư %s, người thắng %x\n", i, err, e.Balance(c), e.Must(mang.Bob, c, zero, g.PackWinner())[12:16])
	}
}

func main() {
	vayNhanh()
	chuKy()
	chiDoc()
	epGui()
}
