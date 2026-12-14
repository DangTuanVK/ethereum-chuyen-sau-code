// Kiểm tra vét cạn định lý an toàn trên hai nhánh có H điểm kiểm tra: mọi tập liên kết đa số.
package main

import "fmt"

type link struct{ s, t int }

func links(H int) (l []link) {
	for s := 0; s < H; s++ {
		for t := s + 1; t <= H; t++ {
			l = append(l, link{s, t})
		}
	}
	return
}

// finalized trả về điểm chốt cao nhất trên một nhánh, 0 là điểm gốc chung.
func finalized(l []link, m int, H, rule int) int {
	just := make([]bool, H+1)
	just[0] = true
	for i, x := range l { // l đã sắp theo nguồn tăng dần
		if m>>i&1 == 1 && just[x.s] {
			just[x.t] = true
		}
	}
	f := 0
	for i, x := range l {
		if m>>i&1 == 1 && x.t == x.s+1 && just[x.s] {
			f = max(f, x.s)
		}
		// rule 2: liên kết dài 2 với điểm ở giữa được biện minh; rule 3: không kiểm tra điểm ở giữa
		if m>>i&1 == 1 && x.t == x.s+2 && just[x.s] && (rule == 2 && just[x.s+1] || rule == 3) {
			f = max(f, x.s)
		}
	}
	return f
}

func violate(a, b link) bool {
	return a.t == b.t || a.s < b.s && b.t < a.t || b.s < a.s && a.t < b.t
}

func main() {
	for _, rule := range []int{1, 2, 3} {
		fmt.Println([]string{"", "quy tắc k = 1", "quy tắc k = 1 và k = 2", "liên kết dài 2, không kiểm tra điểm giữa"}[rule])
		check(rule)
	}
}

func check(rule int) {
	for H := 2; H <= 5; H++ {
		l := links(H)
		n := 1 << len(l)
		fin := make([]int, n)
		for m := range fin {
			fin[m] = finalized(l, m, H, rule)
		}
		// bad[i]: các liên kết ở nhánh kia mâu thuẫn với liên kết i
		bad := make([]int, len(l))
		for i := range l {
			for j := range l {
				if violate(l[i], l[j]) {
					bad[i] |= 1 << j
				}
			}
		}
		conflict := make([]int, n)
		for m := 1; m < n; m++ {
			low := 0
			for m>>low&1 == 0 {
				low++
			}
			conflict[m] = conflict[m&(m-1)] | bad[low]
		}
		both, safe := 0, 0
		var mm []int
		for m := range fin {
			if fin[m] > 0 {
				mm = append(mm, m)
			}
		}
		for _, a := range mm {
			for _, b := range mm {
				both++
				if conflict[a]&b == 0 {
					if safe == 0 && H <= 4 {
						fmt.Println("  phản ví dụ:", set(l, a), "và", set(l, b))
					}
					safe++
				}
			}
		}
		fmt.Printf("H = %d: %d tập liên kết mỗi nhánh; %d cặp cùng chốt hai nhánh; %d cặp không có vi phạm\n", H, n, both, safe)
	}
}

func set(l []link, m int) (r []link) {
	for i, x := range l {
		if m>>i&1 == 1 {
			r = append(r, x)
		}
	}
	return
}
