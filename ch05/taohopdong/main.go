// Địa chỉ của CREATE và CREATE2, mã khởi tạo, và SELFDESTRUCT sau EIP-6780.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

func main() {
	fmt.Println("== CREATE2: ví dụ trong EIP-1014")
	for _, c := range []struct{ a, salt, code, want string }{
		{"0x0", "0x0", "00", "0x4D1A2e2bB4F88F0250f26Ffff098B0b30B26BF38"},
		{"0xdeadbeef00000000000000000000000000000000", "0x0", "00", "0xB928f69Bb1D91Cd65274e3c79d8986362984fDA3"},
		{"0x00000000000000000000000000000000deadbeef", "0xcafebabe", "deadbeef", "0x60f3f640a8508fC6a86d45DF051962668E1e8AC7"},
	} {
		h := crypto.Keccak256(common.FromHex(c.code))
		got := crypto.CreateAddress2(common.HexToAddress(c.a), common.HexToHash(c.salt), h)
		fmt.Println(got, got == common.HexToAddress(c.want))
	}

	fmt.Println("== triển khai ví dụ tính tổng")
	run := common.FromHex("5f5f355b801560145780910190600190036003565b505f5260205ff3")
	initc := append(common.FromHex("601c8060095f395ff3"), run...)
	var used uint64
	step := 0
	cfg := geth.Config(1_000_000, &tracing.Hooks{
		OnExit: func(_ int, _ []byte, g uint64, _ error, _ bool) { used = g },
		OnOpcode: func(pc uint64, op byte, gas, cost uint64, s tracing.OpContext, _ []byte, _ int, _ error) {
			step++
			fmt.Printf("%d pc %02x mã %02x giá %d ngăn xếp %v\n", step, pc, op, cost, s.StackData())
		}})
	code, addr, _, err := runtime.Create(initc, cfg)
	fmt.Printf("mã khởi tạo %x\nđịa chỉ %s = CREATE(Alice, 0) %v; mã %d byte; gas khung %d; lỗi %v\n", initc, addr, addr == crypto.CreateAddress(mang.Alice, 0), len(code), used, err)
	salt := common.BigToHash(big.NewInt(2026))
	fmt.Println("CREATE2 với salt 2026:", crypto.CreateAddress2(mang.Alice, salt, crypto.Keccak256(initc)))
	for i := uint64(0); i < 3; i++ {
		fmt.Println("CREATE nonce", i, crypto.CreateAddress(mang.Alice, i))
	}

	fmt.Println("== token: mã khởi tạo và mã chạy")
	n := mang.New()
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), hopdong.NewToken().PackConstructor(big.NewInt(1000))...)
	_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: big.NewInt(2e9), GasFeeCap: big.NewInt(10e9), Gas: 2e6, Data: creation})
	rt := mang.Must(n.CodeAt(context.Background(), r.ContractAddress, nil))
	fmt.Printf("mã khởi tạo %d byte (kể cả 32 byte tham số), mã chạy %d byte, phí lưu mã %d, tổng gas %d\n", len(creation), len(rt), 200*len(rt), r.GasUsed)

	fmt.Println("== SELFDESTRUCT")
	// Hợp đồng D có sẵn: SELFDESTRUCT tới Carol.
	d := common.HexToAddress("0xdddd")
	boom := append(append([]byte{0x73}, mang.Carol[:]...), 0xff)
	cfg = geth.Config(1_000_000, nil)
	cfg.State.SetCode(d, boom, tracing.CodeChangeUnspecified)
	cfg.State.AddBalance(d, uint256.NewInt(7), tracing.BalanceChangeUnspecified)
	rules := cfg.ChainConfig.Rules(cfg.BlockNumber, true, cfg.Time)
	cfg.State.Finalise(rules)
	_, _, err = runtime.Call(d, nil, cfg)
	cfg.State.Finalise(rules)
	fmt.Printf("hợp đồng có từ trước: lỗi %v, mã còn %d byte, số dư D %d, Carol %d\n", err, cfg.State.GetCodeSize(d), cfg.State.GetBalance(d), cfg.State.GetBalance(mang.Carol))
	// Nhà máy F tạo hợp đồng có mã boom, gọi ngay trong cùng giao dịch.
	// Mã khởi tạo: PUSH22 boom PUSH0 MSTORE PUSH1 22 PUSH1 10 RETURN (31 byte).
	initb := append(append([]byte{0x75}, boom...), common.FromHex("5f526016600af3")...)
	f := common.HexToAddress("0xffff")
	fc := append([]byte{byte(0x5f + len(initb))}, initb...)
	fc = append(fc, common.FromHex("5f52"+"60"+fmt.Sprintf("%02x", len(initb))+"60"+fmt.Sprintf("%02x", 32-len(initb))+"6007f0"+"805f55"+"5f5f5f5f5f"+"855af1"+"60015500")...)
	cfg = geth.Config(1_000_000, nil)
	cfg.State.SetCode(f, fc, tracing.CodeChangeUnspecified)
	cfg.State.AddBalance(f, uint256.NewInt(7), tracing.BalanceChangeUnspecified)
	cfg.State.Finalise(rules)
	_, _, err = runtime.Call(f, nil, cfg)
	child := common.BytesToAddress(cfg.State.GetState(f, common.Hash{}).Bytes())
	fmt.Printf("trước khi kết thúc giao dịch: con %s, mã %d byte, kết quả gọi %d, lỗi %v\n", child, cfg.State.GetCodeSize(child), cfg.State.GetState(f, common.BytesToHash([]byte{1})).Big(), err)
	cfg.State.Finalise(rules)
	fmt.Printf("sau khi kết thúc giao dịch: mã %d byte, tồn tại %v, Carol %d\n", cfg.State.GetCodeSize(child), cfg.State.Exist(child), cfg.State.GetBalance(mang.Carol))
}
