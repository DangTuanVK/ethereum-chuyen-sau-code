// Bằng chứng biên nhận trong khối thật, tập đã truy cập khi hoàn tác, hoàn gas và giá sàn, thống kê theo loại.
package main

import (
	"bytes"
	"fmt"
	"math/big"
	"sort"

	"ethbook/ch05/geth"
	"ethbook/ch06/dulieu"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethdb/memorydb"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

func main() {
	var h types.Header
	var body dulieu.Body
	var rs types.Receipts
	dulieu.Load("khoi-26618941", &h)
	dulieu.Load("khoi-26618941", &body)
	dulieu.Load("bien-nhan-26618941", &rs)

	fmt.Println("== bằng chứng biên nhận")
	tr := trie.NewEmpty(triedb.NewDatabase(rawdb.NewMemoryDatabase(), nil))
	for i, r := range rs {
		tr.MustUpdate(mang.Must(rlp.EncodeToBytes(uint(i))), mang.Must(r.MarshalBinary()))
	}
	fmt.Println("gốc", tr.Hash(), tr.Hash() == h.ReceiptHash)
	for _, i := range []uint{0, 30, 60} {
		key := mang.Must(rlp.EncodeToBytes(i))
		db := memorydb.New()
		mang.Must(0, tr.Prove(key, db))
		total, n := 0, 0
		var lens []int
		it := db.NewIterator(nil, nil)
		for it.Next() {
			total += len(it.Value())
			lens = append(lens, len(it.Value()))
			n++
		}
		v, err := trie.VerifyProof(h.ReceiptHash, key, db)
		fmt.Printf("biên nhận %d: khóa %x, %d nút %v, %d byte; kiểm tra %v, đúng giá trị %v\n", i, key, n, lens, total, err, bytes.Equal(v, mang.Must(rs[i].MarshalBinary())))
	}
	tot := 0
	for _, r := range rs {
		tot += len(mang.Must(r.MarshalBinary()))
	}
	fmt.Println("tổng dữ liệu biên nhận", tot, "byte; header", len(mang.Must(rlp.EncodeToBytes(&h))))
	l := rs[0].Logs[0]
	fmt.Printf("sự kiện 0: địa chỉ %s\n", l.Address)
	for i, t := range l.Topics {
		fmt.Printf("  chủ đề %d %x\n", i, t)
	}
	fmt.Printf("  dữ liệu %x = %s\n  keccak %x\n", l.Data, new(big.Int).SetBytes(l.Data), crypto.Keccak256([]byte("Transfer(address,address,uint256)")))

	fmt.Println("== theo loại giao dịch")
	type s struct{ n, gas, logs, limit uint64 }
	m := map[uint8]*s{}
	for i, r := range rs {
		if m[r.Type] == nil {
			m[r.Type] = &s{}
		}
		x := m[r.Type]
		x.n++
		x.gas += r.GasUsed
		x.logs += uint64(len(r.Logs))
		x.limit += body.Transactions[i].Gas()
	}
	for t := uint8(0); t < 5; t++ {
		if x := m[t]; x != nil {
			fmt.Printf("loại %d: %2d giao dịch, %7d gas, %7d giới hạn, %d sự kiện\n", t, x.n, x.gas, x.limit, x.logs)
		}
	}
	idx := make([]int, len(rs))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return rs[idx[a]].GasUsed > rs[idx[b]].GasUsed })
	for _, i := range idx[:5] {
		t := body.Transactions[i]
		fmt.Printf("  vị trí %2d loại %d gas %6d giới hạn %7d dữ liệu %5d byte sự kiện %d\n", i, t.Type(), rs[i].GasUsed, t.Gas(), len(t.Data()), len(rs[i].Logs))
	}

	fmt.Println("== tập đã truy cập khi khung con hoàn tác")
	M, L, C := common.HexToAddress("0xaaaa"), common.HexToAddress("0xbbbb"), common.HexToAddress("0xcccc")
	for _, end := range []string{"00", "5f5ffd"} {
		cfg := geth.Config(1e6, nil)
		// M: SLOAD(5); CALL L; CALL L; BALANCE(C); SLOAD(5). L: SLOAD(7); BALANCE(C); kết thúc.
		cfg.State.SetCode(M, common.FromHex("60055450"+"5f5f5f5f5f61bbbb5af150"+"5f5f5f5f5f61bbbb5af150"+"61cccc3150"+"60055450"+"00"), tracing.CodeChangeUnspecified)
		cfg.State.SetCode(L, common.FromHex("60075450"+"61cccc3150"+end), tracing.CodeChangeUnspecified)
		_ = C
		var used, inner uint64
		cfg.EVMConfig.Tracer = &tracing.Hooks{
			OnOpcode: func(_ uint64, op byte, _, cost uint64, _ tracing.OpContext, _ []byte, d int, _ error) {
				if o := vm.OpCode(op); o == vm.SLOAD || o == vm.BALANCE {
					fmt.Printf("  khung %d %-8s %d\n", d-1, o, cost)
				}
			},
			OnEnter: func(d int, _ byte, _, _ common.Address, _ []byte, g uint64, _ *big.Int) { inner = g },
			OnExit:  func(d int, _ []byte, g uint64, _ error, _ bool) { used = g },
		}
		_, _, err := runtime.Call(M, nil, cfg)
		_ = inner
		fmt.Println("kết thúc khung con", end, "tổng", used, err)
	}

	fmt.Println("== hoàn gas và giá sàn")
	n := mang.New()
	nonce := uint64(0)
	send := func(to *common.Address, data []byte) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: 10_000_000, To: to, Data: data})
		nonce++
		return r
	}
	rt := common.FromHex("5f358060f81c9060f01c60ff16" + "5b" + "8015601d57" + "81815560019003600d56" + "5b00")
	initc := append(common.FromHex(fmt.Sprintf("60%02x8060095f395ff3", len(rt))), rt...)
	c := send(nil, initc).ContractAddress
	for _, extra := range []int{0, 500, 1000, 1500, 2000} {
		send(&c, []byte{1, 5})
		data := append([]byte{0, 5}, bytes.Repeat([]byte{0xff}, extra)...)
		tau := 1 + 4 + 4*extra
		r := send(&c, data)
		before := 21000 + 4*tau + 5*5046 + 50
		fmt.Printf("thêm %4d byte: thẻ %5d, trước hoàn %6d, sau hoàn %6d, sàn %6d, biên nhận %6d\n", extra, tau, before, before-min(before/5, 24000), 21000+10*tau, r.GasUsed)
	}
}
