// Validator phân tán (DVT): chia khóa BLS của một validator thành n phần theo ngưỡng t,
// mỗi nút ký bằng phần khóa của mình, và ghép t chữ ký thành phần bằng nội suy Lagrange.
// Thuật toán giống ThresholdSplit và ThresholdAggregate của Obol Charon (gói tbls).
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/big"
	"time"

	blst "github.com/supranational/blst/bindings/go"
)

var dst = []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_")

// r là bậc của nhóm con trên BLS12-381.
var r, _ = new(big.Int).SetString("73eda753299d7d483339d80809a1d80553bda402fffe5bfeffffffff00000001", 16)

func scalar(x *big.Int) *blst.Scalar {
	b := make([]byte, 32)
	new(big.Int).Mod(x, r).FillBytes(b)
	return new(blst.Scalar).Deserialize(b)
}

// coeff là hệ số ngẫu nhiên nhưng cố định, để kết quả lặp lại được.
func coeff(seed string) *big.Int {
	h := sha256.Sum256([]byte(seed))
	return new(big.Int).Mod(new(big.Int).SetBytes(h[:]), r)
}

// split trả về f(1..n) với f(0) = s và bậc t - 1.
func split(s *big.Int, n, t int) map[int]*big.Int {
	poly := []*big.Int{s}
	for i := 1; i < t; i++ {
		poly = append(poly, coeff(fmt.Sprint("hệ số ", i)))
	}
	out := map[int]*big.Int{}
	for x := 1; x <= n; x++ {
		y := new(big.Int)
		for i := len(poly) - 1; i >= 0; i-- { // Horner
			y.Mul(y, big.NewInt(int64(x))).Add(y, poly[i]).Mod(y, r)
		}
		out[x] = y
	}
	return out
}

// lagrange trả về hệ số λ_i tại 0 cho tập chỉ số ids.
func lagrange(i int, ids []int) *big.Int {
	num, den := big.NewInt(1), big.NewInt(1)
	for _, j := range ids {
		if j == i {
			continue
		}
		num.Mul(num, big.NewInt(int64(j)))
		den.Mul(den, big.NewInt(int64(j-i)))
	}
	den.Mod(den, r)
	return num.Mul(num, den.ModInverse(den, r)).Mod(num, r)
}

func combine(parts map[int]*blst.P2Affine, ids []int) *blst.P2Affine {
	acc := new(blst.P2)
	for k, i := range ids {
		var p blst.P2
		p.FromAffine(parts[i])
		term := p.Mult(scalar(lagrange(i, ids)))
		if k == 0 {
			acc = term
		} else {
			acc.AddAssign(term)
		}
	}
	return acc.ToAffine()
}

func main() {
	// Ví dụ tính tay trên F_17: s = 5, f(x) = 5 + 3x + 2x^2.
	q := 17
	f := func(x int) int { return (5 + 3*x + 2*x*x) % q }
	fmt.Printf("F_17: f(1..4) = %d %d %d %d\n", f(1), f(2), f(3), f(4))
	inv := func(a int) int { return int(new(big.Int).ModInverse(big.NewInt(int64((a%q+q)%q)), big.NewInt(int64(q))).Int64()) }
	for _, ids := range [][]int{{1, 2, 3}, {2, 3, 4}} {
		s := 0
		for _, i := range ids {
			num, den := 1, 1
			for _, j := range ids {
				if j != i {
					num, den = num*j, den*(j-i)
				}
			}
			l := ((num*inv(den))%q + q) % q
			fmt.Printf("  λ_%d = %d", i, l)
			s += l * f(i)
		}
		fmt.Printf("  -> f(0) = %d với %v\n", s%q, ids)
	}

	// Khóa thật trên BLS12-381.
	const n, t = 4, 3
	sk := coeff("khóa của validator")
	pk := new(blst.P1Affine).From(scalar(sk))
	shares := split(sk, n, t)
	pub := map[int]*blst.P1Affine{}
	for i, s := range shares {
		pub[i] = new(blst.P1Affine).From(scalar(s))
	}
	msg := sha256.Sum256([]byte("signing root của một chứng thực")) // 32 byte như signing root thật
	full := new(blst.P2Affine).Sign(scalar(sk), msg[:], dst)

	start := time.Now()
	parts := map[int]*blst.P2Affine{}
	for i, s := range shares {
		parts[i] = new(blst.P2Affine).Sign(scalar(s), msg[:], dst)
	}
	fmt.Printf("khóa công khai %x..., %d phần khóa, ngưỡng %d; ký 4 phần: %v\n",
		pk.Compress()[:6], n, t, time.Since(start).Round(time.Microsecond))
	for i := 1; i <= n; i++ {
		fmt.Printf("  nút %d: phần khóa công khai %x..., chữ ký thành phần hợp lệ với phần khóa: %v\n",
			i, pub[i].Compress()[:6], parts[i].Verify(true, pub[i], true, msg[:], dst))
	}
	for _, ids := range [][]int{{1, 2, 3}, {1, 2, 4}, {1, 3, 4}, {2, 3, 4}, {1, 2, 3, 4}} {
		start = time.Now()
		c := combine(parts, ids)
		el := time.Since(start)
		fmt.Printf("  ghép %v: trùng chữ ký của khóa gốc %v, hợp lệ với khóa công khai %v (%v)\n",
			ids, bytes.Equal(c.Compress(), full.Compress()), c.Verify(true, pk, true, msg[:], dst), el.Round(time.Microsecond))
	}
	c := combine(parts, []int{1, 2})
	fmt.Printf("  ghép [1 2] (dưới ngưỡng): hợp lệ %v\n", c.Verify(true, pk, true, msg[:], dst))

	// Một nút lỗi ký thông điệp khác.
	other := sha256.Sum256([]byte("một khối khác ở cùng slot"))
	bad := map[int]*blst.P2Affine{1: parts[1], 2: parts[2], 3: new(blst.P2Affine).Sign(scalar(shares[3]), other[:], dst)}
	c = combine(bad, []int{1, 2, 3})
	fmt.Printf("  nút 3 ký thông điệp khác: chữ ký ghép hợp lệ %v; kiểm tra từng phần: %v %v %v\n",
		c.Verify(true, pk, true, msg[:], dst),
		bad[1].Verify(true, pub[1], true, msg[:], dst), bad[2].Verify(true, pub[2], true, msg[:], dst), bad[3].Verify(true, pub[3], true, msg[:], dst))

	// Phần khóa công khai cũng nội suy được: pk = Σ λ_i pk_i.
	acc := new(blst.P1)
	for k, i := range []int{2, 3, 4} {
		var p blst.P1
		p.FromAffine(pub[i])
		term := p.Mult(scalar(lagrange(i, []int{2, 3, 4})))
		if k == 0 {
			acc = term
		} else {
			acc.AddAssign(term)
		}
	}
	fmt.Println("  nội suy khóa công khai từ nút 2, 3, 4 trùng khóa gốc:", acc.ToAffine().Equals(pk))
}
