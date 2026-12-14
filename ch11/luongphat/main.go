// Đo đường đi của một giao dịch qua hai sự kiện nội bộ của Geth trên hai nút
// chạy trong cùng tiến trình: NewTxsEvent ở nút A, giao dịch tới nút B qua
// giao thức eth, sau đó ChainHeadEvent ở nút A và việc dọn hàng đợi.
package main

import (
	"context"
	"fmt"
	"maps"
	"math"
	"math/big"
	"slices"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/eth"
	"github.com/ethereum/go-ethereum/eth/catalyst"
	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/node"
	"github.com/ethereum/go-ethereum/p2p"
	"github.com/ethereum/go-ethereum/params"
)

// taoNut dựng một nút Geth trong bộ nhớ với cùng khối nguyên thủy.
func taoNut() (*node.Node, *eth.Ethereum) {
	nc := node.DefaultConfig
	nc.DataDir = ""
	nc.P2P = p2p.Config{NoDiscovery: true, ListenAddr: "127.0.0.1:0", MaxPeers: 5}
	alloc := core.SystemContractAllocs()
	eth100 := new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether))
	maps.Copy(alloc, types.GenesisAlloc{mang.Alice: {Balance: eth100}, mang.Bob: {Balance: eth100}})
	conf := *params.AllDevChainProtocolChanges
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	ec := ethconfig.Defaults
	ec.Genesis = &core.Genesis{Config: &conf, GasLimit: ethconfig.Defaults.Miner.GasCeil, Alloc: alloc}
	ec.SyncMode = ethconfig.FullSync
	ec.TxPool.NoLocals = true
	ec.LogNoHistory = true
	ec.Miner.Recommit = time.Duration(math.MaxInt64)
	stack := mang.Must(node.New(&nc))
	e := mang.Must(eth.New(stack, &ec))
	mang.Must(0, stack.Start())
	return stack, e
}

func main() {
	ctx := context.Background()
	sa, ea := taoNut()
	sb, eb := taoNut()
	defer sa.Close()
	defer sb.Close()
	beacon := mang.Must(catalyst.NewSimulatedBeacon(0, common.Address{}, ea))
	mang.Must(0, beacon.Fork(ea.BlockChain().GetCanonicalHash(0)))
	ea.SetSynced()
	eb.SetSynced()
	sa.Server().AddPeer(sb.Server().Self())
	for sa.Server().PeerCount() == 0 || sb.Server().PeerCount() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	fmt.Printf("hai nút đã kết nối; khối nguyên thủy giống nhau: %v\n",
		ea.BlockChain().Genesis().Hash() == eb.BlockChain().Genesis().Hash())

	// Ba kênh nghe, đăng ký theo đúng cách của các thành phần trong Geth.
	txA, txB := make(chan core.NewTxsEvent, 64), make(chan core.NewTxsEvent, 64)
	headA := make(chan core.ChainHeadEvent, 64)
	defer ea.TxPool().SubscribeTransactions(txA, false).Unsubscribe()
	defer eb.TxPool().SubscribeTransactions(txB, false).Unsubscribe()
	defer ea.BlockChain().SubscribeChainHeadEvent(headA).Unsubscribe()

	// Mỗi kênh có một goroutine ghi thời điểm nhận, độc lập với luồng gửi.
	moc := func() chan time.Time { return make(chan time.Time, 64) }
	tA, tB, tH := moc(), moc(), moc()
	go func() {
		for {
			select {
			case <-txA:
				tA <- time.Now()
			case <-txB:
				tB <- time.Now()
			case <-headA:
				tH <- time.Now()
			}
		}
	}()

	client := ethclient.NewClient(sa.Attach())
	chainID := mang.Must(client.ChainID(ctx))
	signer := types.LatestSignerForChainID(chainID)
	const lan = 50
	var d [5][]float64 // µs tính từ lúc gửi (0..2) và từ lúc gọi Commit (3..4)
	for i := 0; i < lan; i++ {
		tx := mang.Must(types.SignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{
			ChainID: chainID, Nonce: uint64(i), To: &mang.Bob, Value: big.NewInt(1),
			Gas: 21000, GasFeeCap: big.NewInt(2e9), GasTipCap: big.NewInt(1e9)}))
		t0 := time.Now()
		mang.Must(0, client.SendTransaction(ctx, tx))
		d[0] = append(d[0], us(t0))
		d[1] = append(d[1], tu(t0, <-tA))
		d[2] = append(d[2], tu(t0, <-tB))
		t1 := time.Now()
		beacon.Commit()
		d[3] = append(d[3], tu(t1, <-tH))
		for {
			if p, _ := ea.TxPool().Stats(); p == 0 {
				break
			}
			time.Sleep(20 * time.Microsecond)
		}
		d[4] = append(d[4], us(t1))
	}
	ten := []string{
		"eth_sendRawTransaction trả về hash",
		"nút A: NewTxsEvent tới bên nghe",
		"nút B: NewTxsEvent, giao dịch đã vào hàng đợi của B",
		"nút A: ChainHeadEvent tới bên nghe",
		"nút A: nhóm chạy được của hàng đợi về 0",
	}
	fmt.Printf("%d lần đo, micro giây: trung vị (nhỏ nhất - lớn nhất)\n", lan)
	for i, v := range d {
		slices.Sort(v)
		goc := "từ lúc gửi"
		if i >= 3 {
			goc = "từ lúc gọi Commit"
		}
		fmt.Printf("  %-52s %7.0f  (%.0f - %.0f)  %s\n", ten[i], v[len(v)/2], v[0], v[len(v)-1], goc)
	}
	pa, qa := ea.TxPool().Stats()
	pb, qb := eb.TxPool().Stats()
	fmt.Printf("cuối cùng: nút A ở khối %d, hàng đợi %d chạy được và %d chờ; nút B ở khối %d, hàng đợi %d chạy được và %d chờ\n",
		ea.BlockChain().CurrentBlock().Number, pa, qa, eb.BlockChain().CurrentBlock().Number, pb, qb)
}

func us(t time.Time) float64 { return tu(t, time.Now()) }

func tu(a, b time.Time) float64 { return float64(b.Sub(a).Nanoseconds()) / 1e3 }
