// Xác suất một nút không phát hiện dữ liệu bị giấu, và số nút đủ để khôi phục.
package main

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
)

// miss tính xác suất mọi mẫu đều rơi vào các cột có sẵn.
func miss(avail, samples int) float64 {
	r := new(big.Rat).SetFrac(new(big.Int).Binomial(int64(avail), int64(samples)), new(big.Int).Binomial(128, int64(samples)))
	f, _ := r.Float64()
	return f
}

func tail(n int, p, frac float64) float64 { // P[số nút bị lừa >= frac·n]
	k0 := int(math.Ceil(frac * float64(n)))
	s := 0.0
	lg := func(x float64) float64 { v, _ := math.Lgamma(x); return v }
	for k := k0; k <= n; k++ {
		s += math.Exp(lg(float64(n+1)) - lg(float64(k+1)) - lg(float64(n-k+1)) + float64(k)*math.Log(p) + float64(n-k)*math.Log(1-p))
	}
	return s
}

func main() {
	fmt.Println("giấu 65 cột (còn 63, không khôi phục được):")
	for _, s := range []int{1, 2, 4, 8, 12, 16, 20, 30, 75} {
		if s > 63 {
			fmt.Printf("  %2d mẫu: 0\n", s)
			continue
		}
		fmt.Printf("  %2d mẫu: %.3e (xấp xỉ 2^-%.1f)\n", s, miss(63, s), -math.Log2(miss(63, s)))
	}
	p := miss(63, 8)
	fmt.Printf("8 mẫu: xác suất bị lừa %.4f%%\n", 100*p)
	for _, n := range []int{100, 1000, 8000} {
		fmt.Printf("  mạng %4d nút: kỳ vọng %.1f nút bị lừa; P[từ 2%% số nút trở lên] = %.2e\n", n, float64(n)*p, tail(n, p, 0.02))
	}
	fmt.Println("không có mã xóa, giấu 1 trong 64 cột dữ liệu gốc:")
	for _, s := range []int{8, 32, 64} {
		fmt.Printf("  %2d mẫu trên 64: xác suất không phát hiện %.3f\n", s, 1-float64(s)/64)
	}
	fmt.Println("số nút đủ để có ít nhất 64 cột khác nhau, mỗi nút giữ 4 nhóm:")
	r := rand.New(rand.NewSource(3))
	for _, n := range []int{16, 20, 24, 28, 32, 40} {
		ok, all := 0, 0
		const T = 20000
		for t := 0; t < T; t++ {
			have := map[int]bool{}
			for i := 0; i < n; i++ {
				for _, c := range r.Perm(128)[:4] {
					have[c] = true
				}
			}
			if len(have) >= 64 {
				ok++
			}
			if len(have) == 128 {
				all++
			}
		}
		fmt.Printf("  %2d nút: %.2f%%\n", n, 100*float64(ok)/T)
	}
	for _, n := range []int{200, 300, 400} {
		e := 128 * math.Pow(1-4.0/128, float64(n))
		fmt.Printf("  %d nút: kỳ vọng %.4f cột không ai giữ\n", n, e)
	}
}
