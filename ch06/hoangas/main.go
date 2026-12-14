// Đo truy cập lạnh và nóng, hoàn gas và trần một phần năm.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
)

func main() {
	fmt.Println("== lần đầu và lần sau")
	// Mỗi lệnh chạy hai lần trên cùng một đối tượng.
	a := "61cccc"
	for _, c := range []struct{ name, code string }{
		{"SLOAD", "60055450" + "60055450"},
		{"BALANCE", a + "3150" + a + "3150"},
		{"EXTCODESIZE", a + "3b50" + a + "3b50"},
		{"EXTCODEHASH", a + "3f50" + a + "3f50"},
		{"CALL", "5f5f5f5f5f" + a + "5ff150" + "5f5f5f5f5f" + a + "5ff150"},
		{"SSTORE 0->1->2", "6001600555" + "6002600555"},
		{"TLOAD", "60055c50" + "60055c50"},
	} {
		fmt.Printf("%-15s", c.name)
		h := &tracing.Hooks{OnOpcode: func(_ uint64, op byte, _, cost uint64, _ tracing.OpContext, _ []byte, _ int, _ error) {
			if o := vm.OpCode(op); cost >= 100 {
				fmt.Printf(" %s %d", o, cost)
			}
		}}
		cfg := geth.Config(1e6, h)
		_, _, err := runtime.Execute(common.FromHex(c.code+"00"), nil, cfg)
		fmt.Println("", err)
	}

	fmt.Println("== SSTORE: mọi trường hợp gốc v0, hiện tại v, mới v'")
	// Trạng thái gốc v0 nằm ở slot 5. Đọc slot trước (làm nóng), ghi v nếu khác v0, sau đó ghi v'.
	for _, c := range [][3]byte{{0, 0, 0}, {0, 0, 1}, {1, 1, 0}, {1, 1, 2}, {0, 1, 0}, {0, 1, 2}, {1, 2, 1}, {1, 2, 0}, {1, 2, 3}, {1, 0, 1}, {1, 0, 2}} {
		code := "60055450"
		if c[1] != c[0] {
			code += fmt.Sprintf("60%02x600555", c[1])
		}
		code += fmt.Sprintf("60%02x60055500", c[2])
		var last uint64
		var before uint64
		cfg := geth.Config(1e6, nil)
		M := common.HexToAddress("0xaaaa")
		cfg.State.SetCode(M, common.FromHex(code), tracing.CodeChangeUnspecified)
		cfg.State.SetState(M, common.BytesToHash([]byte{5}), common.BytesToHash([]byte{c[0]}))
		cfg.State.Finalise(cfg.ChainConfig.Rules(cfg.BlockNumber, true, cfg.Time))
		n, total := 0, 1
		if c[1] != c[0] {
			total = 2
		}
		cfg.EVMConfig.Tracer = &tracing.Hooks{OnOpcode: func(_ uint64, op byte, _, cost uint64, _ tracing.OpContext, _ []byte, _ int, _ error) {
			if vm.OpCode(op) == vm.SSTORE {
				n++
				last = cost
			}
			// Bộ đếm được cập nhật khi tính giá; ghi lại giá trị ngay trước lệnh cuối.
			if n < total {
				before = cfg.State.GetRefund()
			}
		}}
		_, _, err := runtime.Call(M, nil, cfg)
		fmt.Printf("v0=%d v=%d v'=%d: giá %5d, bộ đếm hoàn %+6d, tổng bộ đếm %d %v\n", c[0], c[1], c[2], last, int64(cfg.State.GetRefund())-int64(before), cfg.State.GetRefund(), err)
	}

	fmt.Println("== xóa k slot trong một giao dịch thật")
	n := mang.New()
	nonce := uint64(0)
	send := func(to *common.Address, data []byte) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: 10_000_000, To: to, Data: data})
		nonce++
		return r
	}
	// Mã: n = byte đầu dữ liệu là giá trị, byte kế là số slot; ghi giá trị vào slot 1..k.
	// 5f35 (d) ; v = d>>248 ; k = (d>>240)&0xff ; lặp k: sstore(k, v); k--
	rt := common.FromHex("5f358060f81c9060f01c60ff16" + "5b" + "8015601d57" + "81815560019003600d56" + "5b00")
	initc := append(common.FromHex(fmt.Sprintf("60%02x8060095f395ff3", len(rt))), rt...)
	c := send(nil, initc).ContractAddress
	for _, k := range []byte{1, 2, 5, 10, 20, 50, 100} {
		r1 := send(&c, []byte{1, k})
		r0 := send(&c, []byte{0, k})
		fmt.Printf("k=%3d: ghi 0->1 dùng %7d; xóa 1->0 dùng %6d (trạng thái %d %d)\n", k, r1.GasUsed, r0.GasUsed, r1.Status, r0.Status)
	}
}
