// Xáo trộn danh sách validator: ví dụ nhỏ, đối chiếu đặc tả và đối chiếu ủy ban thật trên mạng chính.
package main

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"ethbook/ch09/pos"
)

func main() {
	seed := pos.Hash([]byte("ethbook"))
	fmt.Printf("hạt giống %x\n", seed)
	n := uint64(8)
	cur := []uint64{0, 1, 2, 3, 4, 5, 6, 7}
	for r := 0; r < 3; r++ {
		rb := []byte{byte(r)}
		pivot := binary.LittleEndian.Uint64(pos.Hash(seed, rb)[:8]) % n
		src := pos.Hash(seed, rb, []byte{0, 0, 0, 0})[0]
		fmt.Printf("vòng %d: trục %d, byte nguồn %08b;", r, pivot, src)
		for j, i := range cur {
			f := (pivot + n - i) % n
			if src>>max(i, f)&1 == 1 {
				cur[j] = f
			}
		}
		fmt.Println(" vị trí mới của 0..7:", cur)
	}
	fmt.Println("sau 90 vòng, n = 8:", pos.Permutation(8, seed))
	for _, m := range []uint64{1, 2, 255, 256, 257, 1000} {
		p := pos.Permutation(m, seed)
		seen := make([]bool, m)
		for i, v := range p {
			if seen[v] || v != pos.Shuffled(uint64(i), m, seed, pos.Rounds) {
				panic(m)
			}
			seen[v] = true
		}
		h := []byte{}
		for _, v := range p {
			h = binary.LittleEndian.AppendUint64(h, v)
		}
		fmt.Printf("n = %4d: là hoán vị, hai cách tính trùng nhau, sha256 %x\n", m, pos.Hash(h)[:6])
	}
	if len(os.Args) < 2 {
		return
	}
	// Dữ liệu tải từ một nút beacon: uyban.json và mix.json.
	dir := os.Args[1]
	var u struct {
		Data []struct {
			Index, Slot string
			Validators  []string
		}
	}
	read(dir+"/uyban.json", &u)
	var m struct{ Data struct{ Randao string } }
	read(dir+"/mix.json", &m)
	mix, _ := hex.DecodeString(m.Data.Randao[2:])
	var active []uint64
	var epoch uint64
	for _, c := range u.Data {
		epoch = num(c.Slot) / 32
		for _, v := range c.Validators {
			active = append(active, num(v))
		}
	}
	sort.Slice(active, func(i, j int) bool { return active[i] < active[j] })
	N := uint64(len(active))
	s := pos.Seed(1, epoch, mix) // DOMAIN_BEACON_ATTESTER
	t := time.Now()
	p := pos.Permutation(N, s)
	d := time.Since(t)
	perSlot := uint64(len(u.Data)) / 32
	ok, small, big := 0, int(N), 0
	for _, c := range u.Data {
		k := num(c.Slot)%32*perSlot + num(c.Index)
		a, b := N*k/uint64(len(u.Data)), N*(k+1)/uint64(len(u.Data))
		same := int(b-a) == len(c.Validators)
		for j := a; same && j < b; j++ {
			same = active[p[j]] == num(c.Validators[j-a])
		}
		if same {
			ok++
		}
		small, big = min(small, len(c.Validators)), max(big, len(c.Validators))
	}
	fmt.Printf("epoch %d: %d validator hoạt động, %d ủy ban mỗi slot, cỡ %d đến %d\n", epoch, N, perSlot, small, big)
	fmt.Printf("ủy ban tính lại trùng với nút: %d/%d (xáo trộn mất %d ms)\n", ok, len(u.Data), d.Milliseconds())
	fmt.Println("validator đầu tiên của ủy ban 0, slot đầu:", active[p[0]], active[p[1]], active[p[2]])
}

func read(f string, v any) {
	b, err := os.ReadFile(f)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		panic(err)
	}
}

func num(s string) uint64 { v, _ := strconv.ParseUint(s, 10, 64); return v }
