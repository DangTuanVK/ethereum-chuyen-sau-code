// Tra cứu Kademlia: ví dụ 16 nút với định danh 4 bit... 8 bit, và số bước theo số nút.
package main

import (
	"fmt"
	"math/bits"
	"math/rand"
	"sort"
)

type ID = uint64

func dist(a, b ID) uint64 { return a ^ b }

// logdist là số bit của khoảng cách: 0 nếu trùng nhau.
func logdist(a, b ID) int { return bits.Len64(a ^ b) }

// Table có tối đa k nút cho mỗi khoảng cách logarit.
type Net struct {
	dead  map[ID]bool // nút không trả lời
	k     int
	table map[ID]map[int][]ID
	ids   []ID
}

func build(ids []ID, k int, r *rand.Rand) *Net {
	n := &Net{k: k, table: map[ID]map[int][]ID{}, ids: ids}
	perm := append([]ID{}, ids...)
	sort.Slice(perm, func(i, j int) bool { return perm[i] < perm[j] })
	// Với mỗi nút và mỗi khoảng cách d, các nút phù hợp nằm trong một đoạn liên tiếp của danh sách đã sắp.
	for _, a := range ids {
		t := map[int][]ID{}
		for d := 1; d <= 64; d++ {
			lo := (a ^ 1<<(d-1)) &^ (1<<(d-1) - 1)
			hi := lo | (1<<(d-1) - 1)
			i := sort.Search(len(perm), func(i int) bool { return perm[i] >= lo })
			j := sort.Search(len(perm), func(i int) bool { return perm[i] > hi })
			if i >= j {
				continue
			}
			if j-i <= k {
				t[d] = perm[i:j]
				continue
			}
			seen := map[int]bool{}
			for len(t[d]) < k {
				x := i + r.Intn(j-i)
				if !seen[x] {
					seen[x] = true
					t[d] = append(t[d], perm[x])
				}
			}
		}
		n.table[a] = t
	}
	return n
}

// closest trả về k nút gần target nhất trong bảng của a.
func (n *Net) closest(a, target ID) []ID {
	var l []ID
	for _, b := range n.table[a] {
		l = append(l, b...)
	}
	sort.Slice(l, func(i, j int) bool { return dist(l[i], target) < dist(l[j], target) })
	return l[:min(len(l), n.k)]
}

// lookup trả về số vòng và số truy vấn; mỗi vòng hỏi alpha nút gần nhất chưa hỏi.
func (n *Net) lookup(from, target ID, alpha int, trace bool) (rounds, queries int, found bool) {
	asked := map[ID]bool{from: true}
	seen := map[ID]bool{from: true}
	var res []ID
	add := func(l []ID) {
		for _, x := range l {
			if !seen[x] {
				seen[x] = true
				res = append(res, x)
			}
		}
		sort.Slice(res, func(i, j int) bool { return dist(res[i], target) < dist(res[j], target) })
		res = res[:min(len(res), n.k)]
	}
	add(n.closest(from, target))
	for {
		var ask []ID
		for _, x := range res {
			if !asked[x] && len(ask) < alpha {
				ask = append(ask, x)
				asked[x] = true
			}
		}
		if len(ask) == 0 {
			return rounds, queries, len(res) > 0 && res[0] == target
		}
		if trace {
			fmt.Printf("  vòng %d: gần nhất đã biết %v (khoảng cách %d), hỏi %v\n", rounds+1, res[0], dist(res[0], target), ask)
		}
		if res[0] != target {
			rounds++ // chỉ đếm vòng trước khi tìm thấy đích
		}
		for _, x := range ask {
			queries++
			if !n.dead[x] {
				add(n.closest(x, target))
			} else {
				for i := range res { // loại nút không trả lời
					if res[i] == x && x != target {
						res = append(res[:i], res[i+1:]...)
						break
					}
				}
			}
		}
	}
}

func main() {
	r := rand.New(rand.NewSource(1))
	ids := []ID{3, 14, 27, 38, 49, 61, 77, 90, 102, 119, 131, 150, 173, 198, 221, 244}
	n := build(ids, 2, r)
	fmt.Println("bảng của nút 14:")
	for d := 8; d >= 1; d-- {
		if l := n.table[14][d]; len(l) > 0 {
			fmt.Printf("  khoảng cách logarit %d: %v\n", d, l)
		}
	}
	fmt.Println("nút 14 tìm nút 221:")
	fmt.Println(n.lookup(14, 221, 1, true))

	for _, N := range []int{100, 1000, 10000, 100000} {
		ids := make([]ID, N)
		for i := range ids {
			ids[i] = r.Uint64()
		}
		n := build(ids, 16, r)
		sr, sq, miss, size, mx := 0, 0, 0, 0, 0
		const T = 2000
		for i := 0; i < T; i++ {
			a, b := ids[r.Intn(N)], ids[r.Intn(N)]
			if a == b {
				continue
			}
			x, q, ok := n.lookup(a, b, 3, false)
			sr, sq, mx = sr+x, sq+q, max(mx, x)
			if !ok {
				miss++
			}
			for _, l := range n.table[a] {
				size += len(l)
			}
		}
		fmt.Printf("N = %6d: trung bình %.2f vòng (nhiều nhất %d), %.1f truy vấn, bảng %d mục, không tìm thấy %d/%d\n", N, float64(sr)/T, mx, float64(sq)/T, size/T, miss, T)
	}
	fmt.Println("nút không trả lời, N = 10000:")
	ids = make([]ID, 10000)
	for i := range ids {
		ids[i] = r.Uint64()
	}
	for _, k := range []int{4, 16} {
		n := build(ids, k, r)
		for _, f := range []float64{0, 0.1, 0.3, 0.5, 0.7} {
			n.dead = map[ID]bool{}
			for _, x := range ids {
				if r.Float64() < f {
					n.dead[x] = true
				}
			}
			sr, sq, miss, T := 0, 0, 0, 0
			for T < 2000 {
				a, b := ids[r.Intn(len(ids))], ids[r.Intn(len(ids))]
				if a == b || n.dead[a] || n.dead[b] {
					continue
				}
				T++
				x, q, ok := n.lookup(a, b, 3, false)
				sr, sq = sr+x, sq+q
				if !ok {
					miss++
				}
			}
			fmt.Printf("  k = %2d, %2.0f%% hỏng: %.2f vòng, %.1f truy vấn, thất bại %.1f%%\n", k, 100*f, float64(sr)/float64(T), float64(sq)/float64(T), 100*float64(miss)/float64(T))
		}
	}
}
