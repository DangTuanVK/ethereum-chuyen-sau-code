// Mô phỏng giá blob với nhu cầu phụ thuộc giá, có và không có giá sàn của EIP-7918.
package main

import (
	"fmt"
	"math"
)

const (
	G = 1 << 17
	T = 14
	M = 21
	Q = 11684671
)

func main() {
	base := 1e8 // base fee 0,1 gwei
	for _, floor := range []bool{false, true} {
		x := 0.0
		if floor {
			x = Q * math.Log(base/16)
		}
		fmt.Println("có giá sàn:", floor)
		full := 0
		for n := 0; n <= 3000; n++ {
			f := math.Exp(x / Q)
			// Nhu cầu: thấp trong 1000 khối đầu, cao trong 1000 khối giữa, thấp trở lại.
			a := 9.0
			if n >= 1000 && n < 2000 {
				a = 44
			}
			// Mỗi blob còn kèm chi phí thực thi 25000 gas, nên người dùng xét tổng chi phí.
			cost := f + 25000*base/G
			d := math.Max(0, math.Min(M, math.Round(a-4*math.Log10(cost/1e7)-4*math.Max(0, math.Log10(cost/1e9))*3)))
			if n >= 1000 && d == M {
				full++
			}
			if n%100 == 0 || n == 1010 || n == 1025 || n == 1050 {
				fmt.Printf("(%d,%.4g) ", n, math.Max(f, 1))
			}
			if floor && base/16 > f {
				x += math.Floor(G * d * (M - T) / M)
			} else {
				x = math.Max(0, x+G*(d-T))
			}
		}
		fmt.Println("\n  số khối đầy:", full)
	}
}
