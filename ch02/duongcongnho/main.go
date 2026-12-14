// ECDSA, BLS và KZG trên đường cong nhỏ y^2 = x^3 + 7 mod 43, cấp 31.
// Chỉ để học: trên đường cong này ai cũng tính được logarit rời rạc.
package main

import "fmt"

const (
	p = 43 // trường của tọa độ
	n = 31 // cấp của nhóm điểm
)

// Point là một điểm; Inf đánh dấu điểm vô cực.
type Point struct {
	X, Y int
	Inf  bool
}

var G = Point{X: 2, Y: 12}

func mod(a, m int) int { return ((a % m) + m) % m }

// inv tính nghịch đảo bằng định lý Fermat nhỏ (m nguyên tố).
func inv(a, m int) int {
	r, b := 1, mod(a, m)
	for e := m - 2; e > 0; e >>= 1 {
		if e&1 == 1 {
			r = r * b % m
		}
		b = b * b % m
	}
	return r
}

// Add cộng hai điểm.
func Add(a, b Point) Point {
	if a.Inf {
		return b
	}
	if b.Inf {
		return a
	}
	var l int
	switch {
	case a.X == b.X && mod(a.Y+b.Y, p) == 0:
		return Point{Inf: true}
	case a == b:
		l = 3 * a.X * a.X * inv(2*a.Y, p)
	default:
		l = (b.Y - a.Y) * inv(b.X-a.X, p)
	}
	x := mod(l*l-a.X-b.X, p)
	return Point{X: x, Y: mod(l*(a.X-x)-a.Y, p)}
}

// Mul nhân điểm với số nguyên bằng cách nhân đôi và cộng.
func Mul(k int, a Point) Point {
	r := Point{Inf: true}
	for k = mod(k, n); k > 0; k >>= 1 {
		if k&1 == 1 {
			r = Add(r, a)
		}
		a = Add(a, a)
	}
	return r
}

// Sign ký e bằng khóa d với số dùng một lần k, trả về s nhỏ.
func Sign(d, e, k int) (r, s, v int) {
	R := Mul(k, G)
	r = R.X % n
	s = inv(k, n) * (e + r*d) % n
	v = R.Y & 1
	if s > n/2 {
		s, v = n-s, 1-v
	}
	return r, s, v
}

// Verify kiểm tra chữ ký (r, s) với khóa công khai Q.
func Verify(Q Point, e, r, s int) bool {
	w := inv(s, n)
	R := Add(Mul(e*w, G), Mul(r*w, Q))
	return !R.Inf && R.X%n == r
}

// Recover tìm khóa công khai từ chữ ký và bit chẵn lẻ v (trường hợp x < n).
func Recover(e, r, s, v int) Point {
	for y := 0; y < p; y++ {
		if mod(y*y-r*r*r-7, p) == 0 && y&1 == v {
			R := Point{X: r, Y: y}
			return Mul(inv(r, n), Add(Mul(s, R), Mul(-e, G)))
		}
	}
	return Point{Inf: true}
}

// eval tính giá trị đa thức (hệ số từ bậc thấp tới bậc cao) trên trường cấp n.
func eval(c []int, x int) int {
	r := 0
	for i := len(c) - 1; i >= 0; i-- {
		r = mod(r*x+c[i], n)
	}
	return r
}

// divide chia (f(X) - f(z)) cho (X - z) bằng lược đồ Horner.
func divide(c []int, z int) []int {
	q := make([]int, len(c)-1)
	r := 0
	for i := len(c) - 1; i > 0; i-- {
		r = mod(r*z+c[i], n)
		q[i-1] = r
	}
	return q
}

// commit tính tổng c_i * srs_i mà không cần biết tau.
func commit(c []int, srs []Point) Point {
	r := Point{Inf: true}
	for i, ci := range c {
		r = Add(r, Mul(ci, srs[i]))
	}
	return r
}

func main() {
	fmt.Print("bội của G:")
	for k := 1; k < n; k++ {
		P := Mul(k, G)
		fmt.Printf(" %d:(%d,%d)", k, P.X, P.Y)
	}
	d, e, k := 7, 20, 5
	Q := Mul(d, G)
	r, s, v := Sign(d, e, k)
	fmt.Printf("\nECDSA Q=%v r=%d s=%d v=%d hợp lệ=%v s lớn hợp lệ=%v\n", Q, r, s, v, Verify(Q, e, r, s), Verify(Q, e, r, n-s))
	fmt.Printf("khôi phục: %v; với v sai: %v\n", Recover(e, r, s, v), Recover(e, r, s, 1-v))
	// Dùng lại k cho hai thông điệp làm lộ khóa.
	r2, s2, _ := Sign(d, 3, k)
	for _, t := range []int{s2, n - s2} {
		k2 := (e - 3) * inv(s-t, n)
		cand := mod((s*k2-e)*inv(r, n), n)
		fmt.Printf("dùng lại k: r2=%d s2=%d -> d=%d, đúng=%v\n", r2, s2, cand, Mul(cand, G) == Q)
	}

	// BLS: H(m) = hG; phép ghép cặp được thay bằng phép nhân các số mũ.
	h, sk := 6, []int{3, 5, 11}
	sumSk, sumSig := 0, 0
	for _, x := range sk {
		sumSk = mod(sumSk+x, n)
		sumSig = mod(sumSig+x*h, n)
	}
	fmt.Printf("BLS: tổng khóa %dG, tổng chữ ký %dG, %d*%d mod %d = %d\n", sumSk, sumSig, sumSk, h, n, sumSk*h%n)

	// KZG: f(X) = 5 + 2X + 3X^2 + X^3, tau = 9, mở tại z = 2.
	f, tau, z := []int{5, 2, 3, 1}, 9, 2
	srs := make([]Point, len(f))
	for i, t := 0, 1; i < len(f); i, t = i+1, t*tau%n {
		srs[i] = Mul(t, G)
	}
	q := divide(f, z)
	fmt.Printf("KZG: srs=%v C=%v f(z)=%d q=%v pi=%v\n", srs, commit(f, srs), eval(f, z), q, commit(q, srs))
	fmt.Printf("kiểm tra: %d = %d\n", mod(eval(f, tau)-eval(f, z), n), mod(eval(q, tau)*(tau-z), n))
}
