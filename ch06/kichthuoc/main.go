// Kích thước từng trường của header và phần thân khối 26618941 trong mã hóa RLP.
package main

import (
	"fmt"

	"ethbook/ch06/dulieu"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"
)

var ten = []string{"parent_hash", "ommers_hash", "coinbase", "state_root", "transactions_root", "receipt_root", "bloom", "difficulty", "number",
	"gas_limit", "gas_used", "timestamp", "extra_data", "prev_randao", "nonce", "base_fee_per_gas", "withdrawals_root", "blob_gas_used",
	"excess_blob_gas", "parent_beacon_block_root", "requests_hash"}

func main() {
	var h types.Header
	var body dulieu.Body
	dulieu.Load("khoi-26618941", &h)
	dulieu.Load("khoi-26618941", &body)
	enc, _ := rlp.EncodeToBytes(&h)
	var f []rlp.RawValue
	rlp.DecodeBytes(enc, &f)
	sum := 0
	fmt.Printf("%2s %-26s %8s %8s\n", "#", "trường", "nội dung", "mã hóa")
	for i, r := range f {
		c, _, _ := rlp.SplitString(r)
		fmt.Printf("%2d %-26s %8d %8d\n", i+1, ten[i], len(c), len(r))
		sum += len(r)
	}
	fmt.Println("tổng các trường", sum, "; tiền tố danh sách", len(enc)-sum, "; header", len(enc), "byte")
	txs := 0
	mn, mx := 1<<30, 0
	for _, tx := range body.Transactions {
		b, _ := tx.MarshalBinary()
		txs += len(b)
		mn, mx = min(mn, len(b)), max(mx, len(b))
	}
	w, _ := rlp.EncodeToBytes(body.Withdrawals)
	w0, _ := rlp.EncodeToBytes(body.Withdrawals[0])
	blk := types.NewBlockWithHeader(&h).WithBody(types.Body{Transactions: body.Transactions, Withdrawals: body.Withdrawals})
	be, _ := rlp.EncodeToBytes(blk)
	fmt.Println("giao dịch:", len(body.Transactions), "tổng", txs, "byte; nhỏ nhất", mn, "lớn nhất", mx, "trung bình", txs/len(body.Transactions))
	fmt.Println("lệnh rút:", len(body.Withdrawals), "danh sách RLP", len(w), "byte; một lệnh", len(w0), "byte")
	fmt.Println("cả khối RLP:", len(be), "byte; hash khớp:", blk.Hash() == h.Hash())
}
