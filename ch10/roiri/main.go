// Tỷ lệ cọc còn hoạt động trong lúc rò rỉ, và thời điểm chốt lại được.
package main

import (
	"fmt"

	"ethbook/ch09/pos"
)

const E = pos.Increment

func main() {
	for _, off := range []int{34, 36, 40, 45, 50, 60} {
		vs := make([]pos.Validator, 100)
		for i := range vs {
			vs[i].Balance, vs[i].Effective = 32*E, 32*E
			if i >= off {
				vs[i].Flags = [3]bool{true, true, true}
			}
		}
		// pos.Epoch tính phần thưởng cơ sở theo tổng cọc của 100 validator, lớn hơn mạng thật;
		// phạt thường được thay bằng giá trị với beta = 303 gwei.
		bal, score := float64(32*E), 0.0
		eff := uint64(32 * E)
		line := ""
		for e := 1; ; e++ {
			score += 4
			bal -= float64(eff)*score/(4*(1<<24)) + 303*float64(eff/E)*40/64
			eff = pos.UpdateEffective(uint64(bal), eff, 32*E)
			// Validator có 16 ETH bị buộc rời, nhưng hạn mức ra khiến họ còn trong tập thêm nhiều tháng.
			on, of := float64(100-off)*32, float64(off)*float64(eff/E)
			share := on / (on + of)
			if e%(5*225) == 0 && e <= 20*225 {
				line += fmt.Sprintf("  ngày %d: %.1f%%", e/225, 100*share)
			}
			if share >= 2.0/3 {
				fmt.Printf("vắng mặt %d%%:%s | đạt 2/3 ở epoch %d (%.1f ngày), số dư hiệu dụng của nhóm vắng mặt %d ETH\n", off, line, e, float64(e)/225, eff/E)
				break
			}
		}
	}
}
