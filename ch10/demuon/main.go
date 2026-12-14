// Số phận của một khối theo thời điểm phát: tỷ lệ phiếu nhận được và khả năng bị loại bởi khối sau.
// Độ trễ tới mỗi validator theo phân phối log-chuẩn, trung vị 0,7 giây, là giá trị minh họa.
package main

import (
	"fmt"
	"math"
	"math/rand"
)

func main() {
	r := rand.New(rand.NewSource(5))
	const N, runs = 2000, 400
	for _, t := range []float64{0, 1, 2, 2.5, 3, 3.5, 4, 5, 6} {
		sum, late, weak := 0.0, 0, 0
		for k := 0; k < runs; k++ {
			shift := 0.15 * r.NormFloat64() // điều kiện mạng chung của lần chạy
			votes, arr := 0, 0.0
			for i := 0; i < N; i++ {
				d := t + 0.7*math.Exp(0.5*r.NormFloat64()+shift)
				if d < 4 {
					votes++
				}
				if i == 0 {
					arr = d // người đề xuất kế tiếp
				}
			}
			w := float64(votes) / N
			sum += w
			if arr >= 4 {
				late++
				if w < 0.2 {
					weak++
				}
			}
		}
		fmt.Printf("phát lúc %.1f giây: phiếu %5.1f%%, đến muộn với người kế tiếp %5.1f%%, được phép loại %5.1f%%\n", t, 100*sum/runs, 100*float64(late)/runs, 100*float64(weak)/runs)
	}
}
