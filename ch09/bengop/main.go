// Chọn bên gộp chứng thực bằng chữ ký trên số slot, với chữ ký BLS thật và khóa thử.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"runtime"
	"sync"

	blst "github.com/supranational/blst/bindings/go"
)

const (
	committee = 349 // cỡ ủy ban đo được ngày 14/12/2026
	target    = 16  // TARGET_AGGREGATORS_PER_COMMITTEE
	slots     = 320
)

var dst = []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_")

func sum(b ...[]byte) []byte {
	h := sha256.New()
	for _, x := range b {
		h.Write(x)
	}
	return h.Sum(nil)
}

// signingRoot là giá trị được ký của một số slot trên miền DOMAIN_SELECTION_PROOF (0x05000000).
func signingRoot(slot uint64) []byte {
	gvr, _ := hex.DecodeString("4b363db94e286120d76eb905340fdd4e54bfe9f06bf33ff6cf5ad27f511bfe95")
	version := make([]byte, 32)
	version[0] = 6 // Fulu
	domain := append([]byte{5, 0, 0, 0}, sum(version, gvr)[:28]...)
	leaf := make([]byte, 32)
	binary.LittleEndian.PutUint64(leaf, slot)
	return sum(leaf, domain)
}

// IsAggregator theo specs/phase0/validator.md.
func IsAggregator(size int, sig []byte) bool {
	modulo := uint64(max(1, size/target))
	return binary.LittleEndian.Uint64(sum(sig)[:8])%modulo == 0
}

func main() {
	var keys []*blst.SecretKey
	for i := 0; i < committee; i++ {
		keys = append(keys, blst.KeyGen(sum([]byte(fmt.Sprintf("khoa thu %d", i)))))
	}
	first := uint64(15870894)
	count := make([]int, slots)
	times := make([]int, committee) // số lần mỗi validator được chọn
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, min(16, runtime.NumCPU()))
	for s := range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			root := signingRoot(first + uint64(s))
			var won []int
			for i, k := range keys {
				if IsAggregator(committee, new(blst.P2Affine).Sign(k, root, dst).Compress()) {
					won = append(won, i)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			count[s] = len(won)
			for _, i := range won {
				times[i]++
			}
		}()
	}
	wg.Wait()
	m := committee / target
	total, lo, hi := 0, committee, 0
	for _, c := range count {
		total, lo, hi = total+c, min(lo, c), max(hi, c)
	}
	mean := float64(total) / slots
	v := 0.0
	for _, c := range count {
		v += (float64(c) - mean) * (float64(c) - mean)
	}
	p := 1 / float64(m)
	fmt.Printf("ủy ban %d, modulo %d, %d slot (%d chữ ký)\n", committee, m, slots, committee*slots)
	fmt.Printf("số bên gộp mỗi slot: trung bình %.2f (lý thuyết %.2f), độ lệch chuẩn %.2f (lý thuyết %.2f), ít nhất %d, nhiều nhất %d\n",
		mean, committee*p, math.Sqrt(v/slots), math.Sqrt(committee*p*(1-p)), lo, hi)
	fmt.Printf("xác suất một ủy ban không có bên gộp: %.2e\n", math.Pow(1-p, committee))
	never, most := 0, 0
	for _, t := range times {
		most = max(most, t)
		if t == 0 {
			never++
		}
	}
	fmt.Printf("mỗi validator được chọn trung bình %.1f lần, nhiều nhất %d, chưa lần nào: %d\n", float64(total)/committee, most, never)

	// Người khác kiểm tra được bằng khóa công khai; người ký không đổi được kết quả.
	root := signingRoot(first)
	sig := new(blst.P2Affine).Sign(keys[0], root, dst)
	again := new(blst.P2Affine).Sign(keys[0], root, dst)
	pk := new(blst.P1Affine).From(keys[0])
	fmt.Printf("ký hai lần cho cùng kết quả: %v; kiểm tra bằng khóa công khai: %v; dùng chữ ký của slot sau: %v\n",
		sig.Equals(again), sig.Verify(true, pk, true, root, dst), new(blst.P2Affine).Sign(keys[0], signingRoot(first+1), dst).Verify(true, pk, true, root, dst))
}
