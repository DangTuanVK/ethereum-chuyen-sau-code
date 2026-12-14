// Đếm UserOperation trên mạng chính theo phiên bản EntryPoint.
// Dùng: go run ./ch08/vi4337/thongke [khối đầu] [số khối]
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const step = 100 // số khối mỗi truy vấn, theo giới hạn của nút công khai

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	first, count := uint64(26629000), uint64(1000)
	if len(os.Args) > 2 {
		first, count = must(strconv.ParseUint(os.Args[1], 10, 64)), must(strconv.ParseUint(os.Args[2], 10, 64))
	}
	url := os.Getenv("RPC")
	if url == "" {
		url = "https://eth.drpc.org"
	}
	c := must(ethclient.Dial(url))
	names := map[common.Address]string{
		common.HexToAddress("0x5FF137D4b0FDCD49DcA30c7CF57E578a026d2789"): "v0.6",
		common.HexToAddress("0x0000000071727De22E5E9d8BAf0edAc6f37da032"): "v0.7",
		common.HexToAddress("0x4337084D9E255Ff0702461CF8895CE9E3b5Ff108"): "v0.8",
		common.HexToAddress("0x433709009B8330FDa32311DF1C2AFA402eD8D009"): "v0.9",
	}
	var addrs []common.Address
	for a := range names {
		addrs = append(addrs, a)
	}
	topic := crypto.Keccak256Hash([]byte("UserOperationEvent(bytes32,address,address,uint256,bool,uint256,uint256)"))
	type stat struct {
		ops, paid, failed int
		txs               map[common.Hash]int
		senders           map[common.Hash]bool
		gas               uint64
	}
	st := map[string]*stat{}
	for b := first; b < first+count; b += step {
		logs := must(c.FilterLogs(context.Background(), ethereum.FilterQuery{
			FromBlock: new(big.Int).SetUint64(b), ToBlock: new(big.Int).SetUint64(min(b+step, first+count) - 1),
			Addresses: addrs, Topics: [][]common.Hash{{topic}}}))
		for _, l := range logs {
			v := names[l.Address]
			s := st[v]
			if s == nil {
				s = &stat{txs: map[common.Hash]int{}, senders: map[common.Hash]bool{}}
				st[v] = s
			}
			s.ops++
			s.txs[l.TxHash]++
			s.senders[l.Topics[2]] = true
			if l.Topics[3] != (common.Hash{}) { // địa chỉ paymaster
				s.paid++
			}
			if l.Data[63] == 0 { // trường success
				s.failed++
			}
			s.gas += new(big.Int).SetBytes(l.Data[96:128]).Uint64()
		}
	}
	fmt.Printf("khối %d..%d\n", first, first+count-1)
	fmt.Printf("%-5s %6s %6s %8s %7s %10s %6s %10s\n", "bản", "thao", "gói", "tối đa", "ví", "trả hộ", "lỗi", "gas/thao")
	for _, v := range []string{"v0.6", "v0.7", "v0.8", "v0.9"} {
		s := st[v]
		if s == nil {
			fmt.Printf("%-5s %6d\n", v, 0)
			continue
		}
		most := 0
		for _, n := range s.txs {
			most = max(most, n)
		}
		fmt.Printf("%-5s %6d %6d %8d %7d %9.1f%% %6d %10d\n", v, s.ops, len(s.txs), most, len(s.senders), 100*float64(s.paid)/float64(s.ops), s.failed, s.gas/uint64(s.ops))
	}
}
