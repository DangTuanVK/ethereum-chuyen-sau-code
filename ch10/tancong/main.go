// Mô phỏng hai kiểu tấn công vào LMD-GHOST, có và không có proposer boost, và bảng chu kỳ chủ quan yếu.
package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"ethbook/ch10/nhanh"
)

// giuLai: kẻ tấn công có k slot liên tiếp, giữ lại khối và phiếu, phát ra sau khối trung thực kế tiếp.
// Trả về true nếu khối trung thực bị đẩy khỏi chuỗi. Mỗi slot có 1000 đơn vị phiếu.
func giuLai(beta, k, boost int) bool {
	// 0: khối trung thực trước; 1..k: chuỗi giữ lại; k+1: khối trung thực trên 0.
	s := &nhanh.Store{Boost: -1}
	add := func(p int) int {
		s.Parent, s.Root = append(s.Parent, p), append(s.Root, uint64(len(s.Parent)))
		return len(s.Parent) - 1
	}
	vote := func(b, w int) {
		s.Latest, s.Stake, s.Equiv = append(s.Latest, b), append(s.Stake, uint64(w)), append(s.Equiv, false)
	}
	add(-1)
	last := 0
	for i := 0; i < k; i++ {
		last = add(last)
		vote(0, 1000-beta) // bên trung thực không thấy khối mới, bỏ phiếu cho khối 0
	}
	vote(last, beta*k) // phiếu giữ lại
	h := add(0)
	if boost > 0 {
		s.Boost, s.Amount = h, uint64(boost)
	}
	vote(s.Head(0), 1000-beta) // ủy ban của slot hiện tại bỏ phiếu theo đầu chuỗi
	s.Boost = -1
	return s.Head(0) != h
}

// canBang: giữ hai nhánh ngang nhau càng lâu càng tốt; trả về số slot kéo dài.
func canBang(r *rand.Rand, beta float64, boost float64, limit int) int {
	const N = 22500
	d, reserve := 0.0, 0.0
	for t := 1; t <= limit; t++ {
		reserve += beta * N
		h := (1 - beta) * N
		if boost > 0 && r.Float64() >= beta { // người đề xuất trung thực
			side := 1.0
			if d < 0 {
				side = -1
			}
			d += side * h // mọi người trung thực cùng thấy nhánh có boost nặng hơn
		} else {
			d += math.Sqrt(h) * r.NormFloat64() // chia đôi, lệch ngẫu nhiên
		}
		if math.Abs(d) > reserve {
			return t
		}
		reserve -= math.Abs(d)
		d = 0
	}
	return limit
}

func main() {
	fmt.Println("== giữ lại khối: khối trung thực bị loại (tỷ lệ phiếu của kẻ tấn công, số slot liên tiếp)")
	for _, b := range []int{50, 100, 200, 300} {
		fmt.Printf("beta %2d%%:", b/10)
		for k := 1; k <= 8; k++ {
			fmt.Printf("  k=%d %v/%v", k, yes(giuLai(b, k, 0)), yes(giuLai(b, k, 400)))
		}
		fmt.Println("  (không boost / boost 40%)")
	}
	fmt.Println("== tấn công cân bằng: số slot kéo dài, 2001 lần chạy, dừng ở 7200 slot")
	r := rand.New(rand.NewSource(7))
	for _, b := range []float64{0.005, 0.01, 0.05, 0.1, 0.2, 0.3} {
		for _, boost := range []float64{0, 0.4} {
			var x []int
			for i := 0; i < 2001; i++ {
				x = append(x, canBang(r, b, boost, 7200))
			}
			sort.Ints(x)
			fmt.Printf("beta %4.1f%%, boost %.1f: trung vị %5d, phân vị 90%% %5d\n", 100*b, boost, x[1000], x[1800])
		}
	}
	fmt.Println("== chu kỳ chủ quan yếu (epoch, ngày)")
	for _, T := range []uint64{1 << 20, 1 << 22, 1 << 23, 1 << 25, 44_372_860, 100_000_000} {
		c := max(128, T/65536)
		p := 256 + 10*T/(2*c*100)
		fmt.Printf("T = %9d ETH: hạn mức %4d, %4d epoch, %.1f ngày\n", T, c, p, float64(p)*384/86400)
	}
}

func yes(b bool) string {
	if b {
		return "bị loại"
	}
	return "giữ được"
}
