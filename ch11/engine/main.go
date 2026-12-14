// Lớp đồng thuận tối giản: điều khiển hai nút Geth cục bộ qua Engine API.
// Chạy: go run ./ch11/engine (cần geth trong PATH). Mọi dữ liệu nằm trong thư mục tạm.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"ethbook/ch11/nut"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/beacon/engine"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var ctx = context.Background()

func show(what string, s engine.PayloadStatusV1) {
	line := fmt.Sprintf("%-52s %s", what, s.Status)
	if s.LatestValidHash != nil {
		line += " latestValidHash=" + s.LatestValidHash.Hex()[:10]
	}
	if s.ValidationError != nil {
		line += " | " + strings.Split(*s.ValidationError, "\n")[0]
	}
	fmt.Println(line)
}

func main() {
	dir, conf, g := nut.Init()
	defer os.RemoveAll(dir)

	A := nut.Start(dir, "A", 0, "--syncmode", "full")
	defer A.Kill()
	gen := mang.Must(A.Eth.HeaderByNumber(ctx, big.NewInt(0))).Hash()
	fmt.Println("khối gốc", gen.Hex()[:10])
	t := g.Timestamp + 12
	root := common.Hash{1}
	signer := types.LatestSignerForChainID(conf.ChainID)
	nonce := uint64(0)
	send := func(k int) {
		for i := 0; i < k; i++ {
			tx := mang.Must(types.SignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{ChainID: conf.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(1e11), Gas: 21000, To: &mang.Bob, Value: big.NewInt(1)}))
			mang.Must(0, A.Eth.SendTransaction(ctx, tx))
			nonce++
		}
	}

	fmt.Println("== một slot: dựng khối, chạy khối, chọn đầu chuỗi")
	send(3)
	p := A.Build(gen, t, root)
	fmt.Printf("getPayload: khối %d, %d giao dịch, hash %s\n", p.Number, len(p.Transactions), p.BlockHash.Hex()[:10])
	num := func(n *nut.Node) uint64 { return mang.Must(n.Eth.BlockNumber(ctx)) }
	fmt.Println("đầu chuỗi trước newPayload:", num(A))
	show("newPayload(khối 1)", A.NewPayload(p, root))
	fmt.Println("đầu chuỗi sau newPayload:  ", num(A))
	show("forkchoiceUpdated(khối 1)", A.Fcu(p.BlockHash, gen, gen, nil).PayloadStatus)
	fmt.Println("đầu chuỗi sau fcU:         ", num(A))

	fmt.Println("== khối sai")
	bad := *p
	bad.GasUsed++
	show("gasUsed bị sửa, giữ blockHash cũ", A.NewPayload(&bad, root))
	show("parentBeaconBlockRoot khác", A.NewPayload(p, common.Hash{2}))
	q := A.Build(p.BlockHash, t+12, root)
	q.StateRoot = common.Hash{9}
	blk := mang.Must(engine.ExecutableDataToBlockNoHash(*q, nil, &root, [][]byte{}))
	q.BlockHash = blk.Hash()
	show("stateRoot sai, blockHash tính lại cho khớp", A.NewPayload(q, root))
	child := *q
	child.ParentHash, child.Number, child.Timestamp = q.BlockHash, q.Number+1, q.Timestamp+12
	child.BlockHash = mang.Must(engine.ExecutableDataToBlockNoHash(child, nil, &root, [][]byte{})).Hash()
	show("khối con của khối sai", A.NewPayload(&child, root))
	orphan := *p
	orphan.ParentHash = common.Hash{7}
	orphan.Number = 50
	orphan.Timestamp = t + 600
	orphan.BlockHash = mang.Must(engine.ExecutableDataToBlockNoHash(orphan, nil, &root, [][]byte{})).Hash()
	show("khối có cha chưa biết", A.NewPayload(&orphan, root))

	const N = 300
	fmt.Println("== tạo chuỗi", N, "khối trên nút A")
	head, last := p.BlockHash, p
	t0 := time.Now()
	for i := 2; i <= N; i++ {
		t += 12
		send(5)
		last = A.Build(head, t, root)
		if s := A.NewPayload(last, root); s.Status != engine.VALID {
			panic(s.Status)
		}
		head = last.BlockHash
	}
	A.Fcu(head, head, head, nil)
	fmt.Printf("nút A: đầu chuỗi %d (%s...), %.1f giây\n", num(A), head.Hex()[:10], time.Since(t0).Seconds())

	fmt.Println("== nút B đồng bộ từ A")
	B := nut.Start(dir, "B", 1, "--syncmode", "full")
	defer B.Kill()
	show("B nhận newPayload(khối 300) khi chỉ có khối gốc", B.NewPayload(last, root))
	show("B nhận forkchoiceUpdated(khối 300)", B.Fcu(head, common.Hash{}, common.Hash{}, nil).PayloadStatus)
	var info struct{ Enode string }
	mang.Must(0, A.Pub.CallContext(ctx, &info, "admin_nodeInfo"))
	var ok bool
	mang.Must(0, B.Pub.CallContext(ctx, &ok, "admin_addPeer", strings.Split(info.Enode, "?")[0]))
	t0 = time.Now()
	for num(B) < N {
		if time.Since(t0) > 90*time.Second {
			break
		}
		B.Fcu(head, common.Hash{}, common.Hash{}, nil)
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Printf("nút B: đầu chuỗi %d sau %.1f giây kể từ khi có peer\n", num(B), time.Since(t0).Seconds())
	ha, hb := mang.Must(A.Eth.HeaderByNumber(ctx, big.NewInt(N))), mang.Must(B.Eth.HeaderByNumber(ctx, nil))
	fmt.Println("stateRoot hai nút trùng nhau:", ha.Root == hb.Root && ha.Hash() == hb.Hash())
	show("B nhận forkchoiceUpdated lần nữa", B.Fcu(head, common.Hash{}, common.Hash{}, nil).PayloadStatus)
	var peers []struct {
		Name      string
		Caps      []string
		Protocols map[string]json.RawMessage
	}
	mang.Must(0, B.Pub.CallContext(ctx, &peers, "admin_peers"))
	for _, x := range peers {
		fmt.Println("peer:", strings.Split(x.Name, "/")[0], x.Caps, string(x.Protocols["eth"]))
	}
	fmt.Println("== nút C đồng bộ snap từ A")
	C := nut.Start(dir, "C", 2, "--syncmode", "snap")
	defer C.Kill()
	mang.Must(0, C.Pub.CallContext(ctx, &ok, "admin_addPeer", strings.Split(info.Enode, "?")[0]))
	t0 = time.Now()
	for num(C) < N && time.Since(t0) < 60*time.Second {
		C.Fcu(head, head, head, nil)
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Printf("nút C: đầu chuỗi %d sau %.1f giây\n", num(C), time.Since(t0).Seconds())
	hc := mang.Must(C.Eth.HeaderByNumber(ctx, nil))
	bal := func(n *nut.Node, b int64) string {
		v, err := n.Eth.BalanceAt(ctx, mang.Bob, big.NewInt(b))
		if err != nil {
			return "lỗi: " + strings.Split(err.Error(), "(")[0]
		}
		return v.String() + " wei"
	}
	fmt.Println("cùng stateRoot với A:", hc.Root == ha.Root)
	fmt.Println("số dư của Bob ở khối 300: B", bal(B, 300), "| C", bal(C, 300))
	fmt.Println("số dư của Bob ở khối 100: B", bal(B, 100), "| C", bal(C, 100))
	if len(os.Args) > 2 {
		mang.Must(0, os.WriteFile(os.Args[2], mang.Must(os.ReadFile(C.Stderr)), 0o644))
	}
	if len(os.Args) > 1 {
		b := mang.Must(os.ReadFile(B.Stderr))
		mang.Must(0, os.WriteFile(os.Args[1], b, 0o644))
	}
}
