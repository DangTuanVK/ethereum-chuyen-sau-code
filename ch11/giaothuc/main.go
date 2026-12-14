// Nói chuyện với một nút Geth bằng giao thức eth/69 trên kênh RLPx tự mở.
package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"ethbook/ch11/nut"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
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

const base = 16 // mã bản tin của giao thức đầu tiên sau "p2p"

type conn struct{ *rlpx.Conn }

func (c conn) send(code uint64, v any) int {
	n := mang.Must(c.Write(code, mang.Must(rlp.EncodeToBytes(v))))
	return int(n)
}

// wait đọc tới khi gặp bản tin cần tìm; trả lời Ping và in các bản tin khác.
func (c conn) wait(code uint64) ([]byte, int, error) {
	for {
		got, data, n, err := c.Read()
		if err != nil {
			return nil, 0, err
		}
		switch {
		case got == code:
			return append([]byte{}, data...), n, nil
		case got == 1:
			return nil, 0, fmt.Errorf("bị ngắt kết nối, mã lý do %x", data)
		case got == 2:
			c.send(3, []uint{})
		}
	}
}

func dial(enode string) conn {
	u := mang.Must(url.Parse(enode))
	pub := mang.Must(crypto.UnmarshalPubkey(append([]byte{4}, common.FromHex(u.User.Username())...)))
	key := mang.Must(crypto.GenerateKey())
	c := conn{rlpx.NewConn(mang.Must(net.Dial("tcp", u.Host)), (*ecdsa.PublicKey)(pub))}
	mang.Must(c.Handshake(key))
	c.SetDeadline(time.Now().Add(10 * time.Second))
	c.send(0, hello{5, "ethbook", []p2p.Cap{{Name: "eth", Version: 69}}, 0, crypto.FromECDSAPub(&key.PublicKey)[1:]})
	data, n, err := c.wait(0)
	mang.Must(0, err)
	var h hello
	s := rlp.NewStream(strings.NewReader(string(data)), 0)
	s.Decode(&h)
	fmt.Printf("Hello: %s, %v, %d byte\n", strings.Split(h.Name, "/linux")[0], h.Caps, n)
	c.SetSnappy(true)
	return c
}

func main() {
	ctx := context.Background()
	dir, conf, g := nut.Init()
	defer os.RemoveAll(dir)
	A := nut.Start(dir, "A", 0, "--syncmode", "full")
	defer A.Kill()
	head := mang.Must(A.Eth.HeaderByNumber(ctx, big.NewInt(0))).Hash()
	genesis, t, root := head, g.Timestamp, common.Hash{1}
	signer := types.LatestSignerForChainID(conf.ChainID)
	nonce := uint64(0)
	mk := func() *types.Transaction {
		tx := mang.Must(types.SignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{ChainID: conf.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(1e11), Gas: 21000, To: &mang.Bob, Value: big.NewInt(1)}))
		nonce++
		return tx
	}
	for i := 0; i < 64; i++ {
		t += 12
		for k := 0; k < 4; k++ {
			mang.Must(0, A.Eth.SendTransaction(ctx, mk()))
		}
		p := A.Build(head, t, root)
		A.NewPayload(p, root)
		head = p.BlockHash
	}
	A.Fcu(head, head, head, nil)
	var info struct{ Enode string }
	mang.Must(0, A.Pub.CallContext(ctx, &info, "admin_nodeInfo"))

	fmt.Println("== phiên đúng")
	c := dial(info.Enode)
	data, n, err := c.wait(base)
	mang.Must(0, err)
	var st status
	mang.Must(0, rlp.DecodeBytes(data, &st))
	fmt.Printf("Status của Geth: eth/%d, mạng %d, nhánh %x/%d, khối %d đến %d, %d byte\n", st.Version, st.Network, st.ForkID.Hash, st.ForkID.Next, st.Earliest, st.Latest, n)
	c.send(base, st) // trả lời với cùng thông tin

	type origin struct {
		Number, Amount, Skip uint64
		Reverse              bool
	}
	req := func(what string, code uint64, v any, reply uint64) []byte {
		t := time.Now()
		c.send(base+code, v)
		data, n, err := c.wait(base + reply)
		mang.Must(0, err)
		fmt.Printf("%-34s trả về %6d byte, sau nén %6d byte, %.2f ms\n", what, len(data), n, float64(time.Since(t).Microseconds())/1000)
		return data
	}
	var hs struct {
		ID   uint64
		List []*types.Header
	}
	mang.Must(0, rlp.DecodeBytes(req("GetBlockHeaders(1, 64)", 3, []any{uint64(7), origin{1, 64, 0, false}}, 4), &hs))
	ok := hs.ID == 7 && len(hs.List) == 64
	for i := 1; i < len(hs.List); i++ {
		ok = ok && hs.List[i].ParentHash == hs.List[i-1].Hash()
	}
	fmt.Println("  64 header nối đúng parentHash:", ok, "| header cuối là đầu chuỗi:", hs.List[63].Hash() == head)
	var hashes []common.Hash
	for _, h := range hs.List {
		hashes = append(hashes, h.Hash())
	}
	req("GetBlockBodies(64 khối)", 5, []any{uint64(8), hashes}, 6)
	req("GetReceipts(64 khối)", 0xf, []any{uint64(9), hashes}, 0x10)
	mang.Must(0, rlp.DecodeBytes(req("GetBlockHeaders(5, 4, skip 15)", 3, []any{uint64(10), origin{5, 4, 15, false}}, 4), &hs))
	for _, h := range hs.List {
		fmt.Print("  khối ", h.Number)
	}
	fmt.Println()
	tx := mk()
	mang.Must(0, A.Eth.SendTransaction(ctx, tx))
	got, n, err := c.wait(base + 2) // A chỉ có một peer nên gửi thẳng nội dung
	mang.Must(0, err)
	var txs []*types.Transaction
	mang.Must(0, rlp.DecodeBytes(got, &txs))
	fmt.Printf("Transactions: %d giao dịch, hash đúng: %v, %d byte, sau nén %d byte\n", len(txs), txs[0].Hash() == tx.Hash(), len(got), n)

	for _, k := range []struct {
		what string
		f    func(*status)
	}{{"sai khối gốc", func(s *status) { s.Genesis = common.Hash{1} }}, {"sai mã nhánh", func(s *status) { s.ForkID.Hash = [4]byte{1, 2, 3, 4} }}, {"sai mã mạng", func(s *status) { s.Network = 1 }}} {
		fmt.Println("==", k.what)
		c := dial(info.Enode)
		_, _, err := c.wait(base)
		mang.Must(0, err)
		s := st
		k.f(&s)
		c.send(base, s)
		_, _, err = c.wait(base + 3)
		fmt.Println(" ", err)
	}
	_ = genesis
}
