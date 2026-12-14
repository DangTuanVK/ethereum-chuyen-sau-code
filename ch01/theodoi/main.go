// Theo dõi một giao dịch chuyển token từ khối mới nhất tới khi được chốt.
// Dùng: theodoi <URL RPC> [hash giao dịch]
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

const genesisTime = 1606824023 // thời điểm slot 0 của beacon chain

var transferSelector = []byte{0xa9, 0x05, 0x9c, 0xbb} // transfer(address,uint256)

func at(t uint64) string { return time.Unix(int64(t), 0).UTC().Format("15:04:05") }

// pick chọn giao dịch loại 2 đầu tiên gọi hàm transfer thành công trong khối.
func pick(ctx context.Context, c *ethclient.Client, b *types.Block) *types.Transaction {
	for _, tx := range b.Transactions() {
		d := tx.Data()
		if tx.Type() == types.DynamicFeeTxType && len(d) == 68 && string(d[:4]) == string(transferSelector) {
			if r, err := c.TransactionReceipt(ctx, tx.Hash()); err == nil && r.Status == 1 && len(r.Logs) == 1 {
				return tx
			}
		}
	}
	return nil
}

func main() {
	ctx := context.Background()
	c, err := ethclient.Dial(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var hash common.Hash
	if len(os.Args) > 2 {
		hash = common.HexToHash(os.Args[2])
	} else {
		b, err := c.BlockByNumber(ctx, nil)
		if err != nil {
			log.Fatal(err)
		}
		tx := pick(ctx, c, b)
		if tx == nil {
			log.Fatal("khối mới nhất không có giao dịch phù hợp, hãy chạy lại")
		}
		hash = tx.Hash()
	}
	tx, _, err := c.TransactionByHash(ctx, hash)
	if err != nil {
		log.Fatal(err)
	}
	r, err := c.TransactionReceipt(ctx, hash)
	if err != nil {
		log.Fatal(err)
	}
	h, err := c.HeaderByHash(ctx, r.BlockHash)
	if err != nil {
		log.Fatal(err)
	}
	from, _ := types.Sender(types.LatestSignerForChainID(tx.ChainId()), tx)
	slot := (h.Time - genesisTime) / 12
	fmt.Println("giao dịch  ", hash)
	fmt.Println("loại/nonce ", tx.Type(), tx.Nonce())
	fmt.Println("từ         ", from)
	fmt.Println("hợp đồng   ", tx.To())
	fmt.Println("người nhận ", common.BytesToAddress(tx.Data()[4:36]))
	fmt.Println("lượng token", new(big.Int).SetBytes(tx.Data()[36:68]))
	fmt.Println("gas        ", "giới hạn", tx.Gas(), "đã dùng", r.GasUsed)
	fmt.Println("giá (wei)  ", "base fee", h.BaseFee, "thực trả", r.EffectiveGasPrice)
	fmt.Println("khối       ", h.Number, "vị trí", r.TransactionIndex, "lúc", at(h.Time))
	fmt.Println("hash khối  ", h.Hash())
	fmt.Println("slot/epoch ", slot, slot/32, "vị trí trong epoch", slot%32)

	tags := []struct {
		name string
		num  rpc.BlockNumber
		done bool
	}{{name: "safe", num: rpc.SafeBlockNumber}, {name: "finalized", num: rpc.FinalizedBlockNumber}}
	for left := len(tags); left > 0; {
		for i := range tags {
			if tags[i].done {
				continue
			}
			m, err := c.HeaderByNumber(ctx, big.NewInt(int64(tags[i].num)))
			if err != nil || m.Number.Cmp(h.Number) < 0 {
				continue
			}
			canon, err := c.HeaderByNumber(ctx, h.Number)
			if err != nil {
				continue
			}
			now := uint64(time.Now().Unix())
			fmt.Printf("%-10s  lúc %s (sau %d giây), mốc ở khối %v, vẫn cùng hash: %v\n",
				tags[i].name, at(now), now-h.Time, m.Number, canon.Hash() == h.Hash())
			tags[i].done = true
			left--
		}
		if left > 0 {
			time.Sleep(6 * time.Second)
		}
	}
}
