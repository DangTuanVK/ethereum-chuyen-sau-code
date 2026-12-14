// Merkle hóa SSZ bằng tay cho header của khối beacon ở slot 15859341.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

type Chunk [32]byte

func hash2(a, b Chunk) Chunk { return sha256.Sum256(append(a[:], b[:]...)) }

// u64 viết số nguyên 64 bit theo little-endian, thêm 0 cho đủ 32 byte.
func u64(x uint64) (c Chunk) {
	binary.LittleEndian.PutUint64(c[:], x)
	return c
}

func unhex(s string) (c Chunk) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 32 {
		panic(s)
	}
	copy(c[:], b)
	return c
}

// layers trả về mọi tầng của cây Merkle, từ lá tới gốc; số lá được làm tròn
// lên lũy thừa của 2 bằng các khối 0.
func layers(leaves []Chunk) [][]Chunk {
	for len(leaves)&(len(leaves)-1) != 0 {
		leaves = append(leaves, Chunk{})
	}
	out := [][]Chunk{leaves}
	for len(leaves) > 1 {
		next := make([]Chunk, len(leaves)/2)
		for i := range next {
			next[i] = hash2(leaves[2*i], leaves[2*i+1])
		}
		leaves = next
		out = append(out, leaves)
	}
	return out
}

func main() {
	fields := []Chunk{
		u64(15859341),
		u64(1812861),
		unhex("772d4effb5879122d577d72986307c20f7387323311d3d0081f3b87d407fdac3"),
		unhex("2e3cf788c54deba49592288905798cbf5afecf4ffa00c20b97ca54a2e28fe9ee"),
		unhex("e5defe7a0d0677e3d4e0369704bee3086782e5326ccc9bbcec905e6d38295426"),
	}
	t := layers(fields)
	for d, l := range t {
		for i, c := range l {
			fmt.Printf("tầng %d nút %d (chỉ số %2d): %x\n", d, i, len(l)+i, c[:4])
		}
	}
	root := t[len(t)-1][0]
	want := unhex("3b71dbae99d514677bf6cd4904d748970e6f80410949ac55be494f6d474ce8ec")
	fmt.Printf("gốc: %x\nkhớp gốc khối trên mạng: %v\n", root, root == want)

	// Bằng chứng cho state_root, chỉ số tổng quát 11.
	g, node := 11, fields[3]
	for d := 0; g > 1; d++ {
		sib := t[d][(g^1)-len(t[d])]
		fmt.Printf("chỉ số %2d, nút anh em %2d: %x\n", g, g^1, sib[:4])
		if g&1 == 1 {
			node = hash2(sib, node)
		} else {
			node = hash2(node, sib)
		}
		g >>= 1
	}
	fmt.Println("bằng chứng đúng:", node == root)

	// Danh sách uint16 [1, 2, 3], giới hạn 16 phần tử (một khối 32 byte).
	var c Chunk
	for i, x := range []uint16{1, 2, 3} {
		binary.LittleEndian.PutUint16(c[2*i:], x)
	}
	fmt.Printf("gốc danh sách [1,2,3]: %x\n", hash2(c, u64(3)))
	fmt.Printf("gốc danh sách [1,2,3,0]: %x\n", hash2(c, u64(4)))
}
