// Hạch toán một lời gọi có gửi ETH, đọc số dư token bằng bytecode tự viết, và lời gọi thiếu gas.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/holiman/uint256"
)

var M, L = common.HexToAddress("0xaaaa"), common.HexToAddress("0xbbbb")

func trace(code map[common.Address][]byte, show bool) *tracing.Hooks {
	return &tracing.Hooks{
		OnEnter: func(d int, t byte, _, to common.Address, in []byte, g uint64, v *big.Int) {
			if show {
				fmt.Printf("  vào khung %d %s %x gas %d dữ liệu %d byte\n", d, vm.OpCode(t), to[18:], g, len(in))
			}
		},
		OnExit: func(d int, out []byte, used uint64, err error, _ bool) {
			if show {
				fmt.Printf("  ra khung %d dùng %d, %d byte, lỗi %v\n", d, used, len(out), err)
			}
		},
		OnOpcode: func(pc uint64, op byte, g, cost uint64, s tracing.OpContext, _ []byte, d int, _ error) {
			if show && (op >= 0xf0 || op == 0x5a || op == 0x20 || op == 0x54 || op == 0x51) {
				fmt.Printf("  khung %d pc %02x %-10s gas %d giá %d\n", d-1, pc, vm.OpCode(op), g, cost)
			}
		}}
}

func main() {
	fmt.Println("== lời gọi có gửi 1 wei tới L (đã tồn tại, chưa truy cập), yêu cầu toàn bộ gas")
	cfg := geth.Config(100000, trace(nil, true))
	cfg.State.AddBalance(M, uint256.NewInt(10), tracing.BalanceChangeUnspecified)
	cfg.State.SetCode(M, common.FromHex("5f5f5f5f600161bbbb5af15000"), tracing.CodeChangeUnspecified)
	cfg.State.SetCode(L, common.FromHex("00"), tracing.CodeChangeUnspecified)
	_, left, err := runtime.Call(M, nil, cfg)
	fmt.Println("gas còn", left, err)

	fmt.Println("== đọc balanceOf của token từ hợp đồng khác")
	cfg = geth.Config(10_000_000, nil)
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), hopdong.NewToken().PackConstructor(big.NewInt(1000))...)
	_, token, _, err := runtime.Create(creation, cfg)
	mang.Must(0, err)
	// PUSH4 sel, PUSH0, MSTORE (4 byte ở 28..31); CALLER, PUSH1 20, MSTORE;
	// STATICCALL(gas, token, 0x1c, 0x24, 0, 0x20); POP; RETURN(0, 0x20)
	code := common.FromHex("6370a082315f52" + "33602052" + "60205f6024601c" + "73" + common.Bytes2Hex(token[:]) + "5afa50" + "60205ff3")
	fmt.Printf("%d byte: %x\n", len(code), code)
	cfg.State.SetCode(M, code, tracing.CodeChangeUnspecified)
	cfg.EVMConfig.Tracer = trace(nil, true)
	cfg.GasLimit = 100000
	ret, left, err := runtime.Call(M, nil, cfg)
	fmt.Println("kết quả", new(big.Int).SetBytes(ret), "gas còn", left, err)

	fmt.Println("== đọc balanceOf[CALLER] trong chính hợp đồng (ánh xạ ở slot 1)")
	rd := common.FromHex("335f52" + "6001602052" + "60405f20" + "54" + "5f52" + "60205ff3")
	cfg = geth.Config(100000, trace(nil, false))
	var used uint64
	cfg.EVMConfig.Tracer.OnExit = func(_ int, _ []byte, g uint64, _ error, _ bool) { used = g }
	cfg.State.SetCode(M, rd, tracing.CodeChangeUnspecified)
	cfg.State.SetState(M, common.HexToHash("0xdd42ad567ebd30f9b2eaaa5d9df2dc649f17f441bc22ce46b54e48c41bf13cc6"), common.BigToHash(big.NewInt(930)))
	ret, _, err = runtime.Call(M, nil, cfg)
	fmt.Println(len(rd), "byte, kết quả", new(big.Int).SetBytes(ret), "gas", used, err)

	fmt.Println("== lời gọi con thiếu gas nhưng khung ngoài thành công")
	// M: SSTORE(0,1); CALL(L, dữ liệu 32 byte n=961); POP; STOP. L: tính tổng, cần 43+52*961 = 50015 gas.
	sum := common.FromHex("5f5f355b801560145780910190600190036003565b505f5260205ff3")
	mc := common.FromHex("60015f55" + "6103c15f52" + "5f5f60205f5f61bbbb5af1" + "5000")
	try := func(g uint64) (outer bool, inner bool, usedOuter uint64) {
		c := geth.Config(g, &tracing.Hooks{OnExit: func(d int, _ []byte, u uint64, e error, _ bool) {
			if d == 1 {
				inner = e == nil
			} else {
				outer, usedOuter = e == nil, u
			}
		}})
		c.State.SetCode(M, mc, tracing.CodeChangeUnspecified)
		c.State.SetCode(L, sum, tracing.CodeChangeUnspecified)
		runtime.Call(M, nil, c)
		return
	}
	prev := ""
	for g := uint64(20000); g < 90000; g++ {
		o, i, u := try(g)
		s := fmt.Sprintf("khung ngoài %v, khung con %v", o, i)
		if s != prev {
			fmt.Printf("từ %d gas: %s (khung ngoài dùng %d)\n", g, s, u)
			prev = s
		}
	}
}
