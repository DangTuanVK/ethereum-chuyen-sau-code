// Thực thi không cần trạng thái: Geth tạo bằng chứng thực thi (execution witness) cho một khối,
// và một bên khác chạy lại khối chỉ với bằng chứng này, không có cơ sở dữ liệu trạng thái.
package main

import (
	"context"
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/beacon"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/stateless"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
)

var ctx = context.Background()

// account là địa chỉ của tài khoản thứ i trong trạng thái ban đầu.
func account(i int) common.Address {
	return common.BytesToAddress(crypto.Keccak256(big.NewInt(int64(i)).Bytes())[:20])
}

type size struct{ headers, codes, nodes, nodeBytes, codeBytes, rlp int }

func measure(w *stateless.Witness) (s size) {
	s.headers, s.codes, s.nodes = len(w.Headers), len(w.Codes), len(w.State)
	for n := range w.State {
		s.nodeBytes += len(n)
	}
	for c := range w.Codes {
		s.codeBytes += len(c)
	}
	s.rlp = len(mang.Must(rlp.EncodeToBytes(w)))
	return
}

// run dựng chuỗi có n tài khoản, khối cuối có k lệnh chuyển ETH và k lệnh chuyển token,
// tạo bằng chứng và chạy lại khối không cần trạng thái.
func run(n, k int, tamper bool) {
	g := core.DeveloperGenesisBlock(60_000_000, nil)
	conf := *g.Config
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	g.Config = &conf
	eth := new(big.Int).Mul(big.NewInt(1000), big.NewInt(params.Ether))
	g.Alloc[mang.Alice] = types.Account{Balance: eth}
	for i := 0; i < n; i++ {
		g.Alloc[account(i)] = types.Account{Balance: big.NewInt(1)}
	}
	tk := hopdong.NewToken()
	token := crypto.CreateAddress(mang.Alice, 0)
	nonce := uint64(0)
	add := func(b *core.BlockGen, to *common.Address, v *big.Int, data []byte, gas uint64) {
		b.AddTx(mang.Must(types.SignNewTx(mang.AliceKey, types.LatestSignerForChainID(conf.ChainID), &types.DynamicFeeTx{
			ChainID: conf.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: gas, To: to, Value: v, Data: data})))
		nonce++
	}
	engine := beacon.New(ethash.NewFaker())
	_, blocks, _ := core.GenerateChainWithGenesis(g, engine, 2, func(i int, b *core.BlockGen) {
		b.SetParentBeaconRoot(common.HexToHash("0xbeac"))
		if i == 0 {
			add(b, nil, nil, append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1e9))...), 2_000_000)
			return
		}
		for j := 0; j < k; j++ {
			to := account((j * 7919) % n)
			add(b, &to, big.NewInt(1e15), nil, 21_000)
			add(b, &token, nil, tk.PackTransfer(account((j*104729+1)%n), big.NewInt(5)), 100_000)
		}
	})
	bc := mang.Must(core.NewBlockChain(rawdb.NewMemoryDatabase(), g, engine, core.DefaultConfig()))
	defer bc.Stop()
	mang.Must(bc.InsertChain(blocks[:1]))
	block := blocks[1]
	parent := bc.GetHeader(block.ParentHash(), block.NumberU64()-1)
	res := mang.Must(bc.ProcessBlock(ctx, parent.Root, block, core.ExecuteConfig{MakeWitness: true}))
	w := res.Witness()
	s := measure(w)
	fmt.Printf("%7d tài khoản, %3d giao dịch, khối %6d byte: bằng chứng %3d header, %d mã (%d byte), %5d nút cây (%7d byte), RLP %7d byte\n",
		n, len(block.Transactions()), block.Size(), s.headers, s.codes, s.codeBytes, s.nodes, s.nodeBytes, s.rlp)

	// Bên kiểm tra nhận khối đã xóa hai gốc, cùng bằng chứng đã mã hóa và giải mã lại.
	hdr := types.CopyHeader(block.Header())
	hdr.Root, hdr.ReceiptHash = common.Hash{}, common.Hash{}
	stripped := types.NewBlockWithHeader(hdr).WithBody(*block.Body())
	var w2 stateless.Witness
	mang.Must(0, rlp.DecodeBytes(mang.Must(rlp.EncodeToBytes(w)), &w2))
	root, receipts, err := core.ExecuteStateless(ctx, &conf, vm.Config{}, stripped, &w2)
	fmt.Printf("    chạy lại không cần trạng thái: lỗi %v; gốc trạng thái trùng %v, gốc biên nhận trùng %v\n", err, root == block.Root(), receipts == block.ReceiptHash())
	if !tamper {
		return
	}
	// Bỏ lần lượt từng nút cây khỏi bằng chứng, đếm số lần chạy lại thất bại.
	enc := mang.Must(rlp.EncodeToBytes(w))
	load := func() *stateless.Witness {
		var x stateless.Witness
		mang.Must(0, rlp.DecodeBytes(enc, &x))
		return &x
	}
	keys := slices.Sorted(maps.Keys(w2.State)) // thứ tự cố định để kết quả lặp lại được
	fail, wrong, kinds := 0, 0, map[string]int{}
	for _, x := range keys {
		w3 := load()
		delete(w3.State, x)
		r, _, err := core.ExecuteStateless(ctx, &conf, vm.Config{}, stripped, w3)
		switch {
		case err != nil:
			fail++
			kinds[strings.SplitN(err.Error(), " (", 2)[0]]++
		case r != block.Root():
			wrong++
		}
	}
	fmt.Printf("    bỏ từng nút trong %d nút: %d lần chạy lỗi, %d lần ra gốc sai, %d lần không ảnh hưởng\n", len(w2.State), fail, wrong, len(w2.State)-fail-wrong)
	for _, e := range slices.Sorted(maps.Keys(kinds)) {
		fmt.Printf("      %2d lần: %.100s\n", kinds[e], e)
	}
	// Bỏ mã của hợp đồng token.
	tcode := string(mang.Must(bc.StateAt(parent.Root, parent.Number, parent.Time)).GetCode(token))
	w4 := load()
	delete(w4.Codes, tcode)
	_, _, err = core.ExecuteStateless(ctx, &conf, vm.Config{}, stripped, w4)
	fmt.Printf("    bỏ mã của hợp đồng token (%d byte): lỗi %.110v\n", len(tcode), err)
	// Thêm một nút không thuộc cây nào.
	w5 := load()
	w5.State[string(crypto.Keccak256([]byte("nút giả")))] = struct{}{}
	r5, _, err := core.ExecuteStateless(ctx, &conf, vm.Config{}, stripped, w5)
	fmt.Printf("    thêm một nút thừa: lỗi %v, gốc trùng %v\n", err, r5 == block.Root())
}

func main() {
	run(1000, 20, true)
	for _, n := range []int{1000, 10000, 100000} {
		run(n, 50, false)
	}
	for _, k := range []int{10, 100, 200} {
		run(100000, k, false)
	}
}
