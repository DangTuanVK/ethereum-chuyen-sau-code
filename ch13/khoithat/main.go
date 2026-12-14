// Chạy lại 61 giao dịch của khối 26618941 theo quy tắc Amsterdam: gas hai chiều, danh sách truy cập và quan hệ phụ thuộc.
// Giới hạn gas của mỗi giao dịch được nâng lên vì người gửi đã đặt giới hạn theo bảng giá cũ.
package main

import (
	"context"
	"fmt"
	"math/big"
	"sort"

	"ethbook/ch06/dulieu"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/misc/eip4844"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/types/bal"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/golang/snappy"
	"github.com/holiman/uint256"
)

type result struct {
	receipts    types.Receipts
	exec, state []uint64
	list        *bal.ConstructionBlockAccessList
	perTx       []*bal.BlockAccessList
}

func main() {
	var h types.Header
	var body dulieu.Body
	dulieu.Load("khoi-26618941", &h)
	dulieu.Load("khoi-26618941", &body)
	old := run(&h, body.Transactions, false)
	now := run(&h, body.Transactions, true)

	var a, b, e, s uint64
	var changed int
	fmt.Printf("%4s %10s %10s %10s %10s %8s\n", "gd", "Osaka", "Amsterdam", "thực thi", "trạng thái", "tỷ lệ")
	for i := range body.Transactions {
		o, n := old.receipts[i], now.receipts[i]
		a, b, e, s = a+o.GasUsed, b+n.GasUsed, e+now.exec[i], s+now.state[i]
		if o.Status != n.Status {
			changed++
		}
		if i < 8 || now.state[i] > 500_000 {
			fmt.Printf("%4d %10d %10d %10d %10d %8.2f\n", i, o.GasUsed, n.GasUsed, now.exec[i], now.state[i], float64(n.GasUsed)/float64(o.GasUsed))
		}
	}
	fmt.Println("tổng Osaka", a, "(header ghi", h.GasUsed, "); tổng biên nhận Amsterdam", b)
	fmt.Println("chiều thực thi", e, "chiều trạng thái", s, "= ", s/1530, "byte; gas của khối", max(e, s), "; biên nhận đổi trạng thái:", changed)
	var ratios []float64
	var noState int
	for i := range body.Transactions {
		ratios = append(ratios, float64(now.receipts[i].GasUsed)/float64(old.receipts[i].GasUsed))
		if now.state[i] == 0 {
			noState++
		}
	}
	sort.Float64s(ratios)
	fmt.Printf("tỷ lệ phí gas Amsterdam/Osaka: nhỏ nhất %.2f, trung vị %.2f, lớn nhất %.2f; %d giao dịch không tạo trạng thái\n", ratios[0], ratios[len(ratios)/2], ratios[len(ratios)-1], noState)

	// Danh sách truy cập của 61 giao dịch (không gồm các lệnh gọi hệ thống đầu và cuối khối).
	list := now.list.ToEncodingObj()
	raw := mang.Must(rlp.EncodeToBytes(list))
	var nw, nwv, nr, nb, nn, nc, idle int
	for _, acc := range *list {
		nw += len(acc.StorageChanges)
		for _, c := range acc.StorageChanges {
			nwv += len(c.SlotChanges)
		}
		nr += len(acc.StorageReads)
		nb += len(acc.BalanceChanges)
		nn += len(acc.NonceChanges)
		nc += len(acc.CodeChanges)
		if len(acc.StorageChanges)+len(acc.StorageReads)+len(acc.BalanceChanges)+len(acc.NonceChanges)+len(acc.CodeChanges) == 0 {
			idle++
		}
	}
	fmt.Printf("danh sách: %d tài khoản (%d chỉ bị chạm), %d slot ghi với %d giá trị, %d slot chỉ đọc, %d số dư, %d nonce, %d mã\n", len(*list), idle, nw, nwv, nr, nb, nn, nc)
	items := len(*list) + nw + nr
	fmt.Printf("%d byte RLP, nén snappy %d byte; %d mục địa chỉ và slot, mức trần %d\n", len(raw), len(snappy.Encode(nil, raw)), items, h.GasLimit/2000)

	// Quan hệ phụ thuộc theo slot lưu trữ: j phụ thuộc i < j nếu i ghi một slot mà j đọc hoặc ghi.
	type key struct {
		a common.Address
		s uint256.Int
	}
	last := map[key][]int{}
	finish := make([]uint64, len(body.Transactions)) // độ dài đường phụ thuộc dài nhất kết thúc tại giao dịch, tính bằng gas
	sender := map[common.Address]int{}
	signer := types.MakeSigner(params.MainnetChainConfig, h.Number, h.Time)
	var indep int
	var longest, total uint64
	hot := map[common.Address]int{}
	for j, l := range now.perTx {
		var start uint64
		conflict := false
		dep := func(i int, a common.Address) {
			conflict = true
			start = max(start, finish[i])
			hot[a]++
		}
		var writes []key
		for _, acc := range *l {
			for _, s := range acc.StorageReads {
				for _, i := range last[key{acc.Address, *s}] {
					dep(i, acc.Address)
				}
			}
			for _, c := range acc.StorageChanges {
				k := key{acc.Address, *c.Slot}
				for _, i := range last[k] {
					dep(i, acc.Address)
				}
				writes = append(writes, k)
			}
		}
		from := mang.Must(types.Sender(signer, body.Transactions[j]))
		if i, ok := sender[from]; ok {
			dep(i, from)
		}
		sender[from] = j
		for _, k := range writes {
			last[k] = append(last[k], j)
		}
		if !conflict {
			indep++
		}
		finish[j] = start + now.exec[j]
		longest = max(longest, finish[j])
		total += now.exec[j]
	}
	fmt.Printf("giao dịch không phụ thuộc giao dịch trước: %d/%d\n", indep, len(now.perTx))
	fmt.Printf("đường phụ thuộc dài nhất %d gas trên tổng %d: tăng tốc tối đa %.2f lần nếu không có danh sách\n", longest, total, float64(total)/float64(longest))
	var big1 uint64
	for _, g := range now.exec {
		big1 = max(big1, g)
	}
	fmt.Printf("giao dịch lớn nhất %d gas: tăng tốc tối đa %.2f lần khi có danh sách\n", big1, float64(total)/float64(big1))
	var hs []common.Address
	for a := range hot {
		hs = append(hs, a)
	}
	sort.Slice(hs, func(i, j int) bool {
		return hot[hs[i]] > hot[hs[j]] || hot[hs[i]] == hot[hs[j]] && hs[i].Cmp(hs[j]) < 0
	})
	for _, a := range hs[:min(4, len(hs))] {
		fmt.Println("  xung đột nhiều nhất ở", a, hot[a])
	}
}

func run(h *types.Header, txs types.Transactions, amsterdam bool) (r result) {
	cfg := *params.MainnetChainConfig
	if amsterdam {
		cfg.AmsterdamTime = &h.Time
	}
	st := dulieu.PreState()
	rules := cfg.Rules(h.Number, true, h.Time)
	st.Finalise(rules)
	evm := vm.NewEVM(vm.BlockContext{
		CanTransfer: core.CanTransfer, Transfer: core.Transfer,
		GetHash:  func(n uint64) common.Hash { return h.ParentHash },
		Coinbase: h.Coinbase, GasLimit: h.GasLimit, BlockNumber: h.Number, Time: h.Time, Difficulty: new(big.Int),
		BaseFee: h.BaseFee, BlobBaseFee: eip4844.CalcBlobFee(params.MainnetChainConfig, h), Random: &h.MixDigest, CostPerStateByte: params.CostPerStateByte,
	}, st, &cfg, vm.Config{})
	signer := types.MakeSigner(&cfg, h.Number, h.Time)
	r.list = bal.NewConstructionBlockAccessList()
	for i, tx := range txs {
		msg := mang.Must(core.TransactionToMessage(tx, signer, h.BaseFee))
		if amsterdam {
			msg.GasLimit *= 20
			// Bù cho phần gas tăng thêm phải ứng trước để số dư không thành lý do từ chối.
			need := new(uint256.Int).Mul(uint256.NewInt(msg.GasLimit), msg.GasFeeCap)
			st.AddBalance(msg.From, need, 0)
			st.Finalise(rules)
		}
		st.SetTxContext(tx.Hash(), i, uint32(i+1))
		gp := core.NewGasPool(1 << 40)
		rec, list, err := core.ApplyTransactionWithEVM(context.Background(), msg, gp, st, h.Number, h.Hash(), h.Time, tx, evm)
		if err != nil {
			panic(fmt.Sprint(i, " ", err))
		}
		r.receipts = append(r.receipts, rec)
		r.exec, r.state = append(r.exec, gp.CumulativeExecution()), append(r.state, gp.CumulativeState())
		if amsterdam {
			r.list.Merge(list)
			r.perTx = append(r.perTx, list.ToEncodingObj())
		}
	}
	return r
}
