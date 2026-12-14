// Keccak-256 viết lại từ đầu, đối chiếu với gói crypto của Geth và FIPS 202.
package main

import (
	"bytes"
	"crypto/sha3"
	"encoding/binary"
	"fmt"
	"math/bits"

	"github.com/ethereum/go-ethereum/crypto"
)

const rate = 136 // 1088 bit

// constants sinh 24 hằng số vòng bằng thanh ghi dịch 8 bit của FIPS 202.
func constants() (rc [24]uint64) {
	r := byte(1)
	for i := range rc {
		for j := 0; j < 7; j++ {
			if r&1 == 1 {
				rc[i] |= 1 << (1<<j - 1)
			}
			hi := r >> 7
			r = r<<1 ^ hi*0x71
		}
	}
	return rc
}

var rc = constants()

// permute áp dụng hoán vị f; a[x+5*y] là làn 64 bit ở cột x, hàng y.
func permute(a *[25]uint64) {
	for round := 0; round < 24; round++ {
		// theta: trộn chẵn lẻ của các cột
		var c [5]uint64
		for x := range c {
			c[x] = a[x] ^ a[x+5] ^ a[x+10] ^ a[x+15] ^ a[x+20]
		}
		for i := range a {
			a[i] ^= c[(i+4)%5] ^ bits.RotateLeft64(c[(i+1)%5], 1)
		}
		// rho và pi: quay từng làn và đổi vị trí
		x, y, t := 1, 0, a[1]
		for s := 1; s <= 24; s++ {
			x, y = y, (2*x+3*y)%5
			t, a[x+5*y] = a[x+5*y], bits.RotateLeft64(t, s*(s+1)/2%64)
		}
		// chi: bước phi tuyến duy nhất
		for y := 0; y < 25; y += 5 {
			r := [5]uint64(a[y : y+5])
			for x := range r {
				a[y+x] = r[x] ^ (^r[(x+1)%5] & r[(x+2)%5])
			}
		}
		// iota: cộng hằng số vòng
		a[0] ^= rc[round]
	}
}

// sponge băm m với byte phân biệt miền suffix (0x01: Keccak, 0x06: SHA-3).
func sponge(m []byte, suffix byte) []byte {
	p := append(bytes.Clone(m), suffix)
	for len(p)%rate != 0 {
		p = append(p, 0)
	}
	p[len(p)-1] |= 0x80
	var a [25]uint64
	for ; len(p) > 0; p = p[rate:] {
		for i := 0; i < rate/8; i++ {
			a[i] ^= binary.LittleEndian.Uint64(p[8*i:])
		}
		permute(&a)
	}
	out := make([]byte, 32)
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint64(out[8*i:], a[i])
	}
	return out
}

func main() {
	ok := true
	for n := 0; n <= 1000; n++ {
		m := bytes.Repeat([]byte{byte(n)}, n)
		s := sha3.Sum256(m)
		ok = ok && bytes.Equal(sponge(m, 0x01), crypto.Keccak256(m)) && bytes.Equal(sponge(m, 0x06), s[:])
	}
	fmt.Println("khớp Geth và crypto/sha3 với mọi độ dài 0..1000:", ok)
	a, b := sponge([]byte("Alice"), 0x01), sponge([]byte("Alicf"), 0x01)
	diff := 0
	for i := range a {
		diff += bits.OnesCount8(a[i] ^ b[i])
	}
	fmt.Printf("Keccak(Alice) = %x\nKeccak(Alicf) = %x\nsố bit khác nhau: %d/256\n", a, b, diff)
	fmt.Printf("transfer(address,uint256): %x\n", sponge([]byte("transfer(address,uint256)"), 1)[:4])
}
