// Gas của đoạn mã ví dụ trong phụ lục về lệnh EVM, theo quy tắc Osaka.
package main

import (
	"fmt"

	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/params"
)

func main() {
	conf := *params.MergedTestChainConfig
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	// PUSH1 0x2a, PUSH0, SSTORE, PUSH1 0x20, PUSH0, RETURN
	code := []byte{0x60, 0x2a, 0x5f, 0x55, 0x60, 0x20, 0x5f, 0xf3}
	var total uint64
	hooks := &tracing.Hooks{
		OnOpcode: func(pc uint64, op byte, gas, cost uint64, _ tracing.OpContext, _ []byte, _ int, _ error) {
			fmt.Printf("  %-7s %6d\n", vm.OpCode(op), cost)
			total += cost
		},
		OnTxEnd: func(r *types.Receipt, err error) {
			fmt.Println("gas đã dùng theo biên nhận:", r.GasUsed, "lỗi:", err)
		},
	}
	_, _, err := runtime.Execute(code, nil, &runtime.Config{ChainConfig: &conf, GasLimit: 100000, EVMConfig: vm.Config{Tracer: hooks}})
	fmt.Println("tổng giá các lệnh:", total, err)
}
