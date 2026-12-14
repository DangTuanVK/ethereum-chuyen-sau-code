// Xác suất kẻ tấn công chiếm đa số trong một ủy ban, và lợi thế khi điều khiển các slot cuối epoch.
package main

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
)

// tail tính P[X >= k] với X ~ nhị thức(n, p).
func tail(n, k int, p *big.Rat) *big.Float {
	sum, q := new(big.Rat), new(big.Rat).Sub(big.NewRat(1, 1), p)
	for i := k; i <= n; i++ {
		t := new(big.Rat).SetInt(new(big.Int).Binomial(int64(n), int64(i)))
		for j := 0; j < n; j++ {
			if j < i {
				t.Mul(t, p)
			} else {
				t.Mul(t, q)
			}
		}
		sum.Add(sum, t)
	}
	return new(big.Float).SetRat(sum)
}

func lg(f *big.Float) float64 {
	m := new(big.Float)
	e := f.MantExp(m)
	x, _ := m.Float64()
	return float64(e) + math.Log2(x)
}

func main() {
	fmt.Println("== kẻ tấn công có ít nhất 2/3 ủy ban, log2 xác suất")
	for _, n := range []int{16, 32, 64, 128, 351} {
		k := (2*n + 2) / 3
		fmt.Printf("ủy ban %3d, cần %3d:", n, k)
		for _, p := range []*big.Rat{big.NewRat(1, 5), big.NewRat(1, 4), big.NewRat(1, 3)} {
			fmt.Printf("  p=%s: %.1f", p.RatString(), lg(tail(n, k, p)))
		}
		fmt.Println()
	}
	fmt.Println("== thao túng RANDAO: số slot đề xuất kỳ vọng trong epoch sau, chọn tốt nhất trong 2^k kết quả")
	r := rand.New(rand.NewSource(9))
	for _, p := range []float64{0.1, 0.2, 0.3} {
		fmt.Printf("tỷ lệ %.0f%%:", 100*p)
		for k := 0; k <= 4; k++ {
			const N = 40000
			sum := 0
			for t := 0; t < N; t++ {
				best := 0
				for c := 0; c < 1<<k; c++ {
					x := 0
					for s := 0; s < 32; s++ {
						if r.Float64() < p {
							x++
						}
					}
					// mỗi lựa chọn khác lựa chọn mặc định phải bỏ một số slot
					best = max(best, x)
				}
				sum += best
			}
			fmt.Printf("  k=%d: %.2f (xảy ra %.4f)", k, float64(sum)/N, math.Pow(p, float64(k)))
		}
		fmt.Println()
	}
}
