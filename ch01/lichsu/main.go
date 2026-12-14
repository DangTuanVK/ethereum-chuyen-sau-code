// Số liệu lịch sử của mạng chính: phân bổ ở khối nguyên thủy, mẫu một khối
// mỗi 500000 khối (giới hạn gas, gas dùng, số giao dịch), số dư hợp đồng đặt cọc.
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/params"
)

func eth(w *big.Int) string {
	f := new(big.Float).Quo(new(big.Float).SetInt(w), big.NewFloat(1e18))
	return f.Text('f', 2)
}

func main() {
	ctx := context.Background()
	client, err := ethclient.Dial(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	// 1. Khối nguyên thủy, đọc từ mã nguồn Geth.
	g := core.DefaultGenesisBlock()
	sum, max := new(big.Int), new(big.Int)
	for _, a := range g.Alloc {
		sum.Add(sum, a.Balance)
		if a.Balance.Cmp(max) > 0 {
			max.Set(a.Balance)
		}
	}
	fmt.Printf("khối nguyên thủy: %d tài khoản, tổng %s ETH, lớn nhất %s ETH, gasLimit %d\n",
		len(g.Alloc), eth(sum), eth(max), g.GasLimit)
	fmt.Printf("TTD: %v\n", params.MainnetChainConfig.TerminalTotalDifficulty)

	// 2. Khối mới nhất.
	head, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	n := head.Number.Uint64()
	fmt.Printf("khối mới nhất: %d, %s, gasLimit %d\n", n,
		time.Unix(int64(head.Time), 0).UTC().Format("02/01/2006 15:04:05"), head.GasLimit)

	// 3. Hợp đồng đặt cọc.
	dep := common.HexToAddress("0x00000000219ab540356cBB839Cbe05303d7705Fa")
	bal, err := client.BalanceAt(ctx, dep, head.Number)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("số dư hợp đồng đặt cọc: %s ETH\n", eth(bal))

	// 4. Mẫu theo thời gian: trung bình 20 khối liên tiếp ở mỗi mốc.
	fmt.Println("khối        ngày        gasLimit    gasDùng(tb)  giaoDịch(tb)  baseFee(gwei)")
	for b := uint64(500000); b <= n; b += 500000 {
		var gu, tx uint64
		var h0 = uint64(0)
		var limit uint64
		var t uint64
		var bf *big.Int
		for k := uint64(0); k < 20; k++ {
			blk, err := client.BlockByNumber(ctx, new(big.Int).SetUint64(b+k))
			if err != nil {
				log.Fatal(b+k, ": ", err)
			}
			gu += blk.GasUsed()
			tx += uint64(len(blk.Transactions()))
			if k == 0 {
				limit, t, bf = blk.GasLimit(), blk.Time(), blk.BaseFee()
			}
			h0++
		}
		fee := "-"
		if bf != nil {
			fee = new(big.Float).Quo(new(big.Float).SetInt(bf), big.NewFloat(1e9)).Text('f', 3)
		}
		fmt.Printf("%-10d  %s  %-10d  %-11d  %-12.1f  %s\n", b,
			time.Unix(int64(t), 0).UTC().Format("02/01/2006"), limit, gu/h0, float64(tx)/float64(h0), fee)
	}
}
