// Vết thực thi và ràng buộc đa thức trên trường 97 phần tử: a(i+1) = a(i)^2 + 1, tám hàng.
package main

import "fmt"

const p = 97

func pow(a, e int) int {
	r := 1
	for ; e > 0; e-- {
		r = r * a % p
	}
	return r
}
func inv(a int) int { return pow((a%p+p)%p, p-2) }
func eval(c []int, x int) int {
	r := 0
	for i := len(c) - 1; i >= 0; i-- {
		r = (r*x + c[i]) % p
	}
	return r
}
func mul(a, b []int) []int {
	r := make([]int, len(a)+len(b)-1)
	for i := range a {
		for j := range b {
			r[i+j] = (r[i+j] + a[i]*b[j]) % p
		}
	}
	return r
}
func lagrange(xs, ys []int) []int {
	r := make([]int, len(xs))
	for i := range xs {
		num, den := []int{1}, 1
		for j := range xs {
			if j != i {
				num = mul(num, []int{(p - xs[j]) % p, 1})
				den = den * ((xs[i] - xs[j] + p) % p) % p
			}
		}
		k := ys[i] * inv(den) % p
		for j := range num {
			r[j] = (r[j] + k*num[j]) % p
		}
	}
	return r
}

// div chia đa thức, trả về thương và phần dư.
func div(a, b []int) (q, r []int) {
	r = append([]int{}, a...)
	q = make([]int, len(a)-len(b)+1)
	for i := len(q) - 1; i >= 0; i-- {
		q[i] = r[i+len(b)-1] * inv(b[len(b)-1]) % p
		for j := range b {
			r[i+j] = ((r[i+j]-q[i]*b[j])%p + p) % p
		}
	}
	return q, r[:len(b)-1]
}

func main() {
	g := pow(5, 12) // 5 là phần tử sinh; g có cấp 8
	var dom, tr []int
	a := 3
	for i := 0; i < 8; i++ {
		dom, tr = append(dom, pow(g, i)), append(tr, a)
		a = (a*a + 1) % p
	}
	fmt.Println("g =", g, "miền", dom)
	check := func(name string, tr []int) {
		c := lagrange(dom, tr)
		shift := make([]int, len(c)) // P(gX)
		for i := range c {
			shift[i] = c[i] * pow(g, i) % p
		}
		con := mul(c, c) // P(gX) - P(X)^2 - 1
		for i := range con {
			con[i] = (p - con[i]) % p
			if i < len(shift) {
				con[i] = (con[i] + shift[i]) % p
			}
		}
		con[0] = (con[0] + p - 1) % p
		z := []int{1}
		for _, x := range dom[:7] {
			z = mul(z, []int{(p - x) % p, 1})
		}
		q, r := div(con, z)
		zero := true
		for _, v := range r {
			zero = zero && v == 0
		}
		fmt.Printf("%s: vết %v\n  P = %v\n  thương Q = %v, phần dư %v, chia hết: %v\n", name, tr, c, q, r, zero)
		if zero {
			x := 10
			fmt.Printf("  tại X = %d: P = %d, P(gX) = %d, Q = %d, Z = %d; vế trái %d, vế phải %d\n", x, eval(c, x), eval(c, g*x%p), eval(q, x), eval(z, x), ((eval(c, g*x%p)-eval(c, x)*eval(c, x)-1)%p+p)%p, eval(q, x)*eval(z, x)%p)
			return
		}
		// Bên gian lận dùng thương Q bỏ phần dư: đếm số điểm vẫn thỏa.
		ok := 0
		for x := 0; x < p; x++ {
			if eval(con, x) == eval(q, x)*eval(z, x)%p {
				ok++
			}
		}
		fmt.Printf("  số điểm X mà đẳng thức vẫn đúng: %d/%d\n", ok, p)
	}
	check("đúng", tr)
	bad := append([]int{}, tr...)
	bad[5] = (bad[5] + 1) % p
	check("sửa hàng 5", bad)
}
