// So sánh bốn lệnh gọi, các cách kết thúc của khung con và quy tắc 63/64.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/holiman/uint256"
)

var M, L = common.HexToAddress("0xaaaa"), common.HexToAddress("0xbbbb")

func main() {
	// L ghi CALLER, CALLVALUE, ADDRESS vào slot 0, 1, 2.
	lib := common.FromHex("335f55" + "34600155" + "30600255" + "00")
	// M gọi L: đẩy retSize, retOff, inSize, inOff, (value), địa chỉ, gas; ghi kết quả vào slot 9.
	tail := "61bbbb" + "62030d40" // địa chỉ L, 200000 gas
	for _, c := range []struct{ name, code string }{
		{"CALL", "5f5f5f5f6003" + tail + "f1600955" + "00"},
		{"CALLCODE", "5f5f5f5f6003" + tail + "f2600955" + "00"},
		{"DELEGATECALL", "5f5f5f5f" + tail + "f4600955" + "00"},
		{"STATICCALL", "5f5f5f5f" + tail + "fa600955" + "00"},
	} {
		cfg := geth.Config(1_000_000, nil)
		cfg.Value = big.NewInt(5)
		cfg.State.AddBalance(mang.Alice, uint256.NewInt(1e18), tracing.BalanceChangeUnspecified)
		cfg.State.SetCode(M, common.FromHex(c.code), tracing.CodeChangeUnspecified)
		cfg.State.SetCode(L, lib, tracing.CodeChangeUnspecified)
		_, _, err := runtime.Call(M, nil, cfg)
		fmt.Printf("%-13s lỗi %v, kết quả ở M %d, số dư M %d, L %d\n", c.name, err, get(cfg, M, 9), cfg.State.GetBalance(M), cfg.State.GetBalance(L))
		for _, a := range []common.Address{M, L} {
			fmt.Printf("   bộ nhớ của %x: slot0 %s, slot1 %d, slot2 %s\n", a[18:], short(get(cfg, a, 0)), get(cfg, a, 1), short(get(cfg, a, 2)))
		}
	}

	fmt.Println("== khung con kết thúc theo các cách khác nhau, cấp 50000 gas")
	for _, c := range []struct{ name, code string }{
		{"STOP", "00"},
		{"REVERT", "5f5ffd"},
		{"INVALID", "fe"},
		{"mã không tồn tại", "0c"},
		{"ghi slot rồi REVERT", "600160005560015f5260205ffd"},
		{"ghi slot rồi INVALID", "6001600055fe"},
	} {
		cfg := geth.Config(1_000_000, nil)
		var used uint64
		cfg.EVMConfig.Tracer = &tracing.Hooks{OnExit: func(d int, _ []byte, g uint64, _ error, _ bool) {
			if d == 1 {
				used = g
			}
		}}
		// Ghi kết quả vào slot 0, RETURNDATASIZE vào slot 1.
		cfg.State.SetCode(M, common.FromHex("5f5f5f5f5f61bbbb61c350f15f553d60015500"), tracing.CodeChangeUnspecified)
		cfg.State.SetCode(L, common.FromHex(c.code), tracing.CodeChangeUnspecified)
		_, _, err := runtime.Call(M, nil, cfg)
		fmt.Printf("%-22s kết quả %d, gas khung con %5d, returndata %d byte, slot0 của L %d, lỗi %v\n", c.name, get(cfg, M, 0), used, get(cfg, M, 1), get(cfg, L, 0), err)
	}

	fmt.Println("== độ sâu tối đa khi một hợp đồng tự gọi với toàn bộ gas")
	for _, g := range []uint64{100_000, 1_000_000, 10_000_000, 16_777_216 - 21000, 60_000_000, 1e12, 1e15} {
		max := 0
		cfg := geth.Config(g, &tracing.Hooks{OnEnter: func(d int, _ byte, _, _ common.Address, _ []byte, _ uint64, _ *big.Int) {
			if d > max {
				max = d
			}
		}})
		cfg.State.SetCode(M, common.FromHex("5f5f5f5f5f305af100"), tracing.CodeChangeUnspecified)
		_, _, err := runtime.Call(M, nil, cfg)
		fmt.Printf("gas %16d: khung sâu nhất %4d (khung ngoài cùng là 0), lỗi %v\n", g, max, err)
	}
}

func get(c *runtime.Config, a common.Address, k byte) *big.Int {
	return c.State.GetState(a, common.BytesToHash([]byte{k})).Big()
}

func short(b *big.Int) string {
	switch a := common.BigToAddress(b); a {
	case common.Address{}:
		return "0"
	case mang.Alice:
		return "Alice"
	case M:
		return "M"
	case L:
		return "L"
	default:
		return a.Hex()
	}
}
