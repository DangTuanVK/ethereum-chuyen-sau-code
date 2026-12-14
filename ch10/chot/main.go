// Kịch bản biện minh và chốt, và bảng kết quả cho mọi dãy tham gia để đối chiếu với đặc tả.
package main

import (
	"fmt"
	"os"

	"ethbook/ch10/nhanh"
)

func run(name string, p [][2]bool) {
	fmt.Println(name)
	f := nhanh.FFG{}
	for i, x := range p {
		f.End(i+2, x[0], x[1])
		fmt.Printf("  cuối epoch %d: đích epoch %d %-5v đích epoch %d %-5v | biện minh %d, chốt %d\n", i+2, i+1, x[0], i+2, x[1], f.Just, f.Finalize)
	}
}

func main() {
	T, F := true, false
	run("bình thường:", [][2]bool{{T, T}, {T, T}, {T, T}, {T, T}})
	run("phiếu đến muộn, chỉ đủ sau một epoch:", [][2]bool{{T, F}, {T, F}, {T, F}, {T, F}})
	run("mất hai epoch:", [][2]bool{{T, T}, {T, F}, {F, F}, {F, T}, {T, T}})
	if len(os.Args) > 1 { // mọi dãy 6 epoch, 4 khả năng mỗi epoch
		w, _ := os.Create(os.Args[1])
		defer w.Close()
		for k := 0; k < 1<<12; k++ {
			f := nhanh.FFG{}
			for i := 0; i < 6; i++ {
				f.End(i+2, k>>(2*i)&1 == 1, k>>(2*i+1)&1 == 1)
			}
			fmt.Fprintln(w, k, f.PrevJust, f.Just, f.Finalize)
		}
	}
}
