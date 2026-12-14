// Package dulieu đọc dữ liệu khối thật đã lưu từ RPC công khai.
package dulieu

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/holiman/uint256"
)

// Load đọc trường "result" của một phản hồi JSON-RPC đã nén.
func Load(name string, v any) {
	f := mang.Must(os.Open("ch06/ket-qua/du-lieu/" + name + ".json.gz"))
	defer f.Close()
	var r struct{ Result json.RawMessage }
	mang.Must(0, json.NewDecoder(mang.Must(gzip.NewReader(f))).Decode(&r))
	mang.Must(0, json.Unmarshal(r.Result, v))
}

// Body là phần thân của khối trong JSON.
type Body struct {
	Transactions []*types.Transaction
	Withdrawals  types.Withdrawals
}

type account struct {
	Balance *hexutil.Big
	Nonce   uint64
	Code    hexutil.Bytes
	Storage map[common.Hash]common.Hash
}

// PreState ghép trạng thái trước của từng giao dịch: giá trị gặp đầu tiên là giá trị trước khối.
func PreState() *state.StateDB {
	var txs []struct{ Result map[common.Address]account }
	Load("trang-thai-truoc-26618941", &txs)
	st := mang.Must(state.New(types.EmptyRootHash, state.NewDatabaseForTesting()))
	seen, slots := map[common.Address]bool{}, map[string]bool{}
	n := 0
	for _, t := range txs {
		for a, acc := range t.Result {
			if !seen[a] {
				seen[a] = true
				st.SetNonce(a, acc.Nonce, tracing.NonceChangeUnspecified)
				st.SetBalance(a, uint256.MustFromBig(acc.Balance.ToInt()), tracing.BalanceChangeUnspecified)
				if len(acc.Code) > 0 {
					st.SetCode(a, acc.Code, tracing.CodeChangeUnspecified)
				}
			}
			for k, v := range acc.Storage {
				if id := a.Hex() + k.Hex(); !slots[id] {
					slots[id] = true
					n++
					st.SetState(a, k, v)
				}
			}
		}
	}
	fmt.Println("trạng thái trước:", len(seen), "tài khoản,", n, "slot")
	return st
}
