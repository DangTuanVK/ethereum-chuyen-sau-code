// Nhóm cột mà một nút phải giữ, theo định danh; phân bố trên mạng 8000 nút.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"

	"github.com/holiman/uint256"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/crypto"
)

func groups(id *uint256.Int, c int) []int {
	var g []int
	x := new(uint256.Int).Set(id)
	for len(g) < c {
		b := x.Bytes32()
		slices.Reverse(b[:]) // thứ tự byte nhỏ trước
		h := sha256.Sum256(b[:])
		v := int(binary.LittleEndian.Uint64(h[:8]) % 128)
		if !slices.Contains(g, v) {
			g = append(g, v)
		}
		x.AddUint64(x, 1)
	}
	slices.Sort(g)
	return g
}

func main() {
	id := new(uint256.Int).SetBytes(crypto.Keccak256(crypto.FromECDSAPub(&mang.AliceKey.PublicKey)[1:]))
	fmt.Printf("định danh %s...\n", id.Hex()[:18])
	for _, c := range []int{4, 8, 12} {
		fmt.Printf("  %2d nhóm: %v\n", c, groups(id, c))
	}
	r := rand.New(rand.NewSource(1))
	cnt := make([]int, 128)
	for i := 0; i < 8000; i++ {
		var b [32]byte
		r.Read(b[:])
		for _, g := range groups(new(uint256.Int).SetBytes(b[:]), 4) {
			cnt[g]++
		}
	}
	slices.Sort(cnt)
	fmt.Printf("8000 nút, 4 nhóm mỗi nút: mỗi cột có từ %d tới %d nút giữ, trung bình %d\n", cnt[0], cnt[127], 8000*4/128)
}
