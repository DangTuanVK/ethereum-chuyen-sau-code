// Package pos viết lại bằng Go một số hàm của đặc tả lớp đồng thuận (Fulu).
package pos

import (
	"crypto/sha256"
	"encoding/binary"
	"math/big"
)

const (
	Rounds         = 90
	SlotsPerEpoch  = 32
	Increment      = 1_000_000_000 // 1 ETH tính bằng gwei
	MaxEffective   = 2048 * Increment
	MaxRandomValue = 1<<16 - 1
)

func le(v uint64, n int) []byte {
	b := binary.LittleEndian.AppendUint64(nil, v)
	return b[:n]
}

func Hash(parts ...[]byte) []byte {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}

// Shuffled trả về vị trí của một chỉ số sau rounds vòng hoán đổi.
func Shuffled(i, n uint64, seed []byte, rounds int) uint64 {
	for r := 0; r < rounds; r++ {
		rb := []byte{byte(r)}
		pivot := binary.LittleEndian.Uint64(Hash(seed, rb)[:8]) % n
		flip := (pivot + n - i) % n
		pos := max(i, flip)
		src := Hash(seed, rb, le(pos/256, 4))
		if src[pos%256/8]>>(pos%8)&1 == 1 {
			i = flip
		}
	}
	return i
}

// Permutation xáo trộn cả danh sách; mỗi vòng chỉ băm một lần cho 256 vị trí.
func Permutation(n uint64, seed []byte) []uint64 {
	p := make([]uint64, n)
	for i := range p {
		p[i] = uint64(i)
	}
	src := make([][]byte, n/256+1)
	for r := 0; r < Rounds; r++ {
		rb := []byte{byte(r)}
		pivot := binary.LittleEndian.Uint64(Hash(seed, rb)[:8]) % n
		for k := range src {
			src[k] = Hash(seed, rb, le(uint64(k), 4))
		}
		for j, i := range p {
			flip := (pivot + n - i) % n
			pos := max(i, flip)
			if src[pos/256][pos%256/8]>>(pos%8)&1 == 1 {
				p[j] = flip
			}
		}
	}
	return p
}

// Seed là hạt giống của một epoch; mix là giá trị RANDAO ở cuối epoch e-2.
func Seed(domain, epoch uint64, mix []byte) []byte { return Hash(le(domain, 4), le(epoch, 8), mix) }

// Proposer trả về vị trí trong danh sách hoạt động và số ứng viên đã xét.
func Proposer(n uint64, seed []byte, eff func(uint64) uint64) (uint64, int) {
	for i := uint64(0); ; i++ {
		c := Shuffled(i%n, n, seed, Rounds)
		b := Hash(seed, le(i/16, 8))
		r := uint64(binary.LittleEndian.Uint16(b[i%16*2:]))
		l := new(big.Int).Mul(big.NewInt(int64(eff(c))), big.NewInt(MaxRandomValue))
		if l.Cmp(new(big.Int).Mul(big.NewInt(MaxEffective), big.NewInt(int64(r)))) >= 0 {
			return c, int(i) + 1
		}
	}
}

// SlotSeed là hạt giống chọn người đề xuất của một slot.
func SlotSeed(seed []byte, slot uint64) []byte { return Hash(seed, le(slot, 8)) }
