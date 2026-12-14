// Số liệu cho mục bài toán có lời giải của chương 6.
package main

import (
	"crypto/sha256"
	"fmt"

	"ethbook/ch05/geth"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
)

func main() {
	fmt.Println("== chuỗi ghi trên một slot đã được đọc, gốc v0")
	for _, c := range [][]byte{{1, 2, 1}, {1, 0, 1}, {1, 2, 0, 3, 1}, {0, 1, 2, 0}, {1, 2, 1, 2, 1}, {1, 2, 0}} {
		code := "60055450"
		for _, v := range c[1:] {
			code += fmt.Sprintf("60%02x600555", v)
		}
		M := common.HexToAddress("0xaaaa")
		var used uint64
		cfg := geth.Config(1e6, &tracing.Hooks{OnExit: func(_ int, _ []byte, g uint64, _ error, _ bool) { used = g }})
		cfg.State.SetCode(M, common.FromHex(code+"00"), tracing.CodeChangeUnspecified)
		cfg.State.SetState(M, common.BytesToHash([]byte{5}), common.BytesToHash([]byte{c[0]}))
		cfg.State.Finalise(cfg.ChainConfig.Rules(cfg.BlockNumber, true, cfg.Time))
		_, _, err := runtime.Call(M, nil, cfg)
		w := used - 2105 - uint64(6*(len(c)-1))
		fmt.Printf("%v: gas các lần ghi %5d, bộ đếm %5d, hiệu %5d %v\n", c, w, cfg.State.GetRefund(), int64(w)-int64(cfg.State.GetRefund()), err)
	}
	fmt.Println("== giới hạn gas: số khối để tăng từ 60 triệu")
	for _, t := range []uint64{61_000_000, 90_000_000, 120_000_000} {
		l, n := uint64(60_000_000), 0
		for l < t {
			l = core.CalcGasLimit(l, t)
			n++
		}
		fmt.Println(t, n, "khối,", float64(n)*12/3600, "giờ")
	}
	fmt.Println("== requests_hash")
	fmt.Println("rỗng  ", types.CalcRequestsHash([][]byte{}))
	fmt.Println("bỏ qua", types.CalcRequestsHash([][]byte{{0}, {1}, {2}}))
	r := append([]byte{1}, make([]byte, 76)...) // một yêu cầu rút: địa chỉ 20, khóa 48, lượng 8
	h := types.CalcRequestsHash([][]byte{r})
	in := sha256.Sum256(r)
	fmt.Println("một yêu cầu", h, h == common.Hash(sha256.Sum256(in[:])))
}
