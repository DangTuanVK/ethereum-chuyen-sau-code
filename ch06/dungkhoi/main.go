// Dựng hai khối bằng Geth, ghi ra tệp để đặc tả Python kiểm tra lại toàn bộ.
package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/beacon"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
)

func main() {
	g := core.DeveloperGenesisBlock(60_000_000, nil)
	conf := *g.Config
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	g.Config = &conf
	eth100 := new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether))
	g.Alloc[mang.Alice] = types.Account{Balance: eth100}
	g.Alloc[mang.Bob] = types.Account{Balance: eth100}
	tk := hopdong.NewToken()
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...)
	token := crypto.CreateAddress(mang.Alice, 0)
	tx := func(b *core.BlockGen, key int, in *types.DynamicFeeTx) {
		in.ChainID, in.GasTipCap, in.GasFeeCap = conf.ChainID, big.NewInt(2e9), big.NewInt(10e9)
		k := mang.AliceKey
		if key == 1 {
			k = mang.BobKey
		}
		b.AddTx(mang.Must(types.SignNewTx(k, types.LatestSignerForChainID(conf.ChainID), in)))
	}
	_, blocks, receipts := core.GenerateChainWithGenesis(g, beacon.New(ethash.NewFaker()), 2, func(i int, b *core.BlockGen) {
		b.SetCoinbase(common.HexToAddress("0xfee0"))
		b.SetParentBeaconRoot(common.HexToHash("0xbeac"))
		if i == 0 {
			tx(b, 0, &types.DynamicFeeTx{Gas: 1_000_000, Data: creation})
			return
		}
		tx(b, 0, &types.DynamicFeeTx{Nonce: 1, Gas: 100_000, To: &token, Data: tk.PackTransfer(mang.Bob, big.NewInt(70))})
		tx(b, 1, &types.DynamicFeeTx{Nonce: 0, Gas: 100_000, To: &token, Data: tk.PackTransfer(mang.Carol, big.NewInt(500))}) // thất bại
		tx(b, 1, &types.DynamicFeeTx{Nonce: 1, Gas: 21_000, To: &mang.Carol, Value: big.NewInt(1e15)})
		b.AddWithdrawal(&types.Withdrawal{Validator: 7, Address: mang.Carol, Amount: 32_000_000})
	})
	out := struct {
		Alloc   types.GenesisAlloc
		Genesis string
		Blocks  []string
		Names   []string
	}{Alloc: g.Alloc, Genesis: common.Bytes2Hex(mang.Must(rlp.EncodeToBytes(g.ToBlock())))}
	for i, b := range blocks {
		out.Blocks = append(out.Blocks, common.Bytes2Hex(mang.Must(rlp.EncodeToBytes(b))))
		fmt.Printf("khối %d: %d byte, hash %s, gas %d/%d, base fee %d, gốc trạng thái %s\n", b.Number(), b.Size(), b.Hash(), b.GasUsed(), b.GasLimit(), b.BaseFee(), b.Root())
		for k, r := range receipts[i] {
			fmt.Printf("  giao dịch %d: trạng thái %d, gas %d, cộng dồn %d, sự kiện %d, biên nhận %d byte\n", k, r.Status, r.GasUsed, r.CumulativeGasUsed, len(r.Logs), len(mang.Must(r.MarshalBinary())))
		}
	}
	mang.Must(0, os.WriteFile("ch06/ket-qua/dungkhoi.json", mang.Must(json.Marshal(out)), 0o644))
}
