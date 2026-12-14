// Dựng lại header của khối thực thi từ ExecutionPayload trong khối beacon và kiểm tra hash.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"math/bits"
	"os"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/trie"
)

type block struct {
	Data struct {
		Message struct {
			Slot        string
			Parent_root common.Hash
			Body        struct {
				Attestations []struct {
					Aggregation_bits, Committee_bits string
					Data                             struct{ Slot string }
				}
				Sync_aggregate    struct{ Sync_committee_bits string }
				Execution_payload struct {
					Parent_hash, State_root, Receipts_root, Prev_randao, Block_hash                                common.Hash
					Fee_recipient                                                                                  common.Address
					Logs_bloom, Extra_data                                                                         string
					Block_number, Gas_limit, Gas_used, Timestamp, Base_fee_per_gas, Blob_gas_used, Excess_blob_gas string
					Transactions                                                                                   []string
					Withdrawals                                                                                    []struct {
						Index, Validator_index, Amount string
						Address                        common.Address
					}
				}
			}
		}
	}
}

func num(s string) uint64 { v, _ := strconv.ParseUint(s, 10, 64); return v }

func count(s string) (n, size int) {
	b, _ := hex.DecodeString(s[2:])
	for _, x := range b {
		n += bits.OnesCount8(x)
	}
	return n, len(b)
}

func main() {
	var b block
	raw, err := os.ReadFile(os.Args[1])
	if err == nil {
		err = json.Unmarshal(raw, &b)
	}
	if err != nil {
		panic(err)
	}
	m := b.Data.Message
	p := m.Body.Execution_payload
	var txs types.Transactions
	size := 0
	for _, s := range p.Transactions {
		t := new(types.Transaction)
		if err := t.UnmarshalBinary(common.FromHex(s)); err != nil {
			panic(err)
		}
		txs, size = append(txs, t), size+len(s)/2-1
	}
	var ws types.Withdrawals
	for _, w := range p.Withdrawals {
		ws = append(ws, &types.Withdrawal{Index: num(w.Index), Validator: num(w.Validator_index), Address: w.Address, Amount: num(w.Amount)})
	}
	wr := types.DeriveSha(ws, trie.NewStackTrie(nil))
	rq := types.CalcRequestsHash(nil) // khối này không có yêu cầu nào
	bg, eb := num(p.Blob_gas_used), num(p.Excess_blob_gas)
	fee, _ := new(big.Int).SetString(p.Base_fee_per_gas, 10)
	h := &types.Header{
		ParentHash: p.Parent_hash, UncleHash: types.EmptyUncleHash, Coinbase: p.Fee_recipient,
		Root: p.State_root, TxHash: types.DeriveSha(txs, trie.NewStackTrie(nil)), ReceiptHash: p.Receipts_root,
		Bloom: types.BytesToBloom(common.FromHex(p.Logs_bloom)), Difficulty: new(big.Int),
		Number: new(big.Int).SetUint64(num(p.Block_number)), GasLimit: num(p.Gas_limit), GasUsed: num(p.Gas_used),
		Time: num(p.Timestamp), Extra: common.FromHex(p.Extra_data), MixDigest: p.Prev_randao, BaseFee: fee,
		WithdrawalsHash: &wr, BlobGasUsed: &bg, ExcessBlobGas: &eb, ParentBeaconRoot: &m.Parent_root, RequestsHash: &rq,
	}
	fmt.Println("slot", m.Slot, "| khối", h.Number, "|", len(txs), "giao dịch,", size, "byte |", len(ws), "lệnh rút")
	fmt.Println("transactionsRoot", h.TxHash)
	fmt.Println("withdrawalsRoot ", wr)
	fmt.Println("hash tính lại   ", h.Hash())
	fmt.Println("block_hash      ", p.Block_hash, h.Hash() == p.Block_hash)
	for _, a := range m.Body.Attestations {
		n, sz := count(a.Aggregation_bits)
		c, _ := count(a.Committee_bits)
		fmt.Printf("chứng thực cho slot %s: %d ủy ban, %d chữ ký, %d byte bit\n", a.Data.Slot, c, n-1, sz)
	}
	n, _ := count(m.Body.Sync_aggregate.Sync_committee_bits)
	fmt.Println("ủy ban đồng bộ:", n, "trên 512")
}
