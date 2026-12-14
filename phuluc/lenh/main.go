// Bảng lệnh EVM theo quy tắc Osaka, lấy từ bảng lệnh của Geth: mã, tên, giá cố định, phần giá động, ngăn xếp, bản nâng cấp đưa vào.
package main

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/core/vm"
)

func main() {
	forks := vm.GenForks()
	var osaka vm.GenFork
	for _, f := range forks {
		if f.Name == "Osaka" || f.Name == "osaka" {
			osaka = f
		}
	}
	if osaka.Name == "" {
		for _, f := range forks {
			fmt.Println(f.Name)
		}
		panic("không thấy Osaka")
	}
	n := 0
	for c := 0; c < 256; c++ {
		op := osaka.Ops[c]
		if !op.Defined {
			continue
		}
		first := ""
		for _, f := range forks {
			if f.Ops[c].Defined && f.Ops[c].Name == op.Name {
				first = f.Name
				break
			}
		}
		in := op.MinStack
		out := 1024 + in - op.MaxStack
		dyn := strings.TrimPrefix(op.DynamicGasFn, "github.com/ethereum/go-ethereum/core/vm.")
		fmt.Printf("%02x\t%s\t%d\t%s\t%d\t%d\t%s\n", c, op.Name, op.ConstantGas, dyn, in, out, first)
		n++
	}
	fmt.Println("# số lệnh:", n)
}
