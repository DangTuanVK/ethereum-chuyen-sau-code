// Ô dữ liệu và bằng chứng KZG thật: tạo, kiểm tra, khôi phục blob từ một nửa số ô.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/crypto/kzg4844"
)

func ms(t time.Time) string {
	return fmt.Sprintf("%.1f ms", float64(time.Since(t).Microseconds())/1000)
}

func main() {
	kzg4844.Warmup()
	r := rand.New(rand.NewSource(12))
	var b kzg4844.Blob
	for i := 0; i < 4096; i++ {
		r.Read(b[32*i+1 : 32*i+32]) // byte đầu bằng 0 để nhỏ hơn cấp của trường
	}
	t := time.Now()
	c := mang.Must(kzg4844.BlobToCommitment(&b))
	fmt.Printf("blob %d byte; cam kết %x... (%s)\n", len(b), c[:8], ms(t))
	fmt.Printf("versioned hash %x...\n", kzg4844.CalcBlobHashV1(sha256.New(), &c))
	t = time.Now()
	proofs := mang.Must(kzg4844.ComputeCellProofs(&b))
	fmt.Printf("%d bằng chứng ô, mỗi bằng chứng %d byte (%s)\n", len(proofs), len(proofs[0]), ms(t))
	t = time.Now()
	cells := mang.Must(kzg4844.ComputeCells([]kzg4844.Blob{b}))
	fmt.Printf("%d ô, mỗi ô %d byte (%s)\n", len(cells), len(cells[0]), ms(t))
	same := true
	for i := 0; i < 64; i++ {
		same = same && string(cells[i][:]) == string(b[i*2048:(i+1)*2048])
	}
	fmt.Println("64 ô đầu trùng với dữ liệu gốc của blob:", same)

	t = time.Now()
	err := kzg4844.VerifyCells(cells[70:71], []kzg4844.Commitment{c}, proofs[70:71], []uint64{70})
	fmt.Println("kiểm tra một ô:", err == nil, ms(t))
	idx := make([]uint64, 128)
	for i := range idx {
		idx[i] = uint64(i)
	}
	t = time.Now()
	err = kzg4844.VerifyCells(cells, []kzg4844.Commitment{c}, proofs, idx)
	fmt.Println("kiểm tra cả 128 ô một lượt:", err == nil, ms(t))
	bad := cells[70]
	bad[40] ^= 1
	fmt.Println("ô bị sửa một bit:", kzg4844.VerifyCells([]kzg4844.Cell{bad}, []kzg4844.Commitment{c}, proofs[70:71], []uint64{70}))
	fmt.Println("đúng ô nhưng sai vị trí:", kzg4844.VerifyCells(cells[70:71], []kzg4844.Commitment{c}, proofs[70:71], []uint64{71}))

	perm := r.Perm(128)[:64]
	have := map[int]bool{}
	for _, i := range perm {
		have[i] = true
	}
	var cs []kzg4844.Cell
	var is []uint64
	for i := 0; i < 128; i++ {
		if have[i] {
			cs, is = append(cs, cells[i]), append(is, uint64(i))
		}
	}
	t = time.Now()
	rec := mang.Must(kzg4844.RecoverBlobs(cs, is))
	fmt.Println("khôi phục từ 64 ô ngẫu nhiên:", rec[0] == b, ms(t))
	_, err = kzg4844.RecoverBlobs(cs[:63], is[:63])
	fmt.Println("khôi phục từ 63 ô:", err)
}
