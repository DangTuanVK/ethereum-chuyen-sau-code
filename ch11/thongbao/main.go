// Thông báo và hỏi lại giao dịch trên eth/69: chín peer tự viết nối vào một nút Geth.
package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"os"
	"sync"
	"time"

	"ethbook/ch11/nut"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/forkid"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/p2p"
	"github.com/ethereum/go-ethereum/p2p/rlpx"
	"github.com/ethereum/go-ethereum/rlp"
)

type hello struct {
	Version    uint64
	Name       string
	Caps       []p2p.Cap
	ListenPort uint64
	ID         []byte
}

type status struct {
	Version, Network uint64
	Genesis          common.Hash
	ForkID           forkid.ID
	Earliest, Latest uint64
	LatestHash       common.Hash
}

// announce là nội dung của NewPooledTransactionHashes (0x08).
type announce struct {
	Types  []byte
	Sizes  []uint32
	Hashes []common.Hash
}

type getPooled struct {
	ID     uint64
	Hashes []common.Hash
}

type pooled struct {
	ID  uint64
	Txs []*types.Transaction
}

const (
	base     = 16 // mã bản tin của giao thức đầu tiên sau "p2p"
	msgTxs   = base + 0x02
	msgAnn   = base + 0x08
	msgGet   = base + 0x09
	msgReply = base + 0x0a
)

type msg struct {
	code uint64
	data []byte
	wire int
	at   time.Time
}

// peer là một đầu kết nối eth/69; một goroutine đọc và đẩy bản tin vào kênh in.
type peer struct {
	name string
	c    *rlpx.Conn
	mu   sync.Mutex
	in   chan msg
}

func (p *peer) send(code uint64, v any) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return int(mang.Must(p.c.Write(code, mang.Must(rlp.EncodeToBytes(v)))))
}

func (p *peer) loop() {
	for {
		code, data, n, err := p.c.Read()
		if err != nil {
			close(p.in)
			return
		}
		if code == 2 { // Ping
			p.send(3, []uint{})
			continue
		}
		p.in <- msg{code, append([]byte{}, data...), n, time.Now()}
	}
}

// next chờ bản tin có mã thuộc codes trong thời hạn d.
func (p *peer) next(d time.Duration, codes ...uint64) (msg, bool) {
	t := time.After(d)
	for {
		select {
		case m, ok := <-p.in:
			if !ok {
				return msg{}, false
			}
			for _, c := range codes {
				if m.code == c {
					return m, true
				}
			}
		case <-t:
			return msg{}, false
		}
	}
}

func dial(enode, name string) *peer {
	u := mang.Must(url.Parse(enode))
	pub := mang.Must(crypto.UnmarshalPubkey(append([]byte{4}, common.FromHex(u.User.Username())...)))
	key := mang.Must(crypto.GenerateKey())
	c := rlpx.NewConn(mang.Must(net.Dial("tcp", u.Host)), (*ecdsa.PublicKey)(pub))
	mang.Must(c.Handshake(key))
	p := &peer{name: name, c: c, in: make(chan msg, 64)}
	p.send(0, hello{5, "ethbook", []p2p.Cap{{Name: "eth", Version: 69}}, 0, crypto.FromECDSAPub(&key.PublicKey)[1:]})
	if code, _, _, err := c.Read(); err != nil || code != 0 {
		panic(fmt.Sprint("không nhận được Hello: ", code, err))
	}
	c.SetSnappy(true)
	_, data, _, err := c.Read()
	mang.Must(0, err)
	var st status
	mang.Must(0, rlp.DecodeBytes(data, &st))
	p.send(base, st)
	go p.loop()
	return p
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func main() {
	ctx := context.Background()
	dir, conf, g := nut.Init()
	defer os.RemoveAll(dir)
	A := nut.Start(dir, "A", 5, "--syncmode", "full")
	defer A.Kill()
	head := mang.Must(A.Eth.HeaderByNumber(ctx, big.NewInt(0))).Hash()
	root := common.Hash{1}
	signer := types.LatestSignerForChainID(conf.ChainID)
	nonce := uint64(0)
	mk := func() *types.Transaction {
		tx := mang.Must(types.SignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{ChainID: conf.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(1e11), Gas: 21000, To: &mang.Bob, Value: big.NewInt(1)}))
		nonce++
		return tx
	}
	// Một khối để nút coi mình đã đồng bộ và nhận giao dịch từ peer.
	p := A.Build(head, g.Timestamp+12, root)
	A.NewPayload(p, root)
	A.Fcu(p.BlockHash, p.BlockHash, p.BlockHash, nil)
	var info struct{ Enode string }
	mang.Must(0, A.Pub.CallContext(ctx, &info, "admin_nodeInfo"))

	const n = 9
	var peers []*peer
	for i := 0; i < n; i++ {
		peers = append(peers, dial(info.Enode, fmt.Sprint("P", i+1)))
	}
	time.Sleep(300 * time.Millisecond)
	var count string
	mang.Must(0, A.Pub.CallContext(ctx, &count, "net_peerCount"))
	fmt.Printf("Nút A có %d peer, tất cả dùng eth/69\n", mang.Must(hexutil.DecodeUint64(count)))
	inPool := func(h common.Hash) bool {
		_, pending, err := A.Eth.TransactionByHash(ctx, h)
		return err == nil && pending
	}
	// collect đọc ở mọi peer bản tin đầu tiên chứa giao dịch h, trừ các peer trong skip.
	collect := func(h common.Hash, skip ...*peer) (direct, ann []*peer, last msg) {
		var mu sync.Mutex
		var wg sync.WaitGroup
	next:
		for _, q := range peers {
			for _, s := range skip {
				if s == q {
					continue next
				}
			}
			wg.Add(1)
			go func(q *peer) {
				defer wg.Done()
				m, ok := q.next(2*time.Second, msgTxs, msgAnn)
				if !ok {
					return
				}
				mu.Lock()
				defer mu.Unlock()
				if m.code == msgTxs {
					direct = append(direct, q)
				} else {
					ann, last = append(ann, q), m
				}
			}(q)
		}
		wg.Wait()
		return
	}
	names := func(ps []*peer) (s string) {
		for _, q := range ps {
			s += " " + q.name
		}
		return
	}

	fmt.Println("== 1. A phát một giao dịch nhận qua JSON-RPC")
	t1 := mk()
	mang.Must(0, A.Eth.SendTransaction(ctx, t1))
	direct, ann, last := collect(t1.Hash())
	fmt.Printf("Transactions (0x02):               %d peer:%s\n", len(direct), names(direct))
	fmt.Printf("NewPooledTransactionHashes (0x08): %d peer:%s\n", len(ann), names(ann))
	var a announce
	mang.Must(0, rlp.DecodeBytes(last.data, &a))
	fmt.Printf("  thông báo: loại %d, kích thước %d byte, hash đúng: %v; bản tin %d byte\n", a.Types[0], a.Sizes[0], a.Hashes[0] == t1.Hash(), len(last.data))
	q := ann[0]
	t := time.Now()
	q.send(msgGet, getPooled{11, []common.Hash{t1.Hash(), {0xff}}})
	m, _ := q.next(2*time.Second, msgReply)
	var r pooled
	mang.Must(0, rlp.DecodeBytes(m.data, &r))
	fmt.Printf("  %s hỏi 2 hash (1 hash không tồn tại): PooledTransactions có request-id %d,\n     %d giao dịch, %d byte, sau %.2f ms\n", q.name, r.ID, len(r.Txs), len(m.data), ms(m.at.Sub(t)))

	fmt.Println("== 2. P1 thông báo một giao dịch mà A chưa có")
	t2 := mk()
	enc := mang.Must(t2.MarshalBinary())
	p1 := peers[0]
	t = time.Now()
	p1.send(msgAnn, announce{[]byte{t2.Type()}, []uint32{uint32(len(enc))}, []common.Hash{t2.Hash()}})
	m, ok := p1.next(3*time.Second, msgGet)
	var gp getPooled
	mang.Must(0, rlp.DecodeBytes(m.data, &gp))
	_ = ok
	fmt.Printf("A gửi GetPooledTransactions sau %.0f ms: %d hash, hash đúng: %v\n", ms(m.at.Sub(t)), len(gp.Hashes), gp.Hashes[0] == t2.Hash())
	fmt.Println("  trước khi trả lời, giao dịch có trong hàng đợi của A:", inPool(t2.Hash()))
	p1.send(msgReply, pooled{gp.ID, []*types.Transaction{t2}})
	direct, ann, _ = collect(t2.Hash(), p1)
	fmt.Println("  sau khi trả lời, giao dịch có trong hàng đợi của A:", inPool(t2.Hash()))
	_, again := p1.next(300*time.Millisecond, msgTxs, msgAnn)
	fmt.Printf("  A phát tiếp: Transactions cho %d peer:%s; thông báo cho %d peer\n  P1 nhận lại giao dịch hoặc thông báo: %v\n", len(direct), names(direct), len(ann), again)

	fmt.Println("== 3. Hai peer thông báo, peer được hỏi trước không trả lời")
	t3 := mk()
	enc = mang.Must(t3.MarshalBinary())
	a3 := announce{[]byte{t3.Type()}, []uint32{uint32(len(enc))}, []common.Hash{t3.Hash()}}
	p2, p3 := peers[1], peers[2]
	t = time.Now()
	p2.send(msgAnn, a3)
	p3.send(msgAnn, a3)
	type got struct {
		p *peer
		m msg
	}
	ch := make(chan got, 2)
	for _, q := range []*peer{p2, p3} {
		go func(q *peer) {
			if m, ok := q.next(8*time.Second, msgGet); ok {
				ch <- got{q, m}
			}
		}(q)
	}
	g1 := <-ch
	fmt.Printf("A hỏi %s sau %.0f ms; %s im lặng\n", g1.p.name, ms(g1.m.at.Sub(t)), g1.p.name)
	g2 := <-ch
	fmt.Printf("A hỏi %s sau %.0f ms\n", g2.p.name, ms(g2.m.at.Sub(t)))
	mang.Must(0, rlp.DecodeBytes(g2.m.data, &gp))
	g2.p.send(msgReply, pooled{gp.ID, []*types.Transaction{t3}})
	collect(t3.Hash(), p2, p3)
	fmt.Println("  giao dịch có trong hàng đợi của A:", inPool(t3.Hash()))

	fmt.Println("== 4. P4 thông báo sai kích thước")
	t4 := mk()
	enc = mang.Must(t4.MarshalBinary())
	p4 := peers[3]
	p4.send(msgAnn, announce{[]byte{t4.Type()}, []uint32{uint32(len(enc)) + 100}, []common.Hash{t4.Hash()}})
	m, _ = p4.next(3*time.Second, msgGet)
	mang.Must(0, rlp.DecodeBytes(m.data, &gp))
	t = time.Now()
	p4.send(msgReply, pooled{gp.ID, []*types.Transaction{t4}})
	m, ok = p4.next(3*time.Second, 1)
	var reason []uint64
	mang.Must(0, rlp.DecodeBytes(m.data, &reason))
	fmt.Printf("kích thước thật %d byte, thông báo %d byte\n  A ngắt kết nối: %v, mã lý do 0x%02x, sau %.1f ms\n", len(enc), len(enc)+100, ok, reason[0], ms(m.at.Sub(t)))
	fmt.Println("  giao dịch có trong hàng đợi của A:", inPool(t4.Hash()))
	mang.Must(0, A.Pub.CallContext(ctx, &count, "net_peerCount"))
	fmt.Println("  số peer còn lại của A:", mang.Must(hexutil.DecodeUint64(count)))
}
