// Chạy lại 61 giao dịch của khối 26618941 từ trạng thái trước khối, đối chiếu gốc biên nhận,
// và thống kê gas theo nhóm lệnh.
package main

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"time"

	"ethbook/ch06/dulieu"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/misc/eip4844"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie"
)

func group(o vm.OpCode) string {
	switch {
	case o == vm.SLOAD || o == vm.SSTORE:
		return o.String()
	case o >= vm.CREATE && o <= vm.STATICCALL && o != vm.RETURN:
		return "gọi, tạo hợp đồng"
	case o >= vm.LOG0 && o <= vm.LOG4:
		return "sự kiện"
	case o == vm.BALANCE || o == vm.EXTCODESIZE || o == vm.EXTCODEHASH || o == vm.EXTCODECOPY:
		return "đọc tài khoản khác"
	}
	return "tính toán, ngăn xếp, bộ nhớ, nhảy"
}

func main() {
	var h types.Header
	var body dulieu.Body
	var want types.Receipts
	dulieu.Load("khoi-26618941", &h)
	dulieu.Load("khoi-26618941", &body)
	dulieu.Load("bien-nhan-26618941", &want)
	st := dulieu.PreState()
	cfg := params.MainnetChainConfig
	rules := cfg.Rules(h.Number, true, h.Time)
	st.Finalise(rules)

	// Thống kê: gas của lệnh gọi không kể phần chuyển cho khung con.
	gas, cnt := map[string]uint64{}, map[string]int{}
	slots := map[string]int{}
	tx0, tx0n := map[string]uint64{}, map[string]int{}
	var maxDepth, frames, steps int
	var intrinsic, refund, floor uint64
	var floorTx int
	hooks := &tracing.Hooks{
		OnEnter: func(d int, typ byte, _, _ common.Address, _ []byte, g uint64, _ *big.Int) {
			frames++
			maxDepth = max(maxDepth, d)
			if d > 0 { // trừ gas của khung con, kể cả 2300 cộng thêm; phần khung con dùng được đếm riêng
				if vm.OpCode(typ) != vm.CREATE && vm.OpCode(typ) != vm.CREATE2 {
					gas["gọi, tạo hợp đồng"] -= g
				}
			}
		},
		OnGasChange: func(old, new uint64, r tracing.GasChangeReason) {
			switch r {
			case tracing.GasChangeTxRefunds:
				refund += new - old
			case tracing.GasChangeTxDataFloor:
				floor += old - new
				floorTx++
			case tracing.GasChangeCallPrecompiledContract:
				gas["hợp đồng tiền biên dịch"] += old - new
				cnt["hợp đồng tiền biên dịch"]++
			case tracing.GasChangeCallCodeStorage:
				gas["lưu mã hợp đồng mới"] += old - new
			case tracing.GasChangeCallFailedExecution:
				gas["mất do dừng bất thường"] += old - new
			}
		},
		OnOpcode: func(pc uint64, op byte, _, cost uint64, s tracing.OpContext, _ []byte, _ int, err error) {
			if err != nil {
				return
			}
			steps++
			o := vm.OpCode(op)
			if st.TxIndex() == 0 {
				tx0[group(o)] += cost
				tx0n[group(o)]++
				if d := s.StackData(); o == vm.SLOAD || o == vm.SSTORE {
					v := ""
					if o == vm.SSTORE {
						v = " = " + d[len(d)-2].Hex()
					}
					fmt.Printf("  giao dịch 0, pc %04x %-6s %.14s...%s giá %d\n", pc, o, d[len(d)-1].Hex(), v, cost)
				} else if o >= vm.LOG0 && o <= vm.LOG4 || o == vm.KECCAK256 {
					fmt.Printf("  giao dịch 0, pc %04x %s giá %d\n", pc, o, cost)
				}
			}
			gas[group(o)] += cost
			cnt[group(o)]++
			if o == vm.SLOAD || o == vm.SSTORE {
				slots[fmt.Sprintf("%s giá %d", o, cost)]++
			}
		},
	}
	ctx := vm.BlockContext{
		CanTransfer: core.CanTransfer, Transfer: core.Transfer,
		GetHash: func(n uint64) common.Hash {
			if n == h.Number.Uint64()-1 {
				return h.ParentHash
			}
			panic(fmt.Sprint("cần hash của khối ", n))
		},
		Coinbase: h.Coinbase, GasLimit: h.GasLimit, BlockNumber: h.Number, Time: h.Time, Difficulty: new(big.Int),
		BaseFee: h.BaseFee, BlobBaseFee: eip4844.CalcBlobFee(cfg, &h), Random: &h.MixDigest,
	}
	run := func(tr *tracing.Hooks) (types.Receipts, uint64) {
		gp := core.NewGasPool(h.GasLimit)
		evm := vm.NewEVM(ctx, st, cfg, vm.Config{Tracer: tr})
		signer := types.MakeSigner(cfg, h.Number, h.Time)
		var rs types.Receipts
		var used uint64
		for i, tx := range body.Transactions {
			msg := mang.Must(core.TransactionToMessage(tx, signer, h.BaseFee))
			st.SetTxContext(tx.Hash(), i, uint32(i+1))
			r, _, err := core.ApplyTransactionWithEVM(context.Background(), msg, gp, st, h.Number, h.Hash(), h.Time, tx, evm)
			mang.Must(0, err)
			rs = append(rs, r)
			used += r.GasUsed
			if tr != nil {
				intrinsic += mang.Must(core.IntrinsicGas(tx.Data(), tx.AccessList(), tx.SetCodeAuthorizations(), msg.From, tx.To(), msg.Value, rules))
			}
		}
		return rs, used
	}
	snap := st.Copy()
	rs, used := run(hooks)
	fmt.Println("gas đã dùng", used, "header ghi", h.GasUsed, used == h.GasUsed)
	root := types.DeriveSha(rs, trie.NewStackTrie(nil))
	fmt.Println("gốc biên nhận", root, root == h.ReceiptHash)
	fmt.Println("Bloom", types.MergeBloom(rs) == h.Bloom)

	d := body.Transactions[0].Data()
	zero := 0
	for _, b := range d {
		if b == 0 {
			zero++
		}
	}
	fmt.Printf("giao dịch 0: %d byte dữ liệu, %d byte 0; nhóm lệnh %v %v; gas %d\n", len(d), zero, tx0, tx0n, rs[0].GasUsed)
	gas["gas nội tại"] = intrinsic
	var sum uint64
	var ks []string
	for k, v := range gas {
		sum += v
		ks = append(ks, k)
	}
	fmt.Println("tổng trước hoàn và giá sàn", sum, "chênh với gas đã dùng", int64(sum)-int64(used))
	fmt.Println("hoàn gas", refund, "bù theo giá sàn", floor, "ở", floorTx, "giao dịch; kiểm tra", sum-refund+floor == used)
	sort.Slice(ks, func(i, j int) bool { return gas[ks[i]] > gas[ks[j]] })
	for _, k := range ks {
		fmt.Printf("  %-36s %8d gas %5.1f%%  %6d lần\n", k, gas[k], 100*float64(gas[k])/float64(sum), cnt[k])
	}
	fmt.Println("số lệnh", steps, "số khung", frames, "độ sâu lớn nhất", maxDepth)
	var ss []string
	for k := range slots {
		ss = append(ss, k)
	}
	sort.Strings(ss)
	for _, k := range ss {
		fmt.Printf("  %-20s %d lần\n", k, slots[k])
	}
	// Thời gian chạy không có công cụ theo dõi, lấy lần nhanh nhất trong 20 lần.
	best := time.Hour
	for i := 0; i < 20; i++ {
		st = snap.Copy()
		t := time.Now()
		run(nil)
		best = min(best, time.Since(t))
	}
	fmt.Printf("chạy lại 61 giao dịch: %.2f ms, %.0f triệu gas mỗi giây (dữ liệu nằm sẵn trong bộ nhớ, người gửi đã khôi phục từ trước)\n", float64(best.Microseconds())/1000, float64(used)/best.Seconds()/1e6)

}
