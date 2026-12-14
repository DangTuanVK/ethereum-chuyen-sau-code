// Cùng một chuỗi giao dịch, thực thi theo quy tắc Osaka và quy tắc Amsterdam.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/ch13/nhanh"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/triedb"
)

type row struct{ used, exec, state uint64 }

func main() {
	token := hopdong.NewToken()
	deploy := append(common.FromHex(hopdong.TokenMetaData.Bin), token.PackConstructor(big.NewInt(1_000_000))...)
	tokenAddr := crypto.CreateAddress(mang.Alice, 0)
	newA, holder := common.HexToAddress("0xa100000000000000000000000000000000000001"), mang.Carol
	one := big.NewInt(1)
	steps := []struct {
		name  string
		to    *common.Address
		value *big.Int
		data  []byte
	}{
		{"triển khai Token", nil, nil, deploy},
		{"chuyển ETH tới Bob (đã có)", &mang.Bob, one, nil},
		{"chuyển ETH tới tài khoản mới", &newA, one, nil},
		{"chuyển lại tới tài khoản đó", &newA, one, nil},
		{"token: người nhận mới", &tokenAddr, nil, token.PackTransfer(holder, big.NewInt(10))},
		{"token: người nhận đã có", &tokenAddr, nil, token.PackTransfer(holder, big.NewInt(10))},
		{"token: chuyển hết, xóa slot", &tokenAddr, nil, token.PackTransfer(mang.Bob, big.NewInt(999_980))},
		{"approve: slot mới", &tokenAddr, nil, token.PackApprove(mang.Bob, big.NewInt(5))},
		{"approve: về 0", &tokenAddr, nil, token.PackApprove(mang.Bob, new(big.Int))},
	}
	var res [2][]row
	var codeLen int
	for k, amsterdam := range []bool{false, true} {
		g := nhanh.Genesis(amsterdam, 60_000_000, nil)
		db := rawdb.NewMemoryDatabase()
		tdb := triedb.NewDatabase(db, nil)
		head := mang.Must(g.Commit(db, tdb, nil))
		st := mang.Must(state.New(head.Root(), state.NewDatabase(tdb, nil)))
		h := head.Header()
		h.Number = big.NewInt(1)
		h.BaseFee = big.NewInt(params.GWei)
		evm := vm.NewEVM(vm.BlockContext{CanTransfer: core.CanTransfer, Transfer: core.Transfer, GetHash: func(uint64) common.Hash { return common.Hash{} },
			GasLimit: h.GasLimit, BlockNumber: h.Number, Time: h.Time, Difficulty: new(big.Int), BaseFee: h.BaseFee, BlobBaseFee: one, Random: new(common.Hash), CostPerStateByte: params.CostPerStateByte}, st, g.Config, vm.Config{})
		signer := types.MakeSigner(g.Config, h.Number, h.Time)
		for i, s := range steps {
			tx := types.MustSignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{ChainID: g.Config.ChainID, Nonce: uint64(i), To: s.to, Value: s.value,
				Data: s.data, Gas: 10_000_000, GasFeeCap: big.NewInt(2 * params.GWei), GasTipCap: one})
			msg := mang.Must(core.TransactionToMessage(tx, signer, h.BaseFee))
			st.SetTxContext(tx.Hash(), i, uint32(i+1))
			gp := core.NewGasPool(h.GasLimit)
			r, _, err := core.ApplyTransactionWithEVM(context.Background(), msg, gp, st, h.Number, common.Hash{}, h.Time, tx, evm)
			mang.Must(0, err)
			if r.Status != 1 {
				panic(s.name)
			}
			res[k] = append(res[k], row{r.GasUsed, gp.CumulativeExecution(), gp.CumulativeState()})
			if i == 0 {
				codeLen = st.GetCodeSize(tokenAddr)
			}
			if i == 2 {
				fmt.Printf("%v: chuyển ETH phát ra %d sự kiện\n", map[bool]string{false: "Osaka", true: "Amsterdam"}[amsterdam], len(r.Logs))
				for _, l := range r.Logs {
					fmt.Println("  địa chỉ", l.Address, "chủ đề", l.Topics, "dữ liệu", common.Bytes2Hex(l.Data))
				}
			}
		}
		// Giới hạn cố định 21000 cho một lần chuyển tới tài khoản chưa có.
		fresh := common.HexToAddress("0xa200000000000000000000000000000000000001")
		tx := types.MustSignNewTx(mang.BobKey, signer, &types.DynamicFeeTx{ChainID: g.Config.ChainID, To: &fresh, Value: one,
			Gas: 21000, GasFeeCap: big.NewInt(2 * params.GWei), GasTipCap: one})
		st.SetTxContext(tx.Hash(), len(steps), uint32(len(steps)+1))
		r, _, err := core.ApplyTransactionWithEVM(context.Background(), mang.Must(core.TransactionToMessage(tx, signer, h.BaseFee)),
			core.NewGasPool(h.GasLimit), st, h.Number, common.Hash{}, h.Time, tx, evm)
		mang.Must(0, err)
		fmt.Printf("  giới hạn 21000 tới tài khoản mới: trạng thái %d, gas %d, số dư người nhận %v\n", r.Status, r.GasUsed, st.GetBalance(fresh))
	}
	fmt.Printf("%-30s %9s | %9s %9s %9s %6s\n", "giao dịch", "Osaka", "Amsterdam", "thực thi", "trạng thái", "byte")
	for i, s := range steps {
		o, a := res[0][i], res[1][i]
		fmt.Printf("%-30s %9d | %9d %9d %9d %6.1f\n", s.name, o.used, a.used, a.exec, a.state, float64(a.state)/1530)
	}
	fmt.Println("dữ liệu giao dịch triển khai:", len(deploy), "byte; mã khi chạy:", codeLen, "byte")
}
