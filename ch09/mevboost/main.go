// Đo thị trường dựng khối trên mạng chính: khối nào đi qua relay, trả bao nhiêu, và các
// bên dựng khối trả giá ra sao trong một slot. Dữ liệu lấy từ API công khai của các relay.
// Dùng: go run ./ch09/mevboost [slot đầu] [số slot]
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/rpc"
)

const genesis = 1606824023 // thời điểm của slot 0

var relays = []string{"relay.ultrasound.money", "titanrelay.xyz",
	"bloxroute.regulated.blxrbdn.com", "boost-relay.flashbots.net", "agnostic-relay.net", "aestus.live"}

// trace là một bản ghi giá mà relay công bố.
type trace struct {
	Slot      uint64         `json:"slot,string"`
	Hash      common.Hash    `json:"block_hash"`
	Builder   string         `json:"builder_pubkey"`
	Recipient common.Address `json:"proposer_fee_recipient"`
	Value     string         `json:"value"`
	Ms        int64          `json:"timestamp_ms,string"`
}

type block struct {
	Hash         common.Hash    `json:"hash"`
	Time         hexutil.Uint64 `json:"timestamp"`
	Miner        common.Address `json:"miner"`
	Extra        hexutil.Bytes  `json:"extraData"`
	Transactions []common.Hash  `json:"transactions"`
	last         *struct {
		From  common.Address  `json:"from"`
		To    *common.Address `json:"to"`
		Value *hexutil.Big    `json:"value"`
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func get(url string) ([]trace, error) {
	var err error
	for try := 0; try < 4; try++ {
		time.Sleep(time.Duration(try) * 3 * time.Second)
		var r *http.Response
		if r, err = (&http.Client{Timeout: 40 * time.Second}).Get(url); err != nil {
			continue
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if r.StatusCode != 200 {
			err = fmt.Errorf("%s: %s %.80s", url, r.Status, b)
			continue
		}
		var t []trace
		return t, json.Unmarshal(b, &t)
	}
	return nil, err
}

func eth(wei *big.Int) float64 {
	f, _ := new(big.Rat).SetFrac(wei, big.NewInt(1e18)).Float64()
	return f
}

func wei(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }

func quantile(v []float64, q float64) float64 { return v[int(q*float64(len(v)-1)+0.5)] }

func main() {
	first, count := uint64(15870080), uint64(640)
	if len(os.Args) > 2 {
		first, count = must(strconv.ParseUint(os.Args[1], 10, 64)), must(strconv.ParseUint(os.Args[2], 10, 64))
	}
	last := first + count - 1
	url := os.Getenv("RPC")
	if url == "" {
		url = "https://ethereum-rpc.publicnode.com"
	}
	c := must(rpc.Dial(url))
	ctx := context.Background()

	// Khối thực thi của đoạn slot, tìm khối đầu bằng chia đôi theo thời điểm.
	load := func(n uint64) *block {
		for try := 0; ; try++ {
			var b *block
			err := c.CallContext(ctx, &b, "eth_getBlockByNumber", hexutil.Uint64(n), false)
			if err == nil && b != nil {
				return b
			}
			if try == 15 {
				log.Fatal(n, err)
			}
			time.Sleep(time.Duration(try+1) * time.Second)
		}
	}
	var head hexutil.Uint64
	must(0, c.CallContext(ctx, &head, "eth_blockNumber"))
	lo := uint64(sort.Search(int(head)-26000000, func(i int) bool {
		return uint64(load(26000000+uint64(i)).Time) >= genesis+12*first
	})) + 26000000
	blocks := map[uint64]*block{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)
	for n := lo; n < lo+count; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			b := load(n)
			s := (uint64(b.Time) - genesis) / 12
			if s > last {
				return
			}
			if k := len(b.Transactions); k > 0 {
				for try := 0; b.last == nil && try < 12; try++ {
					time.Sleep(time.Duration(try) * time.Second)
					c.CallContext(ctx, &b.last, "eth_getTransactionByHash", b.Transactions[k-1])
				}
			}
			mu.Lock()
			blocks[s] = b
			mu.Unlock()
		}()
	}
	wg.Wait()

	// Khối đã giao của từng relay, đọc lùi theo con trỏ slot.
	delivered := map[uint64]map[string]trace{}
	perRelay := map[string]int{}
	for _, r := range relays {
		for cur := last; cur >= first; {
			ts, err := get(fmt.Sprintf("https://%s/relay/v1/data/bidtraces/proposer_payload_delivered?cursor=%d&limit=100", r, cur))
			if err != nil {
				fmt.Println("không đọc được", r, err)
				break
			}
			low := cur
			for _, t := range ts {
				low = min(low, t.Slot)
				b := blocks[t.Slot]
				if t.Slot < first || t.Slot > last || b == nil || b.Hash != t.Hash {
					continue
				}
				if delivered[t.Slot] == nil {
					delivered[t.Slot] = map[string]trace{}
				}
				if _, dup := delivered[t.Slot][r]; !dup {
					delivered[t.Slot][r] = t
					perRelay[r]++
				}
			}
			if len(ts) == 0 || low <= first {
				break
			}
			cur = low - 1
		}
	}

	fmt.Printf("slot %d..%d: %d slot, %d có khối, %d khối có trong dữ liệu của ít nhất một relay\n", first, last, count, len(blocks), len(delivered))
	for _, r := range relays {
		fmt.Printf("  %-34s %4d khối\n", r, perRelay[r])
	}
	var vals []float64
	builders, names := map[common.Address]int{}, map[common.Address]string{}
	multi := map[int]int{}
	paid, direct := 0, 0
	for s, m := range delivered {
		b := blocks[s]
		multi[len(m)]++
		builders[b.Miner]++
		names[b.Miner] = string(b.Extra)
		for _, t := range m {
			vals = append(vals, eth(wei(t.Value)))
			if l := b.last; l != nil && l.To != nil && l.Value.ToInt().Cmp(wei(t.Value)) == 0 {
				paid++
				if *l.To == t.Recipient {
					direct++
				}
			}
			break
		}
	}
	sort.Float64s(vals)
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	fmt.Printf("giá thắng (ETH): trung vị %.4f, phân vị 90 %.4f, lớn nhất %.4f, trung bình %.4f\n", quantile(vals, .5), quantile(vals, .9), vals[len(vals)-1], sum/float64(len(vals)))
	fmt.Printf("khối có giao dịch cuối mang đúng giá thắng: %d, trong đó gửi thẳng cho người đề xuất: %d\n", paid, direct)
	fmt.Println("số relay cùng công bố một khối:", multi)
	type kv struct {
		a common.Address
		n int
	}
	var top []kv
	for a, n := range builders {
		top = append(top, kv{a, n})
	}
	sort.Slice(top, func(i, j int) bool { return top[i].n > top[j].n })
	fmt.Println("địa chỉ nhận phí của khối (bên dựng khối):", len(top))
	for _, t := range top[:min(6, len(top))] {
		fmt.Printf("  %v %4d khối, %.1f%%  %q\n", t.a, t.n, 100*float64(t.n)/float64(len(delivered)), names[t.a])
	}
}
