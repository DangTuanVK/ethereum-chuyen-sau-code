// Đo thời gian xử lý khối tuần tự và song song bằng danh sách truy cập cấp khối.
package main

import (
	"context"
	"fmt"
	"math/big"
	"runtime"
	"time"

	"ethbook/ch13/nhanh"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/beacon"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
)

// Mã đọc slot có khóa là từ đầu của dữ liệu, băm lặp n lần (từ thứ hai) trên giá trị đó, sau đó ghi kết quả vào slot cũ.
// Đầu ra của giao dịch trước là đầu vào của giao dịch sau khi hai giao dịch dùng chung khóa.
var code = common.FromHex("0x5f35545f52" + // MSTORE(0, SLOAD(calldata[0]))
	"602035" + // n
	"5b60205f205f526001900380600857" + // lặp: mem[0] = keccak(mem[0..32]); n--
	"505f515f355500") // SSTORE(khóa, mem[0])

func main() {
	const txs = 64
	target := common.HexToAddress("0xc0de")
	keys := make([][]byte, txs)
	extra := types.GenesisAlloc{target: {Nonce: 1, Code: code, Balance: new(big.Int), Storage: map[common.Hash]common.Hash{}}}
	for i := range keys {
		keys[i] = crypto.Keccak256([]byte{byte(i)})
		extra[target].Storage[common.BigToHash(big.NewInt(int64(i)))] = common.BigToHash(big.NewInt(int64(i + 1))) // giá trị đầu khác nhau
		k := mang.Must(crypto.ToECDSA(keys[i]))
		extra[crypto.PubkeyToAddress(k.PublicKey)] = types.Account{Balance: big.NewInt(params.Ether)}
	}
	g := nhanh.Genesis(true, 60_000_000, extra)
	engine := beacon.New(ethash.NewFaker())
	signer := types.LatestSigner(g.Config)
	for _, shared := range []bool{false, true} {
		_, blocks, rec := core.GenerateChainWithGenesis(g, engine, 1, func(_ int, b *core.BlockGen) {
			for i := range keys {
				slot := big.NewInt(int64(i))
				if shared {
					slot = new(big.Int)
				}
				data := append(common.BigToHash(slot).Bytes(), common.BigToHash(big.NewInt(8000)).Bytes()...)
				b.AddTx(types.MustSignNewTx(mang.Must(crypto.ToECDSA(keys[i])), signer, &types.DynamicFeeTx{ChainID: g.Config.ChainID, To: &target, Data: data,
					Gas: 900_000, GasFeeCap: big.NewInt(2 * params.GWei), GasTipCap: common.Big1}))
			}
		})
		block := blocks[0]
		for _, r := range rec[0] {
			if r.Status != 1 {
				panic("giao dịch thất bại")
			}
		}
		fmt.Printf("%d giao dịch, %s, %d gas, mỗi giao dịch %d gas\n", txs, map[bool]string{false: "mỗi giao dịch một slot", true: "chung một slot, nối tiếp nhau"}[shared], block.GasUsed(), rec[0][0].GasUsed)
		bc := mang.Must(core.NewBlockChain(rawdb.NewMemoryDatabase(), g, engine, nil))
		var base time.Duration
		for _, v := range []struct {
			name  string
			seq   bool
			procs int
		}{{"tuần tự", true, 16}, {"song song, 1 luồng", false, 1}, {"song song, 2 luồng", false, 2}, {"song song, 4 luồng", false, 4}, {"song song, 8 luồng", false, 8}, {"song song, 16 luồng", false, 16}} {
			runtime.GOMAXPROCS(v.procs)
			best := time.Hour
			for i := 0; i < 30; i++ {
				st := mang.Must(bc.State())
				t := time.Now()
				res := mang.Must(core.NewStateProcessor(bc).Process(context.Background(), block, st, nil, nil, vm.Config{DisableParallelExecution: v.seq}, nil, nil))
				root := st.IntermediateRoot(g.Config.Rules(block.Number(), true, block.Time()))
				best = min(best, time.Since(t))
				if root != block.Root() || res.GasUsed != block.GasUsed() {
					panic("kết quả khác")
				}
			}
			if v.seq {
				base = best
			}
			fmt.Printf("  %-20s %7.2f ms  %5.2f lần\n", v.name, float64(best.Microseconds())/1000, float64(base)/float64(best))
		}
		bc.Stop()
	}
}
