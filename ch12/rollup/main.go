// Rollup thu nhỏ: 8 tài khoản, cây Merkle trạng thái, lô giao dịch, và trò chơi chia đôi khi có gốc sai.
package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const N = 8 // số tài khoản, cây sâu 3

type State [N]struct{ Bal, Nonce uint64 }

type Tx struct {
	From, To byte
	Amount   uint64
}

func leaf(bal, nonce uint64) common.Hash {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:], bal)
	binary.BigEndian.PutUint64(b[8:], nonce)
	return crypto.Keccak256Hash(b[:])
}

func (s *State) tree() [][]common.Hash {
	l := make([]common.Hash, N)
	for i := range l {
		l[i] = leaf(s[i].Bal, s[i].Nonce)
	}
	t := [][]common.Hash{l}
	for len(l) > 1 {
		var up []common.Hash
		for i := 0; i < len(l); i += 2 {
			up = append(up, crypto.Keccak256Hash(l[i][:], l[i+1][:]))
		}
		t, l = append(t, up), up
	}
	return t
}

func (s *State) Root() common.Hash { return s.tree()[3][0] }

func (s *State) Prove(i byte) (p [3]common.Hash) {
	t := s.tree()
	for d := 0; d < 3; d++ {
		p[d] = t[d][int(i)>>d^1]
	}
	return
}

func fold(l common.Hash, i byte, p [3]common.Hash) common.Hash {
	for d := 0; d < 3; d++ {
		if i>>d&1 == 0 {
			l = crypto.Keccak256Hash(l[:], p[d][:])
		} else {
			l = crypto.Keccak256Hash(p[d][:], l[:])
		}
	}
	return l
}

// Apply là hàm chuyển trạng thái của lớp 2.
func (s *State) Apply(t Tx) {
	if s[t.From].Bal < t.Amount {
		return // giao dịch không hợp lệ không đổi trạng thái
	}
	s[t.From].Bal -= t.Amount
	s[t.From].Nonce++
	s[t.To].Bal += t.Amount
}

// Step là phần chạy trên lớp 1: kiểm tra một giao dịch chỉ từ gốc và hai bằng chứng Merkle.
func Step(pre common.Hash, t Tx, fb, fn uint64, fp [3]common.Hash, tb, tn uint64, tp [3]common.Hash) (common.Hash, error) {
	if fold(leaf(fb, fn), t.From, fp) != pre {
		return common.Hash{}, errors.New("bằng chứng người gửi sai")
	}
	if fb < t.Amount {
		return pre, nil
	}
	mid := fold(leaf(fb-t.Amount, fn+1), t.From, fp)
	if fold(leaf(tb, tn), t.To, tp) != mid { // bằng chứng người nhận tính trên cây đã trừ tiền người gửi
		return common.Hash{}, errors.New("bằng chứng người nhận sai")
	}
	return fold(leaf(tb+t.Amount, tn), t.To, tp), nil
}

func main() {
	r := rand.New(rand.NewSource(6))
	var s State
	for i := range s {
		s[i].Bal = 1000
	}
	const M = 1024
	txs := make([]Tx, M)
	for i := range txs {
		txs[i] = Tx{byte(r.Intn(N)), byte(r.Intn(N)), uint64(r.Intn(300))}
	}
	run := func(cheat int) []common.Hash { // gốc sau mỗi bước; từ bước cheat, bên nộp lô tự cộng tiền
		st := s
		h := []common.Hash{st.Root()}
		for i, t := range txs {
			st.Apply(t)
			if i == cheat {
				st[7].Bal += 1_000_000
			}
			h = append(h, st.Root())
		}
		return h
	}
	honest, claim := run(-1), run(617)
	fmt.Printf("lô %d giao dịch; gốc trước %x, gốc đúng %x, gốc được nộp %x\n", M, honest[0][:4], honest[M][:4], claim[M][:4])

	lo, hi, round := 0, M, 0 // hai bên đồng ý ở lo, bất đồng ở hi
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		round++
		agree := claim[mid] == honest[mid]
		if round <= 3 || hi-lo <= 4 {
			fmt.Printf("  vòng %2d: đoạn [%d, %d], so sánh gốc ở bước %d: giống nhau %v\n", round, lo, hi, mid, agree)
		}
		if agree {
			lo = mid
		} else {
			hi = mid
		}
	}
	fmt.Printf("sau %d vòng: bất đồng ở giao dịch %d (từ 0)\n", round, lo)

	// Bên phản đối cung cấp bằng chứng cho đúng một giao dịch.
	st := s
	for _, t := range txs[:lo] {
		st.Apply(t)
	}
	t := txs[lo]
	fp := st.Prove(t.From)
	fb, fn := st[t.From].Bal, st[t.From].Nonce
	md := st
	if fb >= t.Amount {
		md[t.From].Bal -= t.Amount
		md[t.From].Nonce++
	}
	got, err := Step(claim[lo], t, fb, fn, fp, md[t.To].Bal, md[t.To].Nonce, md.Prove(t.To))
	fmt.Printf("lớp 1 chạy lại giao dịch %d: lỗi %v, gốc tính được %x, gốc được nộp %x -> bên nộp lô sai: %v\n", lo, err, got[:4], claim[lo+1][:4], got != claim[lo+1])

	// Kiểm tra Step với mọi giao dịch của chuỗi đúng.
	st, ok := s, 0
	for i, t := range txs {
		fb, fn, fp := st[t.From].Bal, st[t.From].Nonce, st.Prove(t.From)
		md := st
		if fb >= t.Amount {
			md[t.From].Bal -= t.Amount
			md[t.From].Nonce++
		}
		g, err := Step(honest[i], t, fb, fn, fp, md[t.To].Bal, md[t.To].Nonce, md.Prove(t.To))
		if err == nil && g == honest[i+1] {
			ok++
		}
		st.Apply(t)
	}
	fmt.Printf("hàm kiểm tra một bước khớp với chuỗi đúng: %d/%d\n", ok, M)
	fmt.Println("dữ liệu mỗi giao dịch trong lô: 10 byte; bằng chứng một bước:", 2*(16+96), "byte")
}
