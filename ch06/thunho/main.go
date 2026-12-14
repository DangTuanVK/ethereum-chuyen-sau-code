// Hàm thực thi và quyết toán giao dịch viết theo thuật toán của chương 6, kiểm bằng khối 26618941.
// Chỉ dùng máy ảo, StateDB và kiểu dữ liệu của Geth, không dùng gói core/state_transition.
package main

import (
	"errors"
	"fmt"
	"math/big"

	"ethbook/ch06/dulieu"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/misc/eip4844"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/holiman/uint256"
)

var errInvalid = errors.New("giao dịch không hợp lệ")

const why = tracing.BalanceChangeUnspecified

func wei(gas uint64, price *big.Int) *uint256.Int {
	return uint256.MustFromBig(new(big.Int).Mul(new(big.Int).SetUint64(gas), price))
}

// intrinsic trả về gas nội tại và giá sàn của dữ liệu.
func intrinsic(tx *types.Transaction) (g0, floor uint64) {
	g0 = 21000
	tokens := uint64(0)
	for _, b := range tx.Data() {
		if b == 0 {
			tokens++
		} else {
			tokens += 4
		}
	}
	g0 += 4 * tokens
	if tx.To() == nil {
		g0 += 32000 + 2*uint64((len(tx.Data())+31)/32)
	}
	for _, a := range tx.AccessList() {
		g0 += 2400 + 1900*uint64(len(a.StorageKeys))
	}
	g0 += 25000 * uint64(len(tx.SetCodeAuthorizations()))
	return g0, 21000 + 10*tokens
}

// delegate áp dụng danh sách ủy quyền EIP-7702 và trả về phần hoàn gas.
func delegate(st *state.StateDB, list []types.SetCodeAuthorization, id *big.Int) (refund uint64) {
	for _, a := range list {
		if !a.ChainID.IsZero() && a.ChainID.CmpBig(id) != 0 || a.Nonce+1 < a.Nonce {
			continue
		}
		who, err := a.Authority()
		if err != nil {
			continue
		}
		st.AddAddressToAccessList(who)
		code := st.GetCode(who)
		if _, ok := types.ParseDelegation(code); len(code) > 0 && !ok || st.GetNonce(who) != a.Nonce {
			continue
		}
		if st.Exist(who) {
			refund += 12500
		}
		if a.Address == (common.Address{}) {
			st.SetCode(who, nil, tracing.CodeChangeUnspecified)
		} else {
			st.SetCode(who, types.AddressToDelegation(a.Address), tracing.CodeChangeUnspecified)
		}
		st.SetNonce(who, a.Nonce+1, tracing.NonceChangeUnspecified)
	}
	return refund
}

// apply thực thi một giao dịch; room là phần gas còn trống của khối.
func apply(evm *vm.EVM, st *state.StateDB, h *types.Header, tx *types.Transaction, room uint64) (used uint64, ok bool, err error) {
	cfg := evm.ChainConfig()
	rules := evm.GetRules()
	from := mang.Must(types.Sender(types.MakeSigner(cfg, h.Number, h.Time), tx))
	g0, floor := intrinsic(tx)
	limit := tx.Gas()

	// Giá thực trả p = min(F, b + t).
	price := new(big.Int).Add(h.BaseFee, tx.GasTipCap())
	if price.Cmp(tx.GasFeeCap()) > 0 {
		price = tx.GasFeeCap()
	}
	// Điều kiện hợp lệ; số dư phải đủ theo phí tối đa.
	worst := new(big.Int).Mul(new(big.Int).SetUint64(limit), tx.GasFeeCap())
	worst.Add(worst, tx.Value())
	blobGas := tx.BlobGas()
	if blobGas > 0 {
		worst.Add(worst, new(big.Int).Mul(new(big.Int).SetUint64(blobGas), tx.BlobGasFeeCap()))
	}
	switch {
	case st.GetNonce(from) != tx.Nonce(), limit > room, limit > 1<<24, limit < max(g0, floor),
		tx.GasFeeCap().Cmp(h.BaseFee) < 0, tx.GasTipCap().Cmp(tx.GasFeeCap()) > 0,
		st.GetBalance(from).ToBig().Cmp(worst) < 0:
		return 0, false, errInvalid
	}
	// Trừ trước phí, tăng nonce.
	st.SubBalance(from, wei(limit, price), why)
	if blobGas > 0 {
		st.SubBalance(from, wei(blobGas, evm.Context.BlobBaseFee), why)
	}
	evm.SetTxContext(vm.TxContext{Origin: from, GasPrice: uint256.MustFromBig(price), BlobHashes: tx.BlobHashes()})
	st.Prepare(rules, from, h.Coinbase, tx.To(), vm.ActivePrecompiles(rules), tx.AccessList())

	// Khung ngoài cùng.
	var left vm.GasBudget
	var vmerr error
	value := uint256.MustFromBig(tx.Value())
	gas := vm.NewGasBudget(limit-g0, 0)
	authRefund := uint64(0)
	if tx.To() == nil {
		_, _, left, vmerr = evm.Create(from, tx.Data(), gas, value)
	} else {
		st.SetNonce(from, tx.Nonce()+1, tracing.NonceChangeUnspecified)
		authRefund = delegate(st, tx.SetCodeAuthorizations(), cfg.ChainID)
		if t, ok := types.ParseDelegation(st.GetCode(*tx.To())); ok {
			st.AddAddressToAccessList(t)
		}
		_, left, vmerr = evm.Call(from, *tx.To(), tx.Data(), gas, value)
	}
	// Quyết toán: hoàn gas, giá sàn, trả phần dư, trả phí ưu tiên.
	before := limit - left.ExecutionGas
	used = before - min(st.GetRefund()+authRefund, before/5)
	used = max(used, floor)
	st.AddBalance(from, wei(limit-used, price), why)
	st.AddBalance(h.Coinbase, wei(used, new(big.Int).Sub(price, h.BaseFee)), why)
	st.Finalise(rules)
	return used, vmerr == nil, nil
}

func main() {
	var h types.Header
	var body dulieu.Body
	var want types.Receipts
	dulieu.Load("khoi-26618941", &h)
	dulieu.Load("khoi-26618941", &body)
	dulieu.Load("bien-nhan-26618941", &want)
	cfg := params.MainnetChainConfig
	st := dulieu.PreState()
	st.Finalise(cfg.Rules(h.Number, true, h.Time))
	coin0 := st.GetBalance(h.Coinbase).ToBig()
	evm := vm.NewEVM(vm.BlockContext{
		CanTransfer: core.CanTransfer, Transfer: core.Transfer, GetHash: func(uint64) common.Hash { return h.ParentHash },
		Coinbase: h.Coinbase, GasLimit: h.GasLimit, BlockNumber: h.Number, Time: h.Time, Difficulty: new(big.Int),
		BaseFee: h.BaseFee, BlobBaseFee: eip4844.CalcBlobFee(cfg, &h), Random: &h.MixDigest,
	}, st, cfg, vm.Config{})

	var total uint64
	var rs types.Receipts
	for i, tx := range body.Transactions {
		st.SetTxContext(tx.Hash(), i, uint32(i+1))
		used, ok, err := apply(evm, st, &h, tx, h.GasLimit-total)
		mang.Must(0, err)
		total += used
		r := &types.Receipt{Type: tx.Type(), CumulativeGasUsed: total, Logs: st.GetLogs(tx.Hash(), h.Number.Uint64(), h.Hash(), h.Time)}
		if ok {
			r.Status = 1
		}
		r.Bloom = types.CreateBloom(r)
		rs = append(rs, r)
		if used != want[i].GasUsed {
			fmt.Println("khác ở giao dịch", i, used, want[i].GasUsed)
		}
	}
	root := types.DeriveSha(rs, trie.NewStackTrie(nil))
	fmt.Println("gas", total, total == h.GasUsed)
	fmt.Println("gốc biên nhận", root, root == h.ReceiptHash)
	fmt.Println("thay đổi số dư của địa chỉ nhận phí", new(big.Int).Sub(st.GetBalance(h.Coinbase).ToBig(), coin0))
}
