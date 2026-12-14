// Phát hiện phiếu kép và phiếu bao bằng hai mảng khoảng cách, đối chiếu với so sánh từng cặp.
package main

import (
	"fmt"
	"math/rand"
	"time"
)

type vote struct{ s, t int }

func surround(a, b vote) bool { return a.s < b.s && b.t < a.t || b.s < a.s && a.t < b.t }

// Spans lưu cho mỗi epoch e: Min[e] là đích nhỏ nhất trong các phiếu có nguồn > e,
// Max[e] là đích lớn nhất trong các phiếu có nguồn < e; Seen[t] là phiếu có đích t.
type Spans struct {
	Min, Max []int
	Seen     map[int]vote
	Steps    int
}

func New(n int) *Spans {
	s := &Spans{Min: make([]int, n), Max: make([]int, n), Seen: map[int]vote{}}
	for i := range s.Min {
		s.Min[i] = 1 << 30
	}
	return s
}

// Add kiểm tra phiếu mới và cập nhật hai mảng. Trả về "" nếu không mâu thuẫn.
func (p *Spans) Add(v vote) string {
	r := ""
	if o, ok := p.Seen[v.t]; ok && o != v {
		r = "kép"
	} else if p.Min[v.s] < v.t {
		r = "bao phiếu cũ"
	} else if p.Max[v.s] > v.t {
		r = "bị phiếu cũ bao"
	}
	p.Seen[v.t] = v
	for e := v.s - 1; e >= 0 && p.Min[e] > v.t; e-- {
		p.Min[e] = v.t
		p.Steps++
	}
	for e := v.s + 1; e < v.t; e++ { // phiếu bị bao có nguồn nhỏ hơn v.t
		p.Max[e] = max(p.Max[e], v.t)
		p.Steps++
	}
	return r
}

func main() {
	p := New(12)
	for _, v := range []vote{{3, 4}, {4, 5}, {5, 6}, {3, 5}, {4, 7}, {7, 11}, {8, 10}} {
		fmt.Printf("phiếu %d->%-2d: %s\n", v.s, v.t, p.Add(v))
	}
	fmt.Println("Min:", p.Min, "\nMax:", p.Max)

	r := rand.New(rand.NewSource(4))
	n, bad := 0, 0
	for k := 0; k < 20000; k++ {
		p := New(40)
		var old []vote
		for i := 0; i < 15; i++ {
			s := r.Intn(30)
			v := vote{s, s + 1 + r.Intn(8)}
			want := false
			for _, o := range old {
				want = want || surround(o, v) || o.t == v.t && o != v
			}
			if (p.Add(v) != "") != want {
				bad++
			}
			old = append(old, v)
			n++
			if want { // đã có bằng chứng, không cần theo dõi tiếp
				break
			}
		}
	}
	fmt.Printf("%d phiếu ngẫu nhiên: %d kết quả khác so sánh từng cặp\n", n, bad)

	// Trường hợp bình thường: 4096 epoch, mỗi epoch một phiếu e-1 -> e.
	q := New(4200)
	t := time.Now()
	for e := 1; e < 4096; e++ {
		if q.Add(vote{e - 1, e}) != "" {
			panic("sai")
		}
	}
	fmt.Printf("4095 phiếu liên tiếp: trung bình %.1f ô được ghi mỗi phiếu, %v mỗi phiếu\n", float64(q.Steps)/4095, time.Since(t)/4095)
}
