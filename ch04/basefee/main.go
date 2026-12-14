// Kiểm tra công thức base fee trên khối thật và mô phỏng.
// basefee <URL> <khối đầu> <số khối> <file csv>
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strconv"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/consensus/misc/eip1559"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rpc"
)

// next tính base fee của khối kế tiếp theo EIP-1559.
func next(base, used, limit uint64) uint64 {
	target := limit / 2
	switch {
	case used > target:
		return base + max(base*(used-target)/target/8, 1)
	case used < target:
		return base - base*(target-used)/target/8
	}
	return base
}

func run(name string, base uint64, used func(i int) uint64, n int) {
	const limit = 60_000_000
	fmt.Printf("%s:", name)
	for i := 0; i < n; i++ {
		base = next(base, used(i), limit)
		fmt.Printf(" %.3f", float64(base)/1e9)
	}
	fmt.Println(" gwei")
}

func main() {
	run("đầy liên tục  ", 1e9, func(int) uint64 { return 60_000_000 }, 12)
	run("rỗng liên tục ", 1e9, func(int) uint64 { return 0 }, 12)
	run("đầy, rỗng xen kẽ", 1e9, func(i int) uint64 { return 60_000_000 * uint64(1-i%2) }, 12)
	if len(os.Args) < 5 {
		return
	}
	c := mang.Must(rpc.Dial(os.Args[1]))
	first, _ := strconv.Atoi(os.Args[2])
	count, _ := strconv.Atoi(os.Args[3])
	var hs []*types.Header
	for len(hs) < count {
		k := min(50, count-len(hs))
		part := make([]*types.Header, k)
		batch := make([]rpc.BatchElem, k)
		for i := range batch {
			batch[i] = rpc.BatchElem{Method: "eth_getBlockByNumber", Args: []any{hexutil.EncodeUint64(uint64(first + len(hs) + i)), false}, Result: &part[i]}
		}
		if err := c.BatchCallContext(context.Background(), batch); err != nil {
			panic(err)
		}
		for _, e := range batch {
			if e.Error != nil {
				panic(e.Error)
			}
		}
		hs = append(hs, part...)
	}
	f := mang.Must(os.Create(os.Args[4]))
	defer f.Close()
	fmt.Fprintln(f, "block,timestamp,gas_used,gas_limit,base_fee")
	okSelf, okGeth, full, sum := 0, 0, 0, 0.0
	lo, hi := hs[0].BaseFee, hs[0].BaseFee
	for i, h := range hs {
		fmt.Fprintf(f, "%d,%d,%d,%d,%d\n", h.Number, h.Time, h.GasUsed, h.GasLimit, h.BaseFee)
		sum += float64(h.GasUsed) / float64(h.GasLimit)
		if h.GasUsed*10 > h.GasLimit*9 {
			full++
		}
		if h.BaseFee.Cmp(lo) < 0 {
			lo = h.BaseFee
		}
		if h.BaseFee.Cmp(hi) > 0 {
			hi = h.BaseFee
		}
		if i == 0 {
			continue
		}
		p := hs[i-1]
		if next(p.BaseFee.Uint64(), p.GasUsed, p.GasLimit) == h.BaseFee.Uint64() {
			okSelf++
		}
		if eip1559.CalcBaseFee(params.MainnetChainConfig, p).Cmp(h.BaseFee) == 0 {
			okGeth++
		}
	}
	fmt.Printf("khối %d..%d: khớp công thức %d/%d, khớp Geth %d/%d\n", first, first+count-1, okSelf, count-1, okGeth, count-1)
	fmt.Printf("gas dùng trung bình %.1f%% giới hạn, %d khối trên 90%%, base fee từ %v tới %v wei\n", 100*sum/float64(count), full, lo, hi)
	_ = big.NewInt
}
