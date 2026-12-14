// Package nhanh cài đặt LMD-GHOST có proposer boost và quy tắc chốt của Casper FFG.
package nhanh

import "slices"

// Store là dữ liệu chọn nhánh của một nút; khối được đánh số theo thứ tự thêm vào.
type Store struct {
	Parent []int // Parent[0] = -1
	Slot   []int
	Root   []uint64 // thay cho gốc khối, dùng khi hai nhánh bằng nhau
	Latest []int    // khối mà validator bỏ phiếu gần nhất, -1 nếu chưa có
	Stake  []uint64
	Equiv  []bool
	Boost  int // khối được cộng trọng số, -1 nếu không có
	Amount uint64
}

// Weights cộng phiếu vào khối được chọn và mọi tổ tiên. Cha luôn có số nhỏ hơn con.
func (s *Store) Weights() []uint64 {
	w := make([]uint64, len(s.Parent))
	for v, b := range s.Latest {
		if b >= 0 && !s.Equiv[v] {
			w[b] += s.Stake[v]
		}
	}
	if s.Boost >= 0 {
		w[s.Boost] += s.Amount
	}
	for b := len(w) - 1; b > 0; b-- {
		w[s.Parent[b]] += w[b]
	}
	return w
}

// Head đi từ khối root, mỗi bước chọn con nặng nhất.
func (s *Store) Head(root int) int {
	w := s.Weights()
	for {
		best := -1
		for b := root + 1; b < len(w); b++ {
			if s.Parent[b] == root && (best < 0 || w[b] > w[best] || w[b] == w[best] && s.Root[b] > s.Root[best]) {
				best = b
			}
		}
		if best < 0 {
			return root
		}
		root = best
	}
}

// Longest trả về khối có slot lớn nhất trong các khối ở xa gốc nhất.
func (s *Store) Longest() int {
	h := make([]int, len(s.Parent))
	for b := 1; b < len(h); b++ {
		h[b] = h[s.Parent[b]] + 1
	}
	return slices.Index(h, slices.Max(h))
}

// FFG là phần trạng thái dùng để biện minh và chốt; chỉ giữ số epoch.
type FFG struct {
	Bits                     [4]bool // Bits[i]: epoch hiện tại trừ i đã được biện minh
	PrevJust, Just, Finalize int
}

// End xử lý cuối epoch e; prev và cur cho biết phiếu cho đích của e-1 và e có đạt 2/3 hay không.
func (f *FFG) End(e int, prev, cur bool) {
	oldPrev, old := f.PrevJust, f.Just
	f.PrevJust = f.Just
	copy(f.Bits[1:], f.Bits[:3])
	f.Bits[0] = false
	if prev {
		f.Just, f.Bits[1] = e-1, true
	}
	if cur {
		f.Just, f.Bits[0] = e, true
	}
	b := f.Bits
	if b[1] && b[2] && b[3] && oldPrev+3 == e {
		f.Finalize = oldPrev
	}
	if b[1] && b[2] && oldPrev+2 == e {
		f.Finalize = oldPrev
	}
	if b[0] && b[1] && b[2] && old+2 == e {
		f.Finalize = old
	}
	if b[0] && b[1] && old+1 == e {
		f.Finalize = old
	}
}
