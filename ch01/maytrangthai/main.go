// Máy trạng thái thu nhỏ: ba nút chạy cùng một dãy giao dịch token.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
)

// State ánh xạ tên tài khoản sang số dư token.
type State map[string]uint64

// Tx là một lệnh chuyển token.
type Tx struct {
	From, To string
	Amount   uint64
}

// Apply là hàm chuyển trạng thái của một giao dịch. Giao dịch
// thất bại vẫn được ghi nhận nhưng không làm đổi trạng thái.
func Apply(s State, t Tx) (State, bool) {
	if s[t.From] < t.Amount {
		return s, false
	}
	next := maps.Clone(s)
	next[t.From] -= t.Amount
	next[t.To] += t.Amount
	return next, true
}

// ApplyBlock áp dụng lần lượt các giao dịch của một khối.
func ApplyBlock(s State, txs []Tx) (State, []bool) {
	var status []bool
	for _, t := range txs {
		var ok bool
		s, ok = Apply(s, t)
		status = append(status, ok)
	}
	return s, status
}

// Text viết trạng thái theo thứ tự tên cố định.
func (s State) Text() string {
	var parts []string
	for _, name := range slices.Sorted(maps.Keys(s)) {
		parts = append(parts, fmt.Sprintf("%s=%d", name, s[name]))
	}
	return strings.Join(parts, ";")
}

// Digest rút gọn trạng thái thành 32 byte.
func (s State) Digest() []byte {
	return crypto.Keccak256([]byte(s.Text()))
}

func main() {
	genesis := State{"Alice": 100, "Bob": 20, "Carol": 0}
	t1 := Tx{"Alice", "Bob", 70}
	t2 := Tx{"Bob", "Carol", 50}

	runs := []struct {
		node string
		txs  []Tx
	}{
		{"nút 1 (T1, T2)", []Tx{t1, t2}},
		{"nút 2 (T1, T2)", []Tx{t1, t2}},
		{"nút 3 (T2, T1)", []Tx{t2, t1}},
	}
	for _, r := range runs {
		end, status := ApplyBlock(genesis, r.txs)
		fmt.Printf("%s: %s %v %x...\n", r.node, end.Text(), status, end.Digest()[:8])
	}
}
