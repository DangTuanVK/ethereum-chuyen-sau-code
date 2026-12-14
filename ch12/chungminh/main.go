// Gas xác minh một bằng chứng kiểu Groth16 trên lớp 1, tính từ giá hợp đồng tiền biên dịch của Geth.
package main

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/vm"
)

func main() {
	p := vm.PrecompiledContractsOsaka
	gas := func(a byte, n int) uint64 { return p[common.BytesToAddress([]byte{a})].RequiredGas(make([]byte, n)) }
	fmt.Println("ECADD:", gas(6, 128), " ECMUL:", gas(7, 96))
	for k := 1; k <= 5; k++ {
		fmt.Printf("ghép cặp %d cặp: %d\n", k, gas(8, 192*k))
	}
	for _, l := range []int{1, 2, 5, 20} {
		pre := uint64(l)*(gas(7, 96)+gas(6, 128)) + gas(8, 192*4)
		calls := uint64(2*l+1) * 100
		data := 256 + 32*l
		cd := uint64(data) * 16
		fmt.Printf("%2d đầu vào công khai: hợp đồng tiền biên dịch %d, gọi %d, calldata %d byte = %d gas, cộng 21000: %d\n", l, pre, calls, data, cd, pre+calls+cd+21000)
	}
	fmt.Println("KZG point evaluation:", gas(0x0a, 192))
	fmt.Println("ghép cặp BLS12-381, 4 cặp:", gas(0x0f, 384*4))
}
