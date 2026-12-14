// Áp các quy tắc chính của ERC-7562 lên bước xác minh, dùng erc7562Tracer của Geth.
package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sort"

	"ethbook/ch08/thu"
	"ethbook/ch08/vi4337"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
)

// frame là các trường cần dùng trong kết quả của erc7562Tracer.
type frame struct {
	Type          string
	To            common.Address
	AccessedSlots struct {
		Reads, Writes map[common.Hash]any
	}
	UsedOpcodes map[hexutil.Uint64]uint64
	Keccak      []hexutil.Bytes
	Calls       []frame
}

var blocked = []vm.OpCode{vm.ORIGIN, vm.GASPRICE, vm.BLOCKHASH, vm.COINBASE, vm.TIMESTAMP, vm.NUMBER, vm.DIFFICULTY,
	vm.GASLIMIT, vm.BASEFEE, vm.BLOBHASH, vm.BLOBBASEFEE, vm.GAS, vm.CREATE, vm.INVALID, vm.SELFDESTRUCT}

type checker struct {
	e                 *thu.E
	sender, paymaster common.Address
	keccak            []hexutil.Bytes
	found             map[string]bool
}

// associated xét slot có dạng keccak(A || x) + n với 0 <= n <= 128 hay không.
func (c *checker) associated(slot common.Hash, a common.Address) bool {
	if slot == common.BytesToHash(a[:]) {
		return true
	}
	for _, p := range c.keccak {
		if len(p) != 64 || common.BytesToHash(p[:32]) != common.BytesToHash(a[:]) {
			continue
		}
		d := new(big.Int).Sub(slot.Big(), crypto.Keccak256Hash(p).Big())
		if d.Sign() >= 0 && d.Cmp(big.NewInt(128)) <= 0 {
			return true
		}
	}
	return false
}

func (c *checker) walk(f frame, entity string) {
	if f.To == vi4337.EntryPoint { // lời gọi nạp đặt cọc vào EntryPoint được phép
		return
	}
	for _, op := range blocked {
		if k := f.UsedOpcodes[hexutil.Uint64(op)]; k > 0 {
			c.found[fmt.Sprintf("CẤM    %s dùng %v", entity, op)] = true
		}
	}
	slots := map[common.Hash]string{}
	for s := range f.AccessedSlots.Reads {
		slots[s] = "đọc"
	}
	for s := range f.AccessedSlots.Writes {
		slots[s] = "ghi"
	}
	for s, how := range slots {
		what := fmt.Sprintf("%s %s một slot của %s", entity, how, c.e.Names[f.To])
		switch {
		case f.To == c.sender:
			c.found["được   "+what+" (lưu trữ của ví)"] = true
		case c.associated(s, c.sender):
			c.found["được   "+what+" (gắn với ví)"] = true
		case f.To == c.paymaster || c.associated(s, c.paymaster):
			c.found["CẦN CỌC "+what+" (gắn với bên trả hộ)"] = true
		default:
			c.found["CẤM    "+what+" (dùng chung)"] = true
		}
	}
	for _, x := range f.Calls {
		c.walk(x, entity)
	}
}

// check chạy handleOps với công cụ theo vết và xét các khung trước innerHandleOp.
func check(title string, e *thu.E, op vi4337.Op, paymaster common.Address) {
	fmt.Println("==", title)
	raw := e.TraceRaw("erc7562Tracer", mang.Bob, vi4337.EntryPoint, nil, hopdong.NewIEntryPoint().PackHandleOps([]vi4337.Op{op}, mang.Bob))
	var root frame
	mang.Must(0, json.Unmarshal(raw, &root))
	c := &checker{e: e, sender: op.Sender, paymaster: paymaster, keccak: root.Keccak, found: map[string]bool{}}
	for _, f := range root.Calls {
		if f.To == vi4337.EntryPoint {
			break // innerHandleOp: bắt đầu phần thực thi, không bị hạn chế
		}
		switch f.To {
		case op.Sender:
			c.walk(f, "ví")
		case paymaster:
			c.walk(f, "bên trả hộ")
		}
	}
	var lines []string
	for l := range c.found {
		lines = append(lines, l)
	}
	sort.Strings(lines)
	for _, l := range lines {
		fmt.Println(" ", l)
	}
}

func main() {
	e := thu.New()
	for a, acc := range vi4337.Alloc() {
		e.State.SetCode(a, acc.Code, tracing.CodeChangeUnspecified)
		e.State.SetNonce(a, acc.Nonce, tracing.NonceChangeUnspecified)
	}
	ep, ví, trả, tk := hopdong.NewIEntryPoint(), hopdong.NewViThongMinh(), hopdong.NewTraBangToken(), hopdong.NewTokenTra()
	zero := new(big.Int)
	w := e.Deploy("ví", mang.Bob, zero, hopdong.ViThongMinhMetaData.Bin, ví.PackConstructor(vi4337.EntryPoint, mang.Alice))
	token := e.Deploy("token", mang.Bob, zero, hopdong.TokenTraMetaData.Bin, nil)
	pm := e.Deploy("bên trả hộ", mang.Bob, zero, hopdong.TraBangTokenMetaData.Bin, trả.PackConstructor(vi4337.EntryPoint, token))
	clock := e.Deploy("ViDocGio", mang.Bob, zero, hopdong.ViDocGioMetaData.Bin, nil)
	for _, a := range []common.Address{w, pm, clock} {
		e.Must(mang.Bob, vi4337.EntryPoint, thu.Eth(1), ep.PackDepositTo(a))
	}
	e.Must(mang.Bob, token, zero, tk.PackMint(w, big.NewInt(100000)))
	e.Must(mang.Alice, w, zero, ví.PackExecute(token, zero, tk.PackApprove(pm, big.NewInt(100000))))

	chain := mang.Must(ep.UnpackGetNonce(e.Must(mang.Bob, vi4337.EntryPoint, zero, ep.PackGetNonce(w, zero))))
	mk := func(a common.Address, pmd []byte) vi4337.Op {
		o := vi4337.Op{Sender: a, Nonce: chain, AccountGasLimits: vi4337.Pack(150000, 100000),
			PreVerificationGas: big.NewInt(50000), GasFees: vi4337.Pack(1, 10), PaymasterAndData: pmd}
		h := mang.Must(ep.UnpackGetUserOpHash(e.Must(mang.Bob, vi4337.EntryPoint, zero, ep.PackGetUserOpHash(o))))
		o.Signature = vi4337.Sign(h, mang.AliceKey)
		return o
	}
	check("ví dùng chữ ký của chủ", e, mk(w, nil), common.Address{})
	g := vi4337.Pack(100000, 60000)
	check("ví, phí trả bằng token", e, mk(w, append(pm.Bytes(), g[:]...)), pm)
	check("ví đọc đồng hồ khi xác minh", e, mk(clock, nil), common.Address{})
}
