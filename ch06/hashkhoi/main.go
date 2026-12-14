// Tính lại hash khối và các cam kết trong header của hai khối thật.
package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"math/bits"

	"ethbook/ch06/dulieu"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
)

// fields trả về các trường của header theo thứ tự mã hóa; số trường tùy thời kỳ.
func fields(h *types.Header) []any {
	f := []any{h.ParentHash, h.UncleHash, h.Coinbase, h.Root, h.TxHash, h.ReceiptHash, h.Bloom, h.Difficulty,
		h.Number, h.GasLimit, h.GasUsed, h.Time, h.Extra, h.MixDigest, h.Nonce}
	if h.BaseFee != nil {
		f = append(f, h.BaseFee)
	}
	if h.WithdrawalsHash != nil {
		f = append(f, *h.WithdrawalsHash)
	}
	if h.BlobGasUsed != nil {
		f = append(f, *h.BlobGasUsed, *h.ExcessBlobGas, *h.ParentBeaconRoot)
	}
	if h.RequestsHash != nil {
		f = append(f, *h.RequestsHash)
	}
	return f
}

func main() {
	for _, n := range []string{"khoi-0", "khoi-26618940", "khoi-26618941"} {
		var h types.Header
		dulieu.Load(n, &h)
		f := fields(&h)
		enc := mang.Must(rlp.EncodeToBytes(f))
		fmt.Printf("%s: %d trường, RLP %d byte, đầu %x, hash %x, khớp thư viện %v\n", n, len(f), len(enc), enc[:8], crypto.Keccak256(enc), crypto.Keccak256Hash(enc) == h.Hash())
		for i, x := range f {
			b := mang.Must(rlp.EncodeToBytes(x))
			if len(b) > 40 {
				fmt.Printf("  %2d %3d byte %x...\n", i+1, len(b), b[:12])
			} else {
				fmt.Printf("  %2d %3d byte %x\n", i+1, len(b), b)
			}
		}
	}
	var h types.Header
	var body dulieu.Body
	var rs types.Receipts
	dulieu.Load("khoi-26618941", &h)
	dulieu.Load("khoi-26618941", &body)
	dulieu.Load("bien-nhan-26618941", &rs)
	st := func() *trie.StackTrie { return trie.NewStackTrie(nil) }
	fmt.Println("gốc giao dịch  ", types.DeriveSha(types.Transactions(body.Transactions), st()), types.DeriveSha(types.Transactions(body.Transactions), st()) == h.TxHash)
	fmt.Println("gốc biên nhận  ", types.DeriveSha(rs, st()), types.DeriveSha(rs, st()) == h.ReceiptHash)
	fmt.Println("gốc withdrawals", types.DeriveSha(body.Withdrawals, st()), types.DeriveSha(body.Withdrawals, st()) == *h.WithdrawalsHash)
	fmt.Printf("sha256 rỗng     %x %v\n", sha256.Sum256(nil), sha256.Sum256(nil) == *h.RequestsHash)
	block := types.NewBlockWithHeader(&h).WithBody(types.Body{Transactions: body.Transactions, Withdrawals: body.Withdrawals})
	fmt.Println("kích thước khối", block.Size(), "byte; giới hạn 8388608")
	fmt.Println("gas đã dùng", h.GasUsed, "giới hạn", h.GasLimit, "base fee", h.BaseFee, "blob gas", *h.BlobGasUsed)

	// Bộ lọc Bloom.
	var logs, failed int
	items := map[string]bool{}
	kinds := map[uint8]int{}
	for _, r := range rs {
		kinds[r.Type]++
		if r.Status == 0 {
			failed++
		}
		for _, l := range r.Logs {
			logs++
			items[string(l.Address[:])] = true
			for _, t := range l.Topics {
				items[string(t[:])] = true
			}
		}
	}
	ones := 0
	for _, b := range h.Bloom {
		ones += bits.OnesCount8(b)
	}
	fmt.Println("Bloom khớp", types.MergeBloom(rs) == h.Bloom, "| giao dịch", len(rs), "thất bại", failed, "loại", kinds, "| sự kiện", logs, "| phần tử khác nhau", len(items), "| bit bật", ones)
	p := float64(ones) / 2048
	fmt.Printf("tỷ lệ bit %.3f, báo nhầm (p^3) %.4f, dự đoán bit theo công thức %.1f\n", p, p*p*p, 2048*(1-math.Pow(1-1.0/2048, float64(3*len(items)))))
	// Đo tỷ lệ báo nhầm với các địa chỉ ngẫu nhiên.
	hit := 0
	for i := 0; i < 200000; i++ {
		a := crypto.Keccak256([]byte(fmt.Sprint("dia chi ", i)))[12:]
		if h.Bloom.Test(a) {
			hit++
		}
	}
	fmt.Printf("đo với 200000 địa chỉ không có trong khối: %.4f\n", float64(hit)/200000)
	// Một phần tử: vị trí ba bit của địa chỉ token.
	tk := rs[0].Logs[0].Address
	k := crypto.Keccak256(tk[:])
	fmt.Printf("địa chỉ %s, Keccak %x..., bit", tk, k[:6])
	for i := 0; i < 6; i += 2 {
		fmt.Print(" ", (uint(k[i])<<8|uint(k[i+1]))&2047)
	}
	fmt.Println()
}
