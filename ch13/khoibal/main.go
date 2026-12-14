// Dựng một khối Amsterdam nhỏ, xem header mới và danh sách truy cập cấp khối, sau đó sửa danh sách để thấy khối bị từ chối.
package main

import (
	"fmt"
	"math/big"
	"slices"

	"ethbook/ch13/nhanh"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/beacon"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/types/bal"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
)

func main() {
	g := nhanh.Genesis(true, 60_000_000, nil)
	engine := beacon.New(ethash.NewFaker())
	signer := types.LatestSigner(g.Config)
	token := hopdong.NewToken()
	addr := crypto.CreateAddress(mang.Alice, 0)
	fee := big.NewInt(2 * params.GWei)
	tx := func(nonce uint64, to *common.Address, value int64, data []byte) *types.Transaction {
		return types.MustSignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{ChainID: g.Config.ChainID, Nonce: nonce, To: to,
			Value: big.NewInt(value), Data: data, Gas: 5_000_000, GasFeeCap: fee, GasTipCap: common.Big1})
	}
	_, blocks, _ := core.GenerateChainWithGenesis(g, engine, 2, func(i int, b *core.BlockGen) {
		b.SetCoinbase(common.HexToAddress("0xfee0000000000000000000000000000000000000"))
		if i == 0 {
			b.AddTx(tx(0, nil, 0, append(common.FromHex(hopdong.TokenMetaData.Bin), token.PackConstructor(big.NewInt(1000))...)))
			return
		}
		b.AddTx(tx(1, &addr, 0, token.PackTransfer(mang.Carol, big.NewInt(30))))
		b.AddTx(tx(2, &addr, 0, token.PackTransfer(mang.Bob, big.NewInt(20))))
		b.AddTx(tx(3, &mang.Bob, 7, nil))
	})
	b := blocks[1]
	h := b.Header()
	enc := mang.Must(rlp.EncodeToBytes(h))
	var fields []rlp.RawValue
	mang.Must(0, rlp.DecodeBytes(enc, &fields))
	fmt.Println("header:", len(fields), "trường,", len(enc), "byte; slot", *h.SlotNumber, "; gas đã dùng", h.GasUsed)
	fmt.Println("hash danh sách trong header", *h.BlockAccessListHash)

	list := b.AccessList()
	raw := mang.Must(rlp.EncodeToBytes(list))
	fmt.Println("danh sách:", len(*list), "tài khoản,", len(raw), "byte RLP; keccak khớp:", crypto.Keccak256Hash(raw) == *h.BlockAccessListHash)
	names := map[common.Address]string{mang.Alice: "Alice", mang.Bob: "Bob", addr: "Token", h.Coinbase: "người nhận phí",
		params.BeaconRootsAddress: "BeaconRoots", params.HistoryStorageAddress: "HistoryStorage", params.WithdrawalQueueAddress: "WithdrawalQueue",
		params.ConsolidationQueueAddress: "ConsolidationQueue", params.BuilderDepositAddress: "BuilderDeposit", params.BuilderExitAddress: "BuilderExit"}
	for _, a := range *list {
		fmt.Printf("%s %s\n", a.Address.Hex(), names[a.Address])
		for _, s := range a.StorageChanges {
			fmt.Printf("    ghi slot %s:", short(s.Slot.Hex()))
			for _, c := range s.SlotChanges {
				fmt.Printf(" [%d] -> %s", c.BlockAccessIndex, short(c.PostValue.Hex()))
			}
			fmt.Println()
		}
		for _, s := range a.StorageReads {
			fmt.Printf("    chỉ đọc slot %s\n", short(s.Hex()))
		}
		for _, c := range a.BalanceChanges {
			fmt.Printf("    số dư [%d] -> %s\n", c.BlockAccessIndex, c.PostBalance.Dec())
		}
		for _, c := range a.NonceChanges {
			fmt.Printf("    nonce [%d] -> %d\n", c.BlockAccessIndex, c.PostNonce)
		}
	}

	insert := func(name string, mutate func() *types.Block) {
		bc := mang.Must(core.NewBlockChain(rawdb.NewMemoryDatabase(), g, engine, nil))
		defer bc.Stop()
		mang.Must(bc.InsertChain(blocks[:1]))
		_, err := bc.InsertChain([]*types.Block{mutate()})
		fmt.Printf("%s: %v\n", name, err)
	}
	insert("khối nguyên vẹn", func() *types.Block { return b })
	insert("sửa danh sách, giữ header", func() *types.Block {
		c := list.Copy()
		*c = (*c)[1:]
		return types.NewBlockWithHeader(h).WithBody(*b.Body()).WithAccessListUnsafe(c)
	})
	insert("bỏ một tài khoản, cập nhật header", func() *types.Block {
		c := list.Copy()
		*c = slices.DeleteFunc(*c, func(a bal.AccountAccess) bool {
			return a.Address == mang.Carol || a.Address == params.BuilderExitAddress
		})
		h2 := types.CopyHeader(h)
		hash := c.Hash()
		h2.BlockAccessListHash = &hash
		return types.NewBlockWithHeader(h2).WithBody(*b.Body()).WithAccessListUnsafe(c)
	})
}

func short(s string) string {
	if len(s) > 14 {
		return s[:10] + "..."
	}
	return s
}
