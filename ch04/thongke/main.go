// Thống kê loại giao dịch và phí ưu tiên thực trả trên các khối thật.
// thongke <URL> <khối đầu> <số khối>
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strconv"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	c := mang.Must(ethclient.Dial(os.Args[1]))
	first, _ := strconv.ParseInt(os.Args[2], 10, 64)
	n, _ := strconv.ParseInt(os.Args[3], 10, 64)
	var count [5]int
	var size [5]uint64
	var create, plain, unprotected, total int
	var tips []float64
	for i := first; i < first+n; i++ {
		b := mang.Must(c.BlockByNumber(context.Background(), big.NewInt(i)))
		for _, tx := range b.Transactions() {
			total++
			count[tx.Type()]++
			size[tx.Type()] += tx.Size()
			if tx.To() == nil {
				create++
			} else if len(tx.Data()) == 0 {
				plain++
			}
			if tx.Type() == types.LegacyTxType && !tx.Protected() {
				unprotected++
			}
			tip, err := tx.EffectiveGasTip(b.BaseFee())
			if err != nil {
				panic(err)
			}
			f, _ := new(big.Float).Quo(new(big.Float).SetInt(tip), big.NewFloat(1e9)).Float64()
			tips = append(tips, f)
		}
	}
	fmt.Printf("khối %d..%d: %d giao dịch, trung bình %.1f mỗi khối\n", first, first+n-1, total, float64(total)/float64(n))
	for t, k := range count {
		avg := uint64(0)
		if k > 0 {
			avg = size[t] / uint64(k)
		}
		fmt.Printf("loại %d: %6d (%5.2f%%), trung bình %d byte\n", t, k, 100*float64(k)/float64(total), avg)
	}
	fmt.Printf("tạo hợp đồng %d, chuyển ETH không kèm dữ liệu %d (%.1f%%), loại 0 không có EIP-155 %d\n", create, plain, 100*float64(plain)/float64(total), unprotected)
	slices.Sort(tips)
	for _, q := range []int{10, 25, 50, 75, 90, 99} {
		fmt.Printf("phân vị %d%%: %.4f gwei\n", q, tips[len(tips)*q/100])
	}
	zero := 0
	for _, t := range tips {
		if t == 0 {
			zero++
		}
	}
	fmt.Printf("phí ưu tiên bằng 0: %d (%.1f%%)\n", zero, 100*float64(zero)/float64(total))
}
