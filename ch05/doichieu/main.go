// Sinh chương trình ngẫu nhiên, chạy trên máy ảo nhỏ và Geth, ghi lại để đối chiếu với đặc tả.
package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"

	"ethbook/ch05/geth"
	"ethbook/ch05/mayao"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/holiman/uint256"
)

const N, gasLimit = 20000, 60000

type Vector struct {
	Code, Input, Ret string
	Status           string // ok, revert, halt
	Gas              uint64
	Refund           uint64
	Slots            [4]string
	Steps            int
}

// gen sinh một chương trình: đa số lệnh có đủ toán hạng, một phần nhỏ cố ý sai.
func gen(r *rand.Rand, ops []byte) []byte {
	var code []byte
	depth := 0
	var dests []int
	for i, n := 0, 5+r.Intn(60); i < n; i++ {
		c := ops[r.Intn(len(ops))]
		switch r.Intn(10) {
		case 0:
			c = 0x55
		case 1:
			c = 0x54
		case 2, 3, 4:
			c = 0x60
		}
		in, out, _ := mayao.Info(c)
		for depth < in && r.Intn(200) > 0 { // thiếu toán hạng: đẩy thêm số nhỏ
			code = append(code, 0x60, byte(r.Intn(6)))
			depth++
		}
		if c == 0x56 || c == 0x57 { // nhảy: thường tới đích hợp lệ phía trước
			if len(dests) > 0 && r.Intn(5) > 0 {
				code = append(code, 0x60, byte(dests[r.Intn(len(dests))]))
				depth++
			}
		}
		if c == 0x5b {
			dests = append(dests, len(code))
		}
		code = append(code, c)
		if c >= 0x60 && c <= 0x7f {
			for k := 0; k <= int(c)-0x60; k++ {
				b := byte(r.Intn(256))
				if c == 0x60 {
					b = byte(r.Intn(5))
				}
				code = append(code, b)
			}
		}
		depth += out - in
		if depth < 0 {
			depth = 0
		}
	}
	return append(code, 0x60, 0x40, 0x5f, 0xf3) // RETURN(0, 64)
}

func main() {
	var ops []byte
	for c := 1; c < 256; c++ {
		if _, _, ok := mayao.Info(byte(c)); ok && c != 0xf3 {
			ops = append(ops, byte(c))
		}
	}
	r := rand.New(rand.NewSource(5))
	// Trạng thái đầu: slot 0 bằng 0, slot 1 bằng 7, slot 2 bằng 1, slot 3 bằng 0.
	pre := [4]uint64{0, 7, 1, 0}
	var vs []Vector
	count := map[string]int{}
	steps, seen := 0, map[byte]bool{}
	for i := 0; i < N; i++ {
		code := gen(r, ops)
		input := make([]byte, r.Intn(70))
		r.Read(input)

		n := 0
		var left uint64
		h := &tracing.Hooks{
			OnOpcode: func(_ uint64, op byte, _, _ uint64, _ tracing.OpContext, _ []byte, _ int, _ error) {
				n++
				seen[op] = true
			},
			OnExitV2: func(_ int, _ []byte, g tracing.Gas, _ error, _ bool) { left = g.Execution },
		}
		cfg := geth.Config(gasLimit, h)
		cfg.State.CreateAccount(geth.Contract)
		cfg.State.SetCode(geth.Contract, code, tracing.CodeChangeUnspecified)
		st, orig := map[mayao.Word]mayao.Word{}, map[mayao.Word]mayao.Word{}
		for k, v := range pre {
			cfg.State.SetState(geth.Contract, common.BytesToHash([]byte{byte(k)}), common.BytesToHash([]byte{byte(v)}))
			st[*uint256.NewInt(uint64(k))] = *uint256.NewInt(v)
			orig[*uint256.NewInt(uint64(k))] = *uint256.NewInt(v)
		}
		cfg.State.Finalise(cfg.ChainConfig.Rules(cfg.BlockNumber, true, cfg.Time))
		ret, _, err := runtime.Call(geth.Contract, input, cfg)
		v := Vector{Code: common.Bytes2Hex(code), Input: common.Bytes2Hex(input), Ret: common.Bytes2Hex(ret), Status: "ok", Gas: left, Refund: cfg.State.GetRefund(), Steps: n}
		if errors.Is(err, vm.ErrExecutionReverted) {
			v.Status = "revert"
		} else if err != nil {
			v.Status, v.Ret = "halt", ""
		}
		for k := range v.Slots {
			v.Slots[k] = cfg.State.GetState(geth.Contract, common.BytesToHash([]byte{byte(k)})).Hex()
		}

		f := &mayao.Frame{Code: code, Input: input, Gas: gasLimit, Storage: st, Original: orig, Warm: map[mayao.Word]bool{}}
		ret2, err2 := mayao.Run(f)
		w := Vector{Code: v.Code, Input: v.Input, Ret: common.Bytes2Hex(ret2), Status: "ok", Gas: f.Gas, Refund: uint64(f.Refund), Steps: n}
		if err2 == mayao.ErrRevert {
			w.Status = "revert"
		} else if err2 != nil {
			w.Status = "halt"
		}
		for k := range w.Slots {
			x := f.Storage[*uint256.NewInt(uint64(k))]
			w.Slots[k] = common.Hash(x.Bytes32()).Hex()
		}
		if v != w {
			fmt.Printf("KHÁC ở chương trình %d\nGeth %+v\nnhỏ  %+v\n%v\n", i, v, w, err)
			os.Exit(1)
		}
		count[v.Status]++
		steps += n
		vs = append(vs, v)
	}
	fmt.Printf("%d chương trình, %d lệnh đã chạy, %d mã lệnh khác nhau trên %d mã được hỗ trợ\n", N, steps, len(seen), len(ops)+1)
	fmt.Printf("kết thúc bình thường %d, hoàn tác %d, dừng bất thường %d\n", count["ok"], count["revert"], count["halt"])
	fmt.Println("máy ảo nhỏ và Geth khớp trên mọi chương trình")
	f := mang.Must(os.Create("ch05/ket-qua/vectors.json.gz"))
	z := gzip.NewWriter(f)
	mang.Must(0, json.NewEncoder(z).Encode(vs))
	mang.Must(0, z.Close())
	mang.Must(0, f.Close())
}
