// Kiểm thử ngẫu nhiên theo bất biến: sinh chuỗi thao tác, kiểm tra bất biến sau mỗi bước,
// và rút gọn chuỗi gây lỗi.
package main

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"time"

	"ethbook/ch05/geth"
	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
)

var (
	zero   = new(big.Int)
	people = []common.Address{mang.Alice, mang.Bob, mang.Carol}
)

// Step là một thao tác; lời gọi bị hoàn tác được chấp nhận, chỉ bất biến là bắt buộc.
type Step struct {
	Name string
	Run  func()
}

// Target mô tả một hệ thống cần kiểm thử.
type Target struct {
	Name  string
	Setup func() (gen func(r *rand.Rand) Step, check func() error)
}

// replay chạy chuỗi thao tác được sinh từ các hạt giống; trả về vị trí bước vi phạm hoặc -1.
func replay(t Target, seeds []int64) (int, []string, error) {
	gen, check := t.Setup()
	var names []string
	for i, s := range seeds {
		st := gen(rand.New(rand.NewSource(s)))
		st.Run()
		names = append(names, st.Name)
		if err := check(); err != nil {
			return i, names, err
		}
	}
	return -1, names, nil
}

// fuzz thử nhiều chuỗi; khi gặp vi phạm thì bỏ dần từng bước trong khi lỗi vẫn còn.
func fuzz(t Target, runs, length int) {
	start := time.Now()
	r := rand.New(rand.NewSource(8))
	for k := 0; k < runs; k++ {
		seeds := make([]int64, length)
		for i := range seeds {
			seeds[i] = r.Int63()
		}
		at, _, err := replay(t, seeds)
		if at < 0 {
			continue
		}
		seeds = seeds[:at+1]
		full := len(seeds)
		for changed := true; changed; {
			changed = false
			for i := 0; i < len(seeds); i++ {
				cut := append(append([]int64{}, seeds[:i]...), seeds[i+1:]...)
				if j, _, e := replay(t, cut); j >= 0 {
					seeds, err, changed = cut[:j+1], e, true
					break
				}
			}
		}
		_, names, _ := replay(t, seeds)
		fmt.Printf("%-14s VI PHẠM ở chuỗi thứ %d, bước %d; rút gọn còn %d bước (%.1f giây)\n   %s\n   %v\n", t.Name, k+1, full, len(seeds), time.Since(start).Seconds(), strings.Join(names, "\n   "), err)
		return
	}
	fmt.Printf("%-14s không vi phạm sau %d chuỗi, mỗi chuỗi %d bước (%.1f giây)\n", t.Name, runs, length, time.Since(start).Seconds())
}

func pick(r *rand.Rand) (common.Address, string) {
	i := r.Intn(3)
	return people[i], []string{"Alice", "Bob", "Carol"}[i]
}

// amount ưu tiên các giá trị biên.
func amount(r *rand.Rand, max int64) *big.Int {
	switch r.Intn(6) {
	case 0:
		return big.NewInt(0)
	case 1:
		return new(big.Int).Lsh(big.NewInt(1), uint(255-r.Intn(2)))
	case 2:
		return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	}
	return big.NewInt(r.Int63n(max + 1))
}

func show(v *big.Int) string {
	if v.BitLen() > 64 {
		return fmt.Sprintf("2^%d.. (%d bit)", v.BitLen()-1, v.BitLen())
	}
	return v.String()
}

// token: tổng số dư của mọi người bằng tổng cung 1000.
func token() Target {
	return Target{"Token", func() (func(*rand.Rand) Step, func() error) {
		e, tk := thu.New(), hopdong.NewToken()
		t := e.Deploy("Token", mang.Alice, zero, hopdong.TokenMetaData.Bin, tk.PackConstructor(big.NewInt(1000)))
		gen := func(r *rand.Rand) Step {
			a, an := pick(r)
			b, bn := pick(r)
			c, cn := pick(r)
			v := amount(r, 1200)
			switch r.Intn(3) {
			case 0:
				return Step{fmt.Sprintf("%s: transfer(%s, %s)", an, bn, show(v)), func() { e.Call(a, t, zero, tk.PackTransfer(b, v)) }}
			case 1:
				return Step{fmt.Sprintf("%s: approve(%s, %s)", an, bn, show(v)), func() { e.Call(a, t, zero, tk.PackApprove(b, v)) }}
			}
			return Step{fmt.Sprintf("%s: transferFrom(%s, %s, %s)", an, bn, cn, show(v)), func() { e.Call(a, t, zero, tk.PackTransferFrom(b, c, v)) }}
		}
		check := func() error {
			s := new(big.Int)
			for _, p := range people {
				s.Add(s, new(big.Int).SetBytes(e.Must(p, t, zero, tk.PackBalanceOf(p))))
			}
			if s.Cmp(big.NewInt(1000)) != 0 {
				return fmt.Errorf("tổng số dư %s, cần 1000", show(s))
			}
			return nil
		}
		return gen, check
	}}
}

func tokenTran() Target {
	return Target{"TokenTran", func() (func(*rand.Rand) Step, func() error) {
		e, tk := thu.New(), hopdong.NewTokenTran()
		t := e.Deploy("TokenTran", mang.Alice, zero, hopdong.TokenTranMetaData.Bin, nil)
		gen := func(r *rand.Rand) Step {
			a, an := pick(r)
			var to []common.Address
			var tn []string
			for i := 1 + r.Intn(3); i > 0; i-- {
				b, bn := pick(r)
				to, tn = append(to, b), append(tn, bn)
			}
			v := amount(r, 400)
			return Step{fmt.Sprintf("%s: batchTransfer([%s], %s)", an, strings.Join(tn, ", "), show(v)), func() { e.Call(a, t, zero, tk.PackBatchTransfer(to, v)) }}
		}
		check := func() error {
			s := new(big.Int)
			for _, p := range people {
				s.Add(s, new(big.Int).SetBytes(e.Must(p, t, zero, tk.PackBalanceOf(p))))
			}
			if s.Cmp(big.NewInt(1000)) != 0 {
				return fmt.Errorf("tổng số dư %s, cần 1000", show(s))
			}
			return nil
		}
		return gen, check
	}}
}

// quy: ETH trong quỹ không nhỏ hơn tổng số dư ghi cho mọi người.
func quy(name, bin string) Target {
	return Target{name, func() (func(*rand.Rand) Step, func() error) {
		e, q := thu.New(), hopdong.NewQuyLoi()
		a := e.Deploy(name, mang.Alice, zero, bin, nil)
		t1, t2 := hopdong.NewTaiNhap(), hopdong.NewTaiNhapCheo()
		x1 := e.Deploy("TaiNhap", mang.Carol, zero, hopdong.TaiNhapMetaData.Bin, t1.PackConstructor(a))
		x2 := e.Deploy("TaiNhapCheo", mang.Carol, zero, hopdong.TaiNhapCheoMetaData.Bin, t2.PackConstructor(a, mang.Carol))
		all := append(append([]common.Address{}, people...), x1, x2)
		mv := hopdong.NewQuyKhoaThieu()
		gen := func(r *rand.Rand) Step {
			p, pn := pick(r)
			v := thu.Eth(int64(1 + r.Intn(5)))
			switch r.Intn(5) {
			case 0, 1:
				return Step{fmt.Sprintf("%s: deposit, %s", pn, thu.Show(v)), func() { e.Call(p, a, v, q.PackDeposit()) }}
			case 2:
				return Step{pn + ": withdraw", func() { e.Call(p, a, zero, q.PackWithdraw()) }}
			case 3:
				n := int64(r.Intn(4))
				return Step{fmt.Sprintf("%s: TaiNhap.attack(%d), %s", pn, n, thu.Show(v)), func() { e.Call(p, x1, v, t1.PackAttack(big.NewInt(n))) }}
			}
			if r.Intn(2) == 0 {
				b, bn := pick(r)
				return Step{fmt.Sprintf("%s: move(%s, %s)", pn, bn, thu.Show(v)), func() { e.Call(p, a, zero, mv.PackMove(b, v)) }}
			}
			return Step{fmt.Sprintf("%s: TaiNhapCheo.attack, %s", pn, thu.Show(v)), func() { e.Call(p, x2, v, t2.PackAttack()) }}
		}
		check := func() error {
			s := new(big.Int)
			for _, p := range all {
				s.Add(s, new(big.Int).SetBytes(e.Must(mang.Alice, a, zero, q.PackBalanceOf(p))))
			}
			if b := e.Balance(a); b.Cmp(s) < 0 {
				return fmt.Errorf("quỹ có %s, nợ %s", thu.Show(b), thu.Show(s))
			}
			return nil
		}
		return gen, check
	}}
}

// dauGia: ETH trong hợp đồng không nhỏ hơn tổng giá đang giữ và khoản chờ rút.
func dauGia(name, bin string) Target {
	return Target{name, func() (func(*rand.Rand) Step, func() error) {
		e, d := thu.New(), hopdong.NewDauGiaDung()
		e.Time = geth.OsakaTime + 1000
		a := e.Deploy(name, mang.Alice, zero, bin, nil)
		n := 0
		gen := func(r *rand.Rand) Step {
			p, pn := pick(r)
			id := big.NewInt(int64(r.Intn(3)))
			v := thu.Eth(int64(1 + r.Intn(5)))
			switch r.Intn(7) {
			case 0:
				return Step{pn + ": open(100)", func() {
					if _, err := e.Call(p, a, zero, d.PackOpen(100)); err == nil {
						n++
					}
				}}
			case 1, 2, 3:
				return Step{fmt.Sprintf("%s: bid(%s), %s", pn, id, thu.Show(v)), func() { e.Call(p, a, v, d.PackBid(id)) }}
			case 4:
				return Step{fmt.Sprintf("%s: close(%s)", pn, id), func() { e.Call(p, a, zero, d.PackClose(id)) }}
			case 5:
				if r.Intn(2) == 0 {
					return Step{fmt.Sprintf("%s: cancel(%s)", pn, id), func() { e.Call(p, a, zero, d.PackCancel(id)) }}
				}
				return Step{pn + ": withdraw", func() { e.Call(p, a, zero, d.PackWithdraw()) }}
			}
			dt := uint64(50 * (1 + r.Intn(3)))
			return Step{fmt.Sprintf("chờ %d giây", dt), func() { e.Time += dt }}
		}
		check := func() error {
			owed := new(big.Int)
			for i := 0; i < n; i++ {
				p := mang.Must(d.UnpackPhien(e.Must(mang.Alice, a, zero, d.PackPhien(big.NewInt(int64(i))))))
				owed.Add(owed, p.Bid)
			}
			if name == "DauGiaDung" {
				for _, p := range append(people, common.Address{}) {
					owed.Add(owed, new(big.Int).SetBytes(e.Must(mang.Alice, a, zero, d.PackPending(p))))
				}
			}
			if b := e.Balance(a); b.Cmp(owed) < 0 {
				return fmt.Errorf("hợp đồng có %s, đang giữ hộ %s", thu.Show(b), thu.Show(owed))
			}
			return nil
		}
		return gen, check
	}}
}

func main() {
	fuzz(token(), 400, 60)
	fuzz(tokenTran(), 400, 60)
	fuzz(quy("QuyLoi", hopdong.QuyLoiMetaData.Bin), 400, 40)
	fuzz(quy("QuyKhoaThieu", hopdong.QuyKhoaThieuMetaData.Bin), 400, 40)
	fuzz(quy("QuyThuTu", hopdong.QuyThuTuMetaData.Bin), 400, 40)
	fuzz(dauGia("DauGia", hopdong.DauGiaMetaData.Bin), 400, 60)
	fuzz(dauGia("DauGiaDung", hopdong.DauGiaDungMetaData.Bin), 400, 60)
}
