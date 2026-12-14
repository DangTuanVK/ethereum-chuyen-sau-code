// Tính lại các gốc cây trong header của một khối thật.
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/ethereum/go-ethereum/trie"
)

func main() {
	c, err := ethclient.Dial(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	num, _ := strconv.ParseInt(os.Args[2], 10, 64)
	ctx := context.Background()
	b, err := c.BlockByNumber(ctx, big.NewInt(num))
	if err != nil {
		log.Fatal(err)
	}
	rs, err := c.BlockReceipts(ctx, rpc.BlockNumberOrHashWithNumber(rpc.BlockNumber(num)))
	if err != nil {
		log.Fatal(err)
	}
	nodes, size := 0, 0
	count := trie.NewStackTrie(func(path []byte, _ common.Hash, blob []byte) { nodes++; size += len(blob) })
	txRoot := types.DeriveSha(b.Transactions(), count)
	fmt.Printf("khối %d: %d giao dịch, %d withdrawals\n", num, len(b.Transactions()), len(b.Withdrawals()))
	fmt.Printf("gốc giao dịch  %x khớp %v (%d nút được băm, %d byte)\n", txRoot, txRoot == b.TxHash(), nodes, size)
	r := types.DeriveSha(types.Receipts(rs), trie.NewStackTrie(nil))
	fmt.Printf("gốc biên nhận  %x khớp %v\n", r, r == b.ReceiptHash())
	w := types.DeriveSha(b.Withdrawals(), trie.NewStackTrie(nil))
	fmt.Printf("gốc withdrawals %x khớp %v\n", w, w == *b.Header().WithdrawalsHash)
}
