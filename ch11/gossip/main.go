// So sánh phát tới mọi láng giềng với lưới bậc D của gossipsub và cách gửi căn bậc hai của Geth.
package main

import (
	"container/heap"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type ev struct {
	t    float64
	node int
	hop  int
}
type q []ev

func (a q) Len() int           { return len(a) }
func (a q) Less(i, j int) bool { return a[i].t < a[j].t }
func (a q) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a *q) Push(x any)        { *a = append(*a, x.(ev)) }
func (a *q) Pop() any          { o := *a; x := o[len(o)-1]; *a = o[:len(o)-1]; return x }

// graph tạo đồ thị ngẫu nhiên có bậc xấp xỉ d.
func graph(n, d int, r *rand.Rand) [][]int {
	g := make([][]int, n)
	has := map[[2]int]bool{}
	for i := 0; i < n; i++ {
		for len(g[i]) < d {
			j := r.Intn(n)
			if j == i || has[[2]int{i, j}] || len(g[j]) > d+d/2 {
				continue
			}
			has[[2]int{i, j}], has[[2]int{j, i}] = true, true
			g[i], g[j] = append(g[i], j), append(g[j], i)
		}
	}
	return g
}

// spread phát một bản tin; mỗi cạnh có độ trễ ngẫu nhiên, mỗi nút mất proc giây để kiểm tra và tuần tự gửi.
func spread(g [][]int, r *rand.Rand, size, bw float64) (times []float64, hops, copies int) {
	n := len(g)
	got := make([]float64, n)
	for i := range got {
		got[i] = math.Inf(1)
	}
	h := &q{{0, 0, 0}}
	for h.Len() > 0 {
		e := heap.Pop(h).(ev)
		copies++
		if got[e.node] <= e.t {
			continue
		}
		got[e.node] = e.t
		hops = max(hops, e.hop)
		sent := 0.0
		for _, v := range g[e.node] {
			if got[v] <= e.t {
				continue
			}
			sent += size / bw
			heap.Push(h, ev{e.t + 0.01 + sent + 0.02 + 0.08*r.ExpFloat64(), v, e.hop + 1})
		}
	}
	sort.Float64s(got)
	return got, hops, copies - 1
}

func main() {
	r := rand.New(rand.NewSource(2))
	const N = 8000
	fmt.Println("8000 nút, bản tin 100 KB, mỗi nút gửi 25 Mbit/s, độ trễ cạnh trung bình 100 ms")
	for _, d := range []int{3, 4, 6, 8, 12, 25, 50} {
		g := graph(N, d, r)
		var t50, t95, t99 float64
		cp, hp := 0, 0
		for k := 0; k < 5; k++ {
			t, h, c := spread(g, r, 100e3*8, 25e6)
			t50, t95, t99 = t50+t[N/2]/5, t95+t[N*95/100]/5, t99+t[N*99/100]/5
			cp, hp = cp+c, max(hp, h)
		}
		fmt.Printf("bậc %2d: 50%% nút %.2f s, 95%% %.2f s, 99%% %.2f s; %d bước; mỗi nút nhận %.2f bản\n", d, t50, t95, t99, hp, float64(cp)/5/N)
	}
	fmt.Println("số bước lý thuyết log(N)/log(D-1):")
	for _, d := range []int{4, 8, 50} {
		fmt.Printf("  D = %d: %.1f\n", d, math.Log(N)/math.Log(float64(d-1)))
	}
}
