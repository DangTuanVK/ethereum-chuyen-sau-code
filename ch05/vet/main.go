// Vết thực thi của bytecode tính tổng 1 + 2 + ... + n.
package main

import (
	"fmt"
	"strings"

	"ethbook/ch05/geth"
	"ethbook/ch05/mayao"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
)

// Tong là bytecode của ví dụ xuyên suốt chương 5.
const Tong = "5f5f355b801560145780910190600190036003565b505f5260205ff3"

func main() {
	code := common.FromHex(Tong)
	fmt.Printf("%d byte: %x\n", len(code), code)
	for pc := 0; pc < len(code); pc++ {
		o := vm.OpCode(code[pc])
		if n := int(o) - int(vm.PUSH1) + 1; n >= 1 && n <= 32 {
			fmt.Printf("%02x  %-14s %x\n", pc, o, code[pc+1:pc+1+n])
			pc += n
			continue
		}
		fmt.Printf("%02x  %s\n", pc, o)
	}
	step := 0
	hooks := &tracing.Hooks{OnOpcode: func(pc uint64, op byte, gas, cost uint64, s tracing.OpContext, _ []byte, _ int, err error) {
		step++
		var st []string
		for _, w := range s.StackData() {
			st = append([]string{w.Hex()}, st...)
		}
		fmt.Printf("%2d  %02x  %-13s gas %6d  giá %3d  bộ nhớ %2d  [%s]\n", step, pc, vm.OpCode(op), gas, cost, len(s.MemoryData()), strings.Join(st, " "))
	}}
	in := common.LeftPadBytes([]byte{2}, 32)
	cfg := geth.Config(100000, hooks)
	ret, _, err := runtime.Execute(code, in, cfg)
	fmt.Printf("n=2: trả về %x, lỗi %v\n", ret, err)
	for _, n := range []byte{0, 1, 2, 3, 10, 100} {
		var used uint64
		h := &tracing.Hooks{OnExit: func(_ int, _ []byte, g uint64, _ error, _ bool) { used = g }}
		in := common.LeftPadBytes([]byte{n}, 32)
		ret := func() []byte { r, _, e := runtime.Execute(code, in, geth.Config(100000, h)); mang.Must(0, e); return r }()
		f := &mayao.Frame{Code: code, Input: in, Gas: 100000}
		r2, e := mayao.Run(f)
		mang.Must(0, e)
		fmt.Printf("n=%3d: tổng 0x%s  gas Geth %5d  gas máy ảo nhỏ %5d  cùng kết quả %v\n", n, common.Bytes2Hex(ret[30:]), used, 100000-f.Gas, string(ret) == string(r2))
	}
}
