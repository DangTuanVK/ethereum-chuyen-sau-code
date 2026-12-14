// Đo tác dụng của bộ lọc Bloom trong header trên 1000 khối liên tiếp của mạng chính:
// số khối mà bộ lọc cho qua so với số khối thật sự có sự kiện.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"math/bits"
	"os"
	"sort"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

const token = "0x57e114B691Db790C35207b2e685D4A43181e6061"

const (
	last  = 26618941
	count = 1000
)

func main() {
	ctx := context.Background()
	url := "https://ethereum-rpc.publicnode.com"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	c := mang.Must(rpc.Dial(url))
	ec := mang.Must(ethclient.Dial("https://eth.drpc.org")) // eth_getLogs trên khối cũ
	// Header được lưu lại sau lần tải đầu, vì nút công khai giới hạn tần suất.
	const cache = "ch06/ket-qua/du-lieu/header-1000.json"
	var heads []*types.Header
	if data, err := os.ReadFile(cache); err == nil {
		mang.Must(0, json.Unmarshal(data, &heads))
	} else {
		heads = make([]*types.Header, count)
		for i := 0; i < count; i += 25 {
			batch := make([]rpc.BatchElem, 25)
			for k := range batch {
				heads[i+k] = new(types.Header)
				batch[k] = rpc.BatchElem{Method: "eth_getBlockByNumber", Args: []any{fmt.Sprintf("0x%x", last-count+1+i+k), false}, Result: heads[i+k]}
			}
			mang.Must(0, c.BatchCallContext(ctx, batch))
			for _, b := range batch {
				mang.Must(0, b.Error)
			}
			time.Sleep(1500 * time.Millisecond)
		}
		mang.Must(0, os.WriteFile(cache, mang.Must(json.Marshal(heads)), 0o644))
	}
	first := last - count + 1
	fmt.Printf("khối %d tới %d: %d header, %d byte Bloom\n", first, last, count, count*types.BloomByteLength)

	// Số bit 1 và xác suất báo nhầm lý thuyết (tỷ lệ bit 1)^3 của từng khối.
	var ones []int
	var gas, fp float64
	for _, h := range heads {
		n := 0
		for _, b := range h.Bloom {
			n += bits.OnesCount8(b)
		}
		ones = append(ones, n)
		r := float64(n) / 2048
		fp += r * r * r
		gas += float64(h.GasUsed)
	}
	sort.Ints(ones)
	over := sort.SearchInts(ones, 1639) // 80% của 2048 bit
	fmt.Printf("gas trung bình mỗi khối: %.1f triệu\n", gas/count/1e6)
	fmt.Printf("số bit 1: nhỏ nhất %d, trung vị %d, lớn nhất %d; %d khối có trên 80%% bit 1\n", ones[0], ones[count/2], ones[count-1], count-over)
	fmt.Printf("xác suất báo nhầm trung bình của một phần tử: %.1f%%\n", fp/count*100)

	transfer := common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	tests := []struct {
		name   string
		addr   []common.Address
		topics [][]common.Hash
	}{
		{"token của Chương 1 (địa chỉ)", []common.Address{common.HexToAddress(token)}, nil},
		{"token của Chương 1 + Transfer", []common.Address{common.HexToAddress(token)}, [][]common.Hash{{transfer}}},
		{"Transfer tới Alice (3 phần tử)", []common.Address{common.HexToAddress(token)}, [][]common.Hash{{transfer}, {}, {common.BytesToHash(mang.Alice[:])}}},
		{"địa chỉ của Alice (không phát sự kiện)", []common.Address{mang.Alice}, nil},
	}
	for _, t := range tests {
		pass := 0
		for _, h := range heads {
			ok := true
			for _, a := range t.addr {
				ok = ok && types.BloomLookup(h.Bloom, a)
			}
			for _, sub := range t.topics {
				for _, tp := range sub {
					ok = ok && types.BloomLookup(h.Bloom, tp)
				}
			}
			if ok {
				pass++
			}
		}
		var logs []types.Log
		for from := first; from <= last; from += 100 { // nút công khai giới hạn độ dài đoạn
			time.Sleep(300 * time.Millisecond)
			logs = append(logs, mang.Must(ec.FilterLogs(ctx, ethereum.FilterQuery{FromBlock: big.NewInt(int64(from)), ToBlock: big.NewInt(int64(from + 99)), Addresses: t.addr, Topics: t.topics}))...)
		}
		real := map[uint64]bool{}
		for _, l := range logs {
			real[l.BlockNumber] = true
		}
		fmt.Printf("%-38s qua %4d khối, có thật %4d khối (%4d sự kiện), nhầm %4d\n", t.name, pass, len(real), len(logs), pass-len(real))
	}
}
