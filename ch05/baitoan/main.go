// Số liệu cho mục bài toán có lời giải của chương 5.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/ch05/mayao"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

// exec chạy bytecode trên Geth, trả về dữ liệu, gas khung, phần hoàn và lỗi.
func exec(hex string, in []byte, gas uint64) ([]byte, uint64, uint64, error) {
	var used uint64
	cfg := geth.Config(gas, &tracing.Hooks{OnExit: func(d int, _ []byte, g uint64, _ error, _ bool) {
		if d == 0 {
			used = g
		}
	}})
	ret, st, err := runtime.Execute(common.FromHex(hex), in, cfg)
	return ret, used, st.GetRefund(), err
}

func main() {
	fmt.Println("== 1. số có dấu: kết quả của từng lệnh")
	m1 := "5f19"          // NOT 0 = -1
	neg := "600160070319" // NOT(7-1) = -7
	for _, c := range [][2]string{
		{"DIV(-7, 2)", "6002" + neg + "04"}, {"SDIV(-7, 2)", "6002" + neg + "05"},
		{"MOD(-7, 4)", "6004" + neg + "06"}, {"SMOD(-7, 4)", "6004" + neg + "07"},
		{"SHR(1, -7)", neg + "60011c"}, {"SAR(1, -7)", neg + "60011d"},
		{"LT(-1, 1)", "6001" + m1 + "10"}, {"SLT(-1, 1)", "6001" + m1 + "12"},
		{"ADD(-1, 1)", "6001" + m1 + "01"}, {"DIV(5, 0)", "5f600504"},
		{"ADDMOD(-1, 2, 3)", "60036002" + m1 + "08"}, {"CLZ(0)", "5f1e"}, {"CLZ(1)", "60011e"}, {"CLZ(1000)", "6103e81e"},
		{"SIGNEXTEND(0, 0xf9)", "60f95f0b"}, {"BYTE(31, 0x1234)", "611234601f1a"},
	} {
		ret, _, _, err := exec(c[1]+"5f5260205ff3", nil, 1e6)
		v := new(uint256.Int).SetBytes(ret)
		s := v.Dec()
		if v.Sign() < 0 {
			s = "-" + new(uint256.Int).Neg(v).Dec() + " (có dấu)"
		}
		fmt.Printf("%-20s %x = %s %v\n", c[0], ret, s, err)
	}

	fmt.Println("== 2. phí bộ nhớ: MSTORE8 ở byte cuối của đoạn dài S")
	for _, s := range []uint64{32, 1024, 10 << 10, 22 << 10, 100 << 10, 1 << 20, 4 << 20} {
		hex := fmt.Sprintf("600163%08x5300", s-1)
		_, g, _, err := exec(hex, nil, 1e12)
		w := s / 32
		fmt.Printf("%8d byte, %6d từ: tuyến tính %7d, bậc hai %9d, tổng %9d, đo được %9d %v\n", s, w, 3*w, w*w/512, 3*w+w*w/512, g-9, err)
	}
	w := uint64(0)
	for 3*(w+1)+(w+1)*(w+1)/512 <= 16777216-21000 {
		w++
	}
	fmt.Println("bộ nhớ lớn nhất trong một giao dịch", w, "từ =", w*32, "byte")

	fmt.Println("== 3. khóa chống gọi lại")
	_, g, rf, err := exec("60015f55"+"5f5f55"+"00", nil, 1e6)
	fmt.Println("SSTORE 0->1->0: gas khung", g, "hoàn", rf, err)
	_, g, rf, err = exec("60015f5d"+"5f5f5d"+"00", nil, 1e6)
	fmt.Println("TSTORE 0->1->0: gas khung", g, "hoàn", rf, err)

	fmt.Println("== 4. đích nhảy nằm trong dữ liệu")
	for _, h := range []string{"600456605b00", "6004565b5b00", "600456615b5b5b00", "600656615b5b5b00"} {
		_, g, _, err := exec(h, nil, 1000)
		f := &mayao.Frame{Code: common.FromHex(h), Gas: 1000}
		_, e2 := mayao.Run(f)
		fmt.Printf("%-18s gas %4d lỗi %v | máy ảo nhỏ: %v\n", h, g, err, e2)
	}

	fmt.Println("== 5. đoạn phân phối của token")
	cfg := geth.Config(1_000_000, nil)
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), hopdong.NewToken().PackConstructor(big.NewInt(1000))...)
	_, token, _, err := runtime.Create(creation, cfg)
	mang.Must(0, err)
	i := 0
	code := cfg.State.GetCode(token)
	cfg.EVMConfig.Tracer = &tracing.Hooks{OnOpcode: func(pc uint64, op byte, g, cost uint64, s tracing.OpContext, _ []byte, _ int, _ error) {
		i++
		if i > 62 {
			return
		}
		o, arg := vm.OpCode(op), ""
		if o > vm.PUSH0 && o <= vm.PUSH32 {
			arg = common.Bytes2Hex(code[pc+1 : pc+2+uint64(o-vm.PUSH1)])
		}
		fmt.Printf("%3d %03x %-12s %-10s cao %d\n", i, pc, o, arg, len(s.StackData()))
	}}
	_, _, err = runtime.Call(token, hopdong.NewToken().PackTransfer(mang.Bob, big.NewInt(70)), cfg)
	mang.Must(0, err)

	fmt.Println("== 6. hợp đồng tiền biên dịch")
	pre := func(name string, a byte, hi byte, in []byte) {
		p := vm.PrecompiledContractsOsaka[common.BytesToAddress([]byte{hi, a})]
		out, err := p.Run(in)
		fmt.Printf("%-12s vào %4d byte, gas %6d, ra %x %v\n", name, len(in), p.RequiredGas(in), out, err)
	}
	h := common.FromHex("daf5a779ae972f972197303d7b574746c7ef83eadac0f2791ad23db92e4c8e53") // EIP-155
	sig := mang.Must(crypto.Sign(h, mang.AliceKey))
	in := append(append([]byte{}, h...), common.LeftPadBytes([]byte{sig[64] + 27}, 32)...)
	in = append(in, sig[:64]...)
	pre("ECRECOVER", 1, 0, in)
	in[0] ^= 1
	pre("ECRECOVER'", 1, 0, in)
	pre("SHA256", 2, 0, []byte("abc"))
	pre("IDENTITY", 4, 0, []byte("abc"))
	mod := append(append(common.LeftPadBytes([]byte{1}, 32), common.LeftPadBytes([]byte{1}, 32)...), common.LeftPadBytes([]byte{1}, 32)...)
	pre("MODEXP", 5, 0, append(mod, 3, 5, 17))
	k := mang.Must(ecdsa.GenerateKey(elliptic.P256(), rand.Reader))
	d := sha256.Sum256([]byte("dang nhap"))
	r, s, _ := ecdsa.Sign(rand.Reader, k, d[:])
	pin := append([]byte{}, d[:]...)
	for _, x := range []*big.Int{r, s, k.X, k.Y} {
		pin = append(pin, common.LeftPadBytes(x.Bytes(), 32)...)
	}
	pre("P256VERIFY", 0, 1, pin)
	pin[0] ^= 1
	pre("P256VERIFY'", 0, 1, pin)
}
