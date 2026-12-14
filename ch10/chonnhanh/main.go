// Ví dụ cây khối nhỏ, và sinh bộ thử ngẫu nhiên để đối chiếu với đặc tả Python.
package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"

	"ethbook/ch10/nhanh"
)

func main() {
	// 0:G - 1:A - 2:B - 3:C - 4:D ; A - 5:E - 6:F và E - 7:H
	name := []string{"G", "A", "B", "C", "D", "E", "F", "H"}
	s := &nhanh.Store{
		Parent: []int{-1, 0, 1, 2, 3, 1, 5, 5},
		Root:   []uint64{0, 1, 2, 3, 4, 5, 6, 7},
		Latest: []int{4, 3, 2, 6, 6, 7, 7, 7, 1, 5},
		Stake:  make([]uint64, 10), Equiv: make([]bool, 10), Boost: -1,
	}
	for i := range s.Stake {
		s.Stake[i] = 32
	}
	show := func(t string) {
		fmt.Print(t, ":")
		for b, w := range s.Weights() {
			fmt.Printf(" %s=%d", name[b], w)
		}
		fmt.Println(" -> đầu chuỗi", name[s.Head(0)])
	}
	show("phiếu ban đầu")
	fmt.Println("chuỗi dài nhất:", name[s.Longest()])
	s.Latest[5] = 6
	show("validator 5 đổi phiếu từ H sang F")
	s.Latest[5] = 7
	s.Boost, s.Amount = 4, 40
	show("cộng 40 cho D")
	s.Amount = 100
	show("cộng 100 cho D")
	s.Boost = -1
	s.Equiv[6], s.Equiv[7] = true, true
	show("validator 6 và 7 bị phát hiện ký mâu thuẫn")

	// Bộ thử: cây, phiếu và kết quả.
	r := rand.New(rand.NewSource(10))
	type kase struct {
		Parent, Latest, Stake, Root []int
		Equiv                       []bool
		Boost, Head                 int
		Amount                      uint64
		Weights                     []uint64
	}
	var ks []kase
	for k := 0; k < 300; k++ {
		n, m := 2+r.Intn(14), 33+r.Intn(40)
		c := kase{Boost: -1}
		t := &nhanh.Store{Boost: -1}
		for b := 0; b < n; b++ {
			p := -1
			if b > 0 {
				p = r.Intn(b)
			}
			t.Parent = append(t.Parent, p)
			c.Root = append(c.Root, r.Intn(1<<30))
			t.Root = append(t.Root, uint64(c.Root[b]))
		}
		var tot uint64
		for v := 0; v < m; v++ {
			c.Stake = append(c.Stake, 32*(1+r.Intn(3)))
			t.Stake = append(t.Stake, uint64(c.Stake[v]))
			t.Latest = append(t.Latest, r.Intn(n+1)-1)
			t.Equiv = append(t.Equiv, r.Intn(8) == 0)
			tot += t.Stake[v]
		}
		if r.Intn(2) == 0 {
			t.Boost, t.Amount = r.Intn(n), tot*1e9/32*40/100
		}
		for v := range t.Stake {
			t.Stake[v] *= 1e9
		}
		c.Parent, c.Latest, c.Equiv, c.Boost, c.Amount = t.Parent, t.Latest, t.Equiv, t.Boost, t.Amount
		c.Head, c.Weights = t.Head(0), t.Weights()
		ks = append(ks, c)
	}
	if len(os.Args) > 1 {
		b, _ := json.Marshal(ks)
		os.WriteFile(os.Args[1], b, 0o644)
	}
}
