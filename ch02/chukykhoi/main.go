// Xác minh chữ ký BLS thật của bên đề xuất khối beacon ở slot 15859341.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"

	blst "github.com/supranational/blst/bindings/go"
)

type Chunk [32]byte

func unhex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// pad đệm byte 0 cho đủ 32 byte.
func pad(b []byte) (c Chunk) {
	copy(c[:], b)
	return c
}

// container tính gốc SSZ từ gốc của các trường.
func container(f ...Chunk) Chunk {
	for len(f)&(len(f)-1) != 0 {
		f = append(f, Chunk{})
	}
	for len(f) > 1 {
		for i := 0; i < len(f)/2; i++ {
			f[i] = sha256.Sum256(append(f[2*i][:], f[2*i+1][:]...))
		}
		f = f[:len(f)/2]
	}
	return f[0]
}

// domain ghép 4 byte loại thông điệp với 28 byte đầu của gốc ForkData.
func domain(kind, version, genesisRoot []byte) Chunk {
	fork := container(pad(version), pad(genesisRoot))
	return pad(append(append([]byte{}, kind...), fork[:28]...))
}

func main() {
	dst := []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_")
	genesisRoot := unhex("4b363db94e286120d76eb905340fdd4e54bfe9f06bf33ff6cf5ad27f511bfe95")
	block := unhex("3b71dbae99d514677bf6cd4904d748970e6f80410949ac55be494f6d474ce8ec")
	pk := new(blst.P1Affine).Uncompress(unhex("b28ee6d3b4042641906f9668f3142f6c0faf90ca5c2fe7ebddda182144a0eb871a0dcd69098bbadc80f26dff718dba65"))
	sig := new(blst.P2Affine).Uncompress(unhex("84d3bf4ae8791b0b1aad1cb0d1b916bfe4430a8c60019c338302e3b128c93fc69109d464a03aaa8535e2fb8d2f25884018b336270968b481f39ffb54c0e4c7fc3eaf60955b3b4a1cb85da5adf7a436b8cef85e9fc09256e4bc03fd2d741e062a"))

	check := func(name string, kind, version []byte) {
		d := domain(kind, version, genesisRoot)
		root := container(pad(block), d)
		fmt.Printf("%-22s miền %x... gốc ký %x... hợp lệ: %v\n", name, d[:8], root[:8], sig.Verify(true, pk, true, root[:], dst))
	}
	check("đề xuất khối, Fulu", []byte{0, 0, 0, 0}, []byte{6, 0, 0, 0})
	check("chứng thực, Fulu", []byte{1, 0, 0, 0}, []byte{6, 0, 0, 0})
	check("đề xuất khối, Electra", []byte{0, 0, 0, 0}, []byte{5, 0, 0, 0})
	fmt.Println("ký trực tiếp gốc khối, không có miền:", sig.Verify(true, pk, true, block, dst))
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], 1812861)
	fmt.Printf("lá proposer_index: %x\n", b)
}
