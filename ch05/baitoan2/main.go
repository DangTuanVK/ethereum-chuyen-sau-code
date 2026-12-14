// Số liệu bổ sung: phân phối hàm, ghi đè slot qua DELEGATECALL, ECRECOVER, chuỗi lời gọi.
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
	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	fmt.Println("== gas tới khi vào hàm của token")
	cfg := geth.Config(1_000_000, nil)
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), hopdong.NewToken().PackConstructor(big.NewInt(1000))...)
	_, token, _, err := runtime.Create(creation, cfg)
	mang.Must(0, err)
	for _, sig := range []string{"name()", "approve(address,uint256)", "totalSupply()", "transferFrom(address,address,uint256)", "decimals()", "balanceOf(address)", "symbol()", "transfer(address,uint256)", "allowance(address,address)", "khongCo()"} {
		sel := crypto.Keccak256([]byte(sig))[:4]
		steps, done, cmp := 0, false, 0
		cfg.EVMConfig.Tracer = &tracing.Hooks{OnOpcode: func(pc uint64, op byte, g, cost uint64, s tracing.OpContext, _ []byte, _ int, _ error) {
			if done {
				return
			}
			o := vm.OpCode(op)
			// Thân hàm bắt đầu ở JUMPDEST đầu tiên sau phép so sánh EQ đúng; REVERT nếu không có hàm.
			if (o == vm.JUMPDEST && pc > 0x63 && steps > 20) || o == vm.REVERT {
				fmt.Printf("%-40s %x: %2d lệnh, %3d gas, %d phép EQ, kết thúc ở %03x %s\n", sig, sel, steps, 1_000_000-g, cmp, pc, o)
				done = true
				return
			}
			if o == vm.EQ {
				cmp++
			}
			steps++
		}}
		in := append(append([]byte{}, sel...), make([]byte, 96)...)
		runtime.Call(token, in, cfg)
	}

	fmt.Println("== DELEGATECALL ghi đè slot 0")
	M, L, K := common.HexToAddress("0xaaaa"), common.HexToAddress("0xbbbb"), common.HexToAddress("0xcccc")
	cfg = geth.Config(1_000_000, nil)
	cfg.State.SetState(M, common.Hash{}, common.BytesToHash(mang.Alice[:]))
	// M chuyển nguyên dữ liệu gọi sang L bằng DELEGATECALL.
	cfg.State.SetCode(M, common.FromHex("365f5f37"+"5f5f365f61bbbb5af4"+"00"), tracing.CodeChangeUnspecified)
	cfg.State.SetCode(L, common.FromHex("5f355f5500"), tracing.CodeChangeUnspecified) // slot0 = tham số
	_, _, err = runtime.Call(M, common.LeftPadBytes([]byte{7}, 32), cfg)
	fmt.Println("slot 0 của M trước: Alice; sau:", cfg.State.GetState(M, common.Hash{}).Big(), "| slot 0 của L:", cfg.State.GetState(L, common.Hash{}).Big(), err)

	fmt.Println("== Alice -> M =DELEGATECALL=> L -> K")
	cfg = geth.Config(1_000_000, nil)
	cfg.State.SetCode(M, common.FromHex("5f5f5f5f61bbbb5af400"), tracing.CodeChangeUnspecified)
	cfg.State.SetCode(L, common.FromHex("5f5f5f5f5f61cccc5af100"), tracing.CodeChangeUnspecified)
	cfg.State.SetCode(K, common.FromHex("335f55"+"3260015500"), tracing.CodeChangeUnspecified)
	_, _, err = runtime.Call(M, nil, cfg)
	fmt.Println("K ghi nhận CALLER", common.BytesToAddress(cfg.State.GetState(K, common.Hash{}).Bytes()), "ORIGIN", common.BytesToAddress(cfg.State.GetState(K, common.BytesToHash([]byte{1})).Bytes()), err)

	fmt.Println("== ECRECOVER với chữ ký sai định dạng")
	h := common.FromHex("daf5a779ae972f972197303d7b574746c7ef83eadac0f2791ad23db92e4c8e53")
	sig := mang.Must(crypto.Sign(h, mang.AliceKey))
	p := vm.PrecompiledContractsOsaka[common.BytesToAddress([]byte{1})]
	for _, v := range []byte{sig[64] + 27, 29} {
		in := append(append([]byte{}, h...), common.LeftPadBytes([]byte{v}, 32)...)
		out, err := p.Run(append(in, sig[:64]...))
		fmt.Printf("v=%d: %d byte %x %v\n", v, len(out), out, err)
	}
	// Hợp đồng gọi ECRECOVER với v = 29, không kiểm tra độ dài, đọc kết quả từ bộ nhớ.
	in := append(append([]byte{}, h...), common.LeftPadBytes([]byte{29}, 32)...)
	in = append(in, sig[:64]...)
	// CALLDATACOPY(0,0,128); STATICCALL(gas,1,0,128,0x80,32); RETURN(0x80,32)
	ret, _, err := runtime.Execute(common.FromHex("60805f5f37"+"602060806080"+"5f60015afa"+"50"+"60206080f3"), in, geth.Config(100000, nil))
	fmt.Printf("hợp đồng đọc được %x %v\n", ret, err)
}
