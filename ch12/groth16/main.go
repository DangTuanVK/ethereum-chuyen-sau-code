// Groth16 từ đầu tới cuối: thiết lập, tạo bằng chứng ngoài chuỗi và kiểm tra bằng hợp đồng
// KiemGroth16 trên mạng thử. Mạch chứng minh "tôi biết a0 sao cho lặp a <- a*a + 1 đúng N lần
// cho ra y", với y là đầu vào công khai duy nhất.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/big"
	"os"
	"time"

	"ethbook/hopdong"
	"ethbook/mang"
	"ethbook/thuvien"

	"github.com/consensys/gnark-crypto/ecc/bn254"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

var ctx = context.Background()

type poly []fr.Element // hệ số, bậc thấp trước

func el(v int64) (e fr.Element) { e.SetInt64(v); return }

func (p poly) eval(x fr.Element) (r fr.Element) {
	for i := len(p) - 1; i >= 0; i-- {
		r.Mul(&r, &x).Add(&r, &p[i])
	}
	return
}

func mul(a, b poly) poly {
	r := make(poly, len(a)+len(b)-1)
	for i := range a {
		for j := range b {
			var t fr.Element
			r[i+j].Add(&r[i+j], t.Mul(&a[i], &b[j]))
		}
	}
	return r
}

// addScaled cộng k*b vào a.
func addScaled(a poly, k fr.Element, b poly) poly {
	for len(a) < len(b) {
		a = append(a, fr.Element{})
	}
	for i := range b {
		var t fr.Element
		a[i].Add(&a[i], t.Mul(&k, &b[i]))
	}
	return a
}

// divide chia a cho b (hệ số cao nhất của b bằng 1), trả về thương và báo phần dư có bằng 0 không.
func divide(a, b poly) (q poly, exact bool) {
	a = append(poly{}, a...)
	q = make(poly, len(a)-len(b)+1)
	for i := len(a) - 1; i >= len(b)-1; i-- {
		q[i-len(b)+1] = a[i]
		for j := range b {
			var t fr.Element
			a[i-len(b)+1+j].Sub(&a[i-len(b)+1+j], t.Mul(&q[i-len(b)+1], &b[j]))
		}
	}
	exact = true
	for _, c := range a[:len(b)-1] {
		exact = exact && c.IsZero()
	}
	return
}

// seeded sinh một phần tử trường từ nhãn. Thiết lập thật dùng số ngẫu nhiên bí mật và hủy sau khi dùng.
func seeded(label string) (e fr.Element) {
	h := sha256.Sum256([]byte("ethbook groth16 " + label))
	e.SetBytes(h[:])
	return
}

func g1(k fr.Element) (p bn254.G1Affine) { p.ScalarMultiplicationBase(k.BigInt(new(big.Int))); return }
func g2(k fr.Element) (p bn254.G2Affine) { p.ScalarMultiplicationBase(k.BigInt(new(big.Int))); return }

func smul(p bn254.G1Affine, k fr.Element) (r bn254.G1Affine) {
	r.ScalarMultiplication(&p, k.BigInt(new(big.Int)))
	return
}

// crs là chuỗi tham chiếu chung; vk là phần mà bên kiểm tra cần.
type crs struct {
	a1, b1, k, h          []bn254.G1Affine // [u_i], [v_i], [(beta u_i + alpha v_i + w_i)/delta], [tau^j t(tau)/delta]
	b2                    []bn254.G2Affine // [v_i] trong G2
	alpha1, beta1, delta1 bn254.G1Affine
	vk                    vkey
}

type vkey struct {
	alpha1                bn254.G1Affine
	beta2, gamma2, delta2 bn254.G2Affine
	ic                    [2]bn254.G1Affine
}

type proof struct {
	a, c bn254.G1Affine
	b    bn254.G2Affine
}

// circuit dựng QAP của N ràng buộc a_{k-1} * a_{k-1} = a_k - 1 trên các điểm 1..N.
// Biến: w0 = 1, w1 = y = a_N (công khai), w_{2+i} = a_i với i = 0..N-1 (bí mật).
func circuit(N int) (u, v, w []poly, t poly) {
	m := N + 2
	// Đa thức Lagrange L_k trên các điểm 1..N.
	t = poly{el(1)}
	for k := 1; k <= N; k++ {
		t = mul(t, poly{el(int64(-k)), el(1)})
	}
	L := make([]poly, N)
	for k := 1; k <= N; k++ {
		q, _ := divide(t, poly{el(int64(-k)), el(1)})
		d := q.eval(el(int64(k)))
		d.Inverse(&d)
		L[k-1] = addScaled(nil, d, q)
	}
	u, v, w = make([]poly, m), make([]poly, m), make([]poly, m)
	for i := range u {
		u[i], v[i], w[i] = poly{{}}, poly{{}}, poly{{}}
	}
	one, neg := el(1), el(-1)
	for k := 1; k <= N; k++ {
		in := 2 + (k - 1) // a_{k-1}
		out := 2 + k      // a_k
		if k == N {
			out = 1 // a_N là y
		}
		u[in] = addScaled(u[in], one, L[k-1])
		v[in] = addScaled(v[in], one, L[k-1])
		w[out] = addScaled(w[out], one, L[k-1])
		w[0] = addScaled(w[0], neg, L[k-1])
	}
	return
}

func setup(N int) crs {
	u, v, w, t := circuit(N)
	tau, alpha, beta, gamma, delta := seeded("tau"), seeded("alpha"), seeded("beta"), seeded("gamma"), seeded("delta")
	var gi, di fr.Element
	gi.Inverse(&gamma)
	di.Inverse(&delta)
	var c crs
	c.alpha1, c.beta1, c.delta1 = g1(alpha), g1(beta), g1(delta)
	c.vk = vkey{alpha1: c.alpha1, beta2: g2(beta), gamma2: g2(gamma), delta2: g2(delta)}
	for i := range u {
		ui, vi, wi := u[i].eval(tau), v[i].eval(tau), w[i].eval(tau)
		c.a1, c.b1, c.b2 = append(c.a1, g1(ui)), append(c.b1, g1(vi)), append(c.b2, g2(vi))
		var s, x fr.Element
		s.Mul(&beta, &ui).Add(&s, x.Mul(&alpha, &vi)).Add(&s, &wi)
		if i < 2 {
			c.vk.ic[i] = g1(*x.Mul(&s, &gi))
			c.k = append(c.k, bn254.G1Affine{})
		} else {
			c.k = append(c.k, g1(*x.Mul(&s, &di)))
		}
	}
	tt := t.eval(tau)
	pw := el(1)
	for j := 0; j < N-1; j++ {
		var x fr.Element
		c.h = append(c.h, g1(*x.Mul(&pw, &tt).Mul(&x, &di)))
		pw.Mul(&pw, &tau)
	}
	return c
}

// witness chạy phép lặp và trả về véc-tơ (1, y, a_0, ..., a_{N-1}).
func witness(N int, a0 int64) []fr.Element {
	a := make([]fr.Element, N+1)
	a[0] = el(a0)
	one := el(1)
	for i := 1; i <= N; i++ {
		a[i].Mul(&a[i-1], &a[i-1]).Add(&a[i], &one)
	}
	return append([]fr.Element{one, a[N]}, a[:N]...)
}

func prove(N int, c crs, wit []fr.Element, r, s fr.Element) proof {
	u, v, w, t := circuit(N)
	var U, V, W poly
	for i, x := range wit {
		U, V, W = addScaled(U, x, u[i]), addScaled(V, x, v[i]), addScaled(W, x, w[i])
	}
	h, exact := divide(addScaled(mul(U, V), el(-1), W), t)
	if !exact {
		panic("nhân chứng không thỏa ràng buộc")
	}
	var p proof
	var b1 bn254.G1Affine
	p.a, b1, p.b = c.alpha1, c.beta1, c.vk.beta2
	for i, x := range wit {
		k := x.BigInt(new(big.Int))
		var t1 bn254.G1Affine
		var t2 bn254.G2Affine
		p.a.Add(&p.a, t1.ScalarMultiplication(&c.a1[i], k))
		b1.Add(&b1, t1.ScalarMultiplication(&c.b1[i], k))
		p.b.Add(&p.b, t2.ScalarMultiplication(&c.b2[i], k))
		if i >= 2 {
			p.c.Add(&p.c, t1.ScalarMultiplication(&c.k[i], k))
		}
	}
	for j := range h {
		x := smul(c.h[j], h[j])
		p.c.Add(&p.c, &x)
	}
	rd, sd := smul(c.delta1, r), smul(c.delta1, s)
	sd2 := c.vk.delta2
	sd2.ScalarMultiplication(&sd2, s.BigInt(new(big.Int)))
	p.a.Add(&p.a, &rd)
	b1.Add(&b1, &sd)
	p.b.Add(&p.b, &sd2)
	var rs fr.Element
	rs.Mul(&r, &s).Neg(&rs)
	for _, x := range []bn254.G1Affine{smul(p.a, s), smul(b1, r), smul(c.delta1, rs)} {
		p.c.Add(&p.c, &x)
	}
	return p
}

// verify là phép kiểm tra bằng ghép cặp, viết ở dạng tích bằng 1 như trong hợp đồng.
func verify(vk vkey, p proof, y fr.Element) bool {
	l := smul(vk.ic[1], y)
	l.Add(&l, &vk.ic[0])
	var na bn254.G1Affine
	na.Neg(&p.a)
	ok, err := bn254.PairingCheck([]bn254.G1Affine{na, vk.alpha1, l, p.c}, []bn254.G2Affine{p.b, vk.beta2, vk.gamma2, vk.delta2})
	return ok && err == nil
}

func b1(p bn254.G1Affine) [2]*big.Int {
	return [2]*big.Int{p.X.BigInt(new(big.Int)), p.Y.BigInt(new(big.Int))}
}

// b2 xếp tọa độ G2 theo thứ tự của hợp đồng tiền biên dịch: phần ảo trước, phần thực sau.
func b2(p bn254.G2Affine) [4]*big.Int {
	return [4]*big.Int{p.X.A1.BigInt(new(big.Int)), p.X.A0.BigInt(new(big.Int)), p.Y.A1.BigInt(new(big.Int)), p.Y.A0.BigInt(new(big.Int))}
}

func main() {
	n := mang.New()
	c := hopdong.NewKiemGroth16()
	nonce := uint64(0)
	send := func(to *common.Address, data []byte) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(20e9), Gas: 3e6, To: to, Data: data})
		nonce++
		return r
	}
	call := func(to common.Address, data []byte) (bool, error) {
		out, err := n.CallContract(ctx, ethereum.CallMsg{To: &to, Data: data}, nil)
		if err != nil {
			return false, err
		}
		return mang.Must(c.UnpackVerify(out)), nil
	}
	R := fr.Modulus()

	for _, N := range []int{3, 64, 256} {
		t0 := time.Now()
		cr := setup(N)
		ts := time.Since(t0)
		wit := witness(N, 3)
		y := wit[1]
		t0 = time.Now()
		p := prove(N, cr, wit, seeded(fmt.Sprint("r", N)), seeded(fmt.Sprint("s", N)))
		tp := time.Since(t0)
		t0 = time.Now()
		okGo := verify(cr.vk, p, y)
		tv := time.Since(t0)

		var k [18]*big.Int
		a1, i0, i1 := b1(cr.vk.alpha1), b1(cr.vk.ic[0]), b1(cr.vk.ic[1])
		be, ga, de := b2(cr.vk.beta2), b2(cr.vk.gamma2), b2(cr.vk.delta2)
		copy(k[0:], a1[:])
		copy(k[2:], be[:])
		copy(k[6:], ga[:])
		copy(k[10:], de[:])
		copy(k[14:], i0[:])
		copy(k[16:], i1[:])
		dep := send(nil, append(common.FromHex(hopdong.KiemGroth16MetaData.Bin), c.PackConstructor(k)...))
		addr := dep.ContractAddress
		yb := y.BigInt(new(big.Int))
		data := c.PackVerify(b1(p.a), b2(p.b), b1(p.c), yb)
		okChain, err := call(addr, data)
		rc := send(&addr, data)
		zero := 0
		for _, b := range data {
			if b == 0 {
				zero++
			}
		}
		fmt.Printf("== N = %d ràng buộc\n", N)
		if N == 3 {
			fmt.Printf("nhân chứng: a0 = 3, a1 = %s, a2 = %s, y = a3 = %s\n", wit[3].String(), wit[4].String(), y.String())
		}
		fmt.Printf("thiết lập %d ms, tạo bằng chứng %d ms, kiểm tra bằng Go %.1f ms: %v\n", ts.Milliseconds(), tp.Milliseconds(), float64(tv.Microseconds())/1000, okGo)
		fmt.Printf("triển khai hợp đồng: %d gas, mã chạy %d byte\n", dep.GasUsed, len(mang.Must(n.CodeAt(ctx, addr, nil))))
		fmt.Printf("verify trên chuỗi: %v (lỗi %v); giao dịch dùng %d gas; dữ liệu gọi %d byte (%d byte 0)\n", okChain, err, rc.GasUsed, len(data), zero)

		if N != 3 {
			continue
		}
		// Bằng chứng thứ hai cho cùng nhân chứng, với r và s khác.
		p2 := prove(N, cr, wit, seeded("r'"), seeded("s'"))
		ok2, _ := call(addr, c.PackVerify(b1(p2.a), b2(p2.b), b1(p2.c), yb))
		fmt.Printf("bằng chứng thứ hai, cùng nhân chứng: khác bằng chứng đầu: %v, hợp lệ: %v\n", p2.a != p.a, ok2)
		// Đầu vào công khai sai.
		ok3, err3 := call(addr, c.PackVerify(b1(p.a), b2(p.b), b1(p.c), new(big.Int).Add(yb, big.NewInt(1))))
		fmt.Printf("đầu vào y + 1: %v (lỗi %v)\n", ok3, err3)
		// Sửa C thành một điểm khác trên đường cong.
		_, _, gen, _ := bn254.Generators()
		bad := p.c
		bad.Add(&bad, &gen)
		ok4, err4 := call(addr, c.PackVerify(b1(p.a), b2(p.b), b1(bad), yb))
		fmt.Printf("C thay bằng C + G: %v (lỗi %v)\n", ok4, err4)
		// Điểm không nằm trên đường cong.
		off := b1(p.c)
		off[1] = new(big.Int).Add(off[1], big.NewInt(1))
		_, err5 := call(addr, c.PackVerify(b1(p.a), b2(p.b), off, yb))
		fmt.Printf("C không nằm trên đường cong: lỗi %v\n", err5)
		// Đầu vào y + r cho cùng điểm L, nếu hợp đồng không chặn.
		_, err6 := call(addr, c.PackVerify(b1(p.a), b2(p.b), b1(p.c), new(big.Int).Add(yb, R)))
		fmt.Printf("đầu vào y + r: lỗi %v\n", err6)
		// Hợp đồng do mẫu của snarkjs sinh ra, với cùng khóa kiểm tra và cùng bằng chứng.
		if _, e := os.Stat(thuvien.Dir + "/snarkjs"); e == nil {
			var ks [18]string
			for i := range k {
				ks[i] = k[i].String()
			}
			d := send(nil, thuvien.Groth16(ks))
			sel := crypto.Keccak256([]byte("verifyProof(uint256[2],uint256[2][2],uint256[2],uint256[1])"))[:4]
			as := func(data []byte) []byte { return append(bytes.Clone(sel), data[4:]...) } // bố trí tham số giống nhau
			fmt.Printf("snarkjs: triển khai %d gas, mã chạy %d byte\n", d.GasUsed, len(mang.Must(n.CodeAt(ctx, d.ContractAddress, nil))))
			for _, x := range []struct {
				name string
				data []byte
			}{{"bằng chứng đúng", data}, {"đầu vào y + 1", c.PackVerify(b1(p.a), b2(p.b), b1(p.c), new(big.Int).Add(yb, big.NewInt(1)))},
				{"C không nằm trên đường cong", c.PackVerify(b1(p.a), b2(p.b), off, yb)},
				{"đầu vào y + r", c.PackVerify(b1(p.a), b2(p.b), b1(p.c), new(big.Int).Add(yb, R))}} {
				ok, err := call(d.ContractAddress, as(x.data))
				fmt.Printf("snarkjs, %s: %v (lỗi %v), giao dịch dùng %d gas\n", x.name, ok, err, send(&d.ContractAddress, as(x.data)).GasUsed)
			}
		}
		fmt.Printf("gas của ba hợp đồng tiền biên dịch: nhân 6000 + cộng 150 + ghép cặp (45000 + 4*34000) = %d\n", 6000+150+45000+4*34000)
	}
}
