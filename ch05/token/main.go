// Vết thực thi của lệnh chuyển 70 token: các vùng dữ liệu và gas theo nhóm lệnh.
package main

import (
	"fmt"
	"math/big"
	"sort"

	"ethbook/ch05/geth"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/crypto"
)

func group(o vm.OpCode) string {
	switch {
	case o == vm.SLOAD || o == vm.SSTORE:
		return o.String()
	case o == vm.KECCAK256:
		return "KECCAK256"
	case o >= vm.LOG0 && o <= vm.LOG4:
		return "LOG3"
	case o == vm.JUMP || o == vm.JUMPI || o == vm.JUMPDEST:
		return "nhảy"
	case o == vm.MLOAD || o == vm.MSTORE:
		return "bộ nhớ"
	case o >= vm.PUSH0 && o <= vm.SWAP16 || o == vm.POP:
		return "ngăn xếp"
	case o <= vm.SAR+1:
		return "tính toán, so sánh, bit"
	}
	return "ngữ cảnh, kết thúc"
}

func main() {
	st := func() *runtime.Config { return geth.Config(1_000_000, nil) }
	cfg := st()
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), hopdong.NewToken().PackConstructor(big.NewInt(1000))...)
	_, token, _, err := runtime.Create(creation, cfg)
	mang.Must(0, err)
	cfg.State.Finalise(cfg.ChainConfig.Rules(cfg.BlockNumber, true, cfg.Time))
	fmt.Println("token", token)
	slot := func(a common.Address) common.Hash {
		return crypto.Keccak256Hash(common.LeftPadBytes(a[:], 32), common.LeftPadBytes([]byte{1}, 32))
	}
	fmt.Println("slot Alice", slot(mang.Alice), "\nslot Bob  ", slot(mang.Bob))

	for _, v := range []int64{70, 5000} {
		cnt, gas := map[string]int{}, map[string]uint64{}
		n, maxStack, maxMem, distinct := 0, 0, 0, map[uint64]bool{}
		var total uint64
		cfg.EVMConfig.Tracer = &tracing.Hooks{
			OnOpcode: func(pc uint64, op byte, g, cost uint64, s tracing.OpContext, _ []byte, _ int, _ error) {
				n++
				distinct[pc] = true
				o := vm.OpCode(op)
				cnt[group(o)]++
				gas[group(o)] += cost
				maxStack = max(maxStack, len(s.StackData()))
				maxMem = max(maxMem, len(s.MemoryData()))
				sd := s.StackData()
				top := func(i int) string { return sd[len(sd)-1-i].Hex() }
				switch {
				case o == vm.SLOAD:
					fmt.Printf("bước %3d pc %03x SLOAD  %.12s...              giá %d\n", n, pc, top(0), cost)
				case o == vm.SSTORE:
					fmt.Printf("bước %3d pc %03x SSTORE %.12s... = %-6s     giá %d\n", n, pc, top(0), top(1), cost)
				case o == vm.KECCAK256, o >= vm.LOG0 && o <= vm.LOG4, o == vm.RETURN, o == vm.REVERT:
					fmt.Printf("bước %3d pc %03x %-9s offset %s size %s giá %d\n", n, pc, o, top(0), top(1), cost)
				}
			},
			OnExit: func(_ int, out []byte, g uint64, err error, _ bool) {
				total = g
				fmt.Printf("kết thúc: %d byte trả về %.8x..., gas khung %d, lỗi %v\n", len(out), out, g, err)
			},
		}
		snap := cfg.State.Snapshot()
		fmt.Printf("== chuyển %d token\n", v)
		_, _, err := runtime.Call(token, hopdong.NewToken().PackTransfer(mang.Bob, big.NewInt(v)), cfg)
		_ = err
		fmt.Printf("%d bước, %d vị trí mã khác nhau, ngăn xếp sâu nhất %d, bộ nhớ lớn nhất %d byte, mã %d byte\n", n, len(distinct), maxStack, maxMem, cfg.State.GetCodeSize(token))
		var ks []string
		for k := range cnt {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool { return gas[ks[i]] > gas[ks[j]] })
		for _, k := range ks {
			fmt.Printf("  %-26s %4d lệnh %6d gas %5.1f%%\n", k, cnt[k], gas[k], 100*float64(gas[k])/float64(total))
		}
		cfg.State.RevertToSnapshot(snap)
	}
}
