// Cơ sở dữ liệu chống bị cắt giảm: chỉ ký chứng thực không mâu thuẫn với các chứng thực đã ký.
package main

import (
	"fmt"
	"math/rand"
)

type vote struct{ source, target int }

func slashable(a, b vote) bool {
	double := a != b && a.target == b.target
	around := a.source < b.source && b.target < a.target || b.source < a.source && a.target < b.target
	return double || around
}

// full so sánh với mọi phiếu đã ký; low chỉ giữ nguồn lớn nhất và đích lớn nhất.
type full struct{ old []vote }

func (f *full) sign(v vote) bool {
	for _, o := range f.old {
		if slashable(o, v) {
			return false
		}
	}
	f.old = append(f.old, v)
	return true
}

type low struct{ s, t int }

func (l *low) sign(v vote) bool {
	if v.source < l.s || v.target <= l.t {
		return false
	}
	l.s, l.t = v.source, v.target
	return true
}

func main() {
	for _, p := range [][2]vote{{{3, 4}, {3, 4}}, {{3, 4}, {2, 4}}, {{2, 7}, {3, 6}}, {{3, 6}, {2, 7}}, {{3, 4}, {4, 5}}, {{3, 5}, {4, 6}}} {
		fmt.Printf("%v và %v: cắt giảm được %v\n", p[0], p[1], slashable(p[0], p[1]))
	}
	r := rand.New(rand.NewSource(3))
	nf, nl, bad := 0, 0, 0
	for k := 0; k < 100000; k++ {
		f, l := &full{}, &low{-1, -1}
		var signed []vote
		for i := 0; i < 12; i++ {
			s := r.Intn(10)
			v := vote{s, s + 1 + r.Intn(6)}
			if f.sign(v) {
				nf++
			}
			if l.sign(v) {
				nl++
				for _, o := range signed {
					if slashable(o, v) {
						bad++
					}
				}
				signed = append(signed, v)
			}
		}
	}
	fmt.Printf("100000 dãy, mỗi dãy 12 phiếu ngẫu nhiên: quy tắc đầy đủ ký %d, quy tắc hai số ký %d, cặp mâu thuẫn lọt qua quy tắc hai số: %d\n", nf, nl, bad)
}
