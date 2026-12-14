// Cam kết KZG cho một blob bằng gói crypto/kzg4844 của Geth.
package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"time"

	"github.com/ethereum/go-ethereum/crypto/kzg4844"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	kzg4844.Warmup()
	blob := new(kzg4844.Blob)
	copy(blob[1:], "Alice gửi Bob 70 token") // byte đầu bằng 0 để phần tử nhỏ hơn r
	t := time.Now()
	c := must(kzg4844.BlobToCommitment(blob))
	tc := time.Since(t)
	vh := kzg4844.CalcBlobHashV1(sha256.New(), &c)
	fmt.Printf("blob %d byte, cam kết %d byte: %x\nversioned hash: %x\n", len(blob), len(c), c, vh)

	z := kzg4844.Point{31: 2}
	t = time.Now()
	proof, y, err := kzg4844.ComputeProof(blob, z)
	if err != nil {
		log.Fatal(err)
	}
	tp := time.Since(t)
	t = time.Now()
	err = kzg4844.VerifyProof(c, z, y, proof)
	tv := time.Since(t)
	fmt.Printf("f(2) = %x\nbằng chứng %d byte, lỗi: %v\n", y, len(proof), err)
	y[31] ^= 1
	fmt.Println("đổi một bit của f(2):", kzg4844.VerifyProof(c, z, y, proof))
	fmt.Println("cam kết", tc.Round(time.Millisecond), "mở", tp.Round(time.Millisecond), "kiểm tra", tv.Round(10*time.Microsecond))
}
