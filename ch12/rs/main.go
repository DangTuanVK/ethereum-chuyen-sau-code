// Mã Reed–Solomon trên trường 17 phần tử: mở rộng 4 giá trị thành 8, khôi phục từ 4 giá trị bất kỳ.
package main

import "fmt"

const p = 17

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

// lagrange trả về hệ số của đa thức bậc nhỏ hơn len(xs) đi qua các điểm.
func lagrange(xs, ys []int) []int {
	r := make([]int, len(xs))
	for i := range xs {
		num, den := []int{1}, 1
		for j := range xs {
			if j != i {
				num = mul(num, []int{(p - xs[j]) % p, 1})
				den = den * (xs[i] - xs[j] + p) % p
			}
		}
		k := ys[i] * inv(den) % p
		for j := range num {
			r[j] = (r[j] + k*num[j]) % p
		}
	}
	return r
}

func main() {
	w := 9 // phần tử cấp 8; w^2 = 13 có cấp 4
	var dom []int
	for i := 0; i < 8; i++ {
		dom = append(dom, pow(w, i))
	}
	fmt.Println("miền 8 điểm 9^i:", dom)
	data := []int{3, 14, 1, 6}
	var ex []int
	for i := 0; i < 4; i++ {
		ex = append(ex, dom[2*i])
	}
	c := lagrange(ex, data)
	fmt.Println("dữ liệu", data, "tại", ex, "-> hệ số", c)
	var code []int
	for _, x := range dom {
		code = append(code, eval(c, x))
	}
	fmt.Println("từ mã:", code)

	// Khôi phục từ các vị trí 1, 2, 4, 7 bằng đa thức triệt tiêu.
	have := []int{1, 2, 4, 7}
	var xs, ys []int
	for _, i := range have {
		xs, ys = append(xs, dom[i]), append(ys, code[i])
	}
	fmt.Println("còn lại vị trí", have, "giá trị", ys, "-> hệ số", lagrange(xs, ys))
	z := []int{1}
	var miss []int
	for i := 0; i < 8; i++ {
		ok := false
		for _, h := range have {
			ok = ok || h == i
		}
		if !ok {
			miss = append(miss, i)
			z = mul(z, []int{(p - dom[i]) % p, 1})
		}
	}
	fmt.Println("vị trí thiếu", miss, "đa thức triệt tiêu", z)
	var ez []int
	for i, x := range dom {
		v := code[i]
		for _, m := range miss {
			if m == i {
				v = 0
			}
		}
		ez = append(ez, v*eval(z, x)%p)
	}
	pz := lagrange(dom, ez)
	fmt.Println("E·Z tại 8 điểm:", ez, "-> đa thức P·Z", pz)
	g := 3 // dịch miền để chia được
	var q, gx []int
	for _, x := range dom[:4] {
		x = x * g % p
		gx = append(gx, x)
		q = append(q, eval(pz, x)*inv(eval(z, x))%p)
	}
	fmt.Println("chia tại các điểm dịch", gx, ":", q, "-> hệ số", lagrange(gx, q))

	n, ok, bad := 0, 0, 0
	for m := 0; m < 256; m++ {
		var xs, ys []int
		for i := 0; i < 8; i++ {
			if m>>i&1 == 1 {
				xs, ys = append(xs, dom[i]), append(ys, code[i])
			}
		}
		if len(xs) == 4 {
			n++
			r := lagrange(xs, ys)
			if fmt.Sprint(r) == fmt.Sprint(c) {
				ok++
			}
		}
		if len(xs) == 3 {
			// mọi giá trị ở vị trí thứ tư đều cho một đa thức hợp lệ
			var miss int
			for i := 0; i < 8; i++ {
				if m>>i&1 == 0 {
					miss = i
					break
				}
			}
			s := map[string]bool{}
			for v := 0; v < p; v++ {
				s[fmt.Sprint(lagrange(append(append([]int{}, xs...), dom[miss]), append(append([]int{}, ys...), v)))] = true
			}
			if len(s) == p {
				bad++
			}
		}
	}
	fmt.Printf("mọi tập 4 vị trí: khôi phục đúng %d/%d; với 3 vị trí: %d/56 tập có đủ 17 đa thức phù hợp\n", ok, n, bad)
}
