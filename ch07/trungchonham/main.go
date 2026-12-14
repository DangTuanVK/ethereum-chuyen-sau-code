// Tìm tên hàm f<k>(uint256) có cùng bốn byte chọn hàm với transfer(address,uint256).
package main

import (
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/sha3"
)

func main() {
	const workers = 16
	want := [4]byte{0xa9, 0x05, 0x9c, 0xbb}
	var next atomic.Uint64
	found := make(chan uint64, workers)
	start := time.Now()
	for range workers {
		go func() {
			h := sha3.NewLegacyKeccak256()
			buf := make([]byte, 0, 64)
			var out [32]byte
			for {
				base := next.Add(1<<16) - 1<<16
				for k := base; k < base+1<<16; k++ {
					buf = strconv.AppendUint(append(buf[:0], 'f'), k, 10)
					buf = append(buf, "(uint256)"...)
					h.Reset()
					h.Write(buf)
					if s := h.Sum(out[:0]); [4]byte(s[:4]) == want {
						found <- k
						return
					}
				}
			}
		}()
	}
	k := <-found
	fmt.Printf("f%d(uint256), khoảng %d lần thử, %.0f giây với %d luồng\n", k, next.Load(), time.Since(start).Seconds(), workers)
}
