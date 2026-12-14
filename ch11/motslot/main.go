// Một slot từ đầu tới cuối trên hai nút Geth thật. Chương trình đóng vai lớp
// đồng thuận của cả hai nút: yêu cầu nút A dựng khối, lấy payload, và đưa
// payload cho nút B kiểm tra. In thời điểm của từng bước tính từ đầu slot.
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"ethbook/ch11/nut"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/beacon/engine"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

var ctx = context.Background()

func main() {
	dir, conf, g := nut.Init()
	defer os.RemoveAll(dir)
	A := nut.Start(dir, "A", 0, "--syncmode", "full")
	defer A.Kill()
	B := nut.Start(dir, "B", 1, "--syncmode", "full")
	defer B.Kill()
	var info struct{ Enode string }
	mang.Must(0, A.Pub.CallContext(ctx, &info, "admin_nodeInfo"))
	var ok bool
	mang.Must(0, B.Pub.CallContext(ctx, &ok, "admin_addPeer", strings.Split(info.Enode, "?")[0]))

	gen := mang.Must(A.Eth.HeaderByNumber(ctx, big.NewInt(0))).Hash()
	signer := types.LatestSignerForChainID(conf.ChainID)
	nonce := uint64(0)
	send := func(k int) {
		for i := 0; i < k; i++ {
			tx := mang.Must(types.SignNewTx(mang.AliceKey, signer, &types.DynamicFeeTx{ChainID: conf.ChainID, Nonce: nonce,
				GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(1e11), Gas: 21000, To: &mang.Bob, Value: big.NewInt(1)}))
			mang.Must(0, A.Eth.SendTransaction(ctx, tx))
			nonce++
		}
	}
	send(10)
	time.Sleep(300 * time.Millisecond)

	root := common.Hash{1} // gốc của khối beacon cha, do lớp đồng thuận cung cấp
	t0 := time.Now()
	moc := func(s string, a ...any) {
		fmt.Printf("%7.1f ms  %s\n", float64(time.Since(t0).Microseconds())/1e3, fmt.Sprintf(s, a...))
	}
	moc("lớp đồng thuận của A: validator của nút được chọn đề xuất slot kế tiếp")
	r := A.Fcu(gen, common.Hash{}, common.Hash{}, &engine.PayloadAttributes{Timestamp: g.Timestamp + 12,
		Random: common.Hash{7}, SuggestedFeeRecipient: mang.Carol, Withdrawals: []*types.Withdrawal{}, BeaconRoot: &root})
	moc("A: forkchoiceUpdated kèm thuộc tính trả về %s, payloadId %s", r.PayloadStatus.Status, r.PayloadID)
	time.Sleep(300 * time.Millisecond)
	send(10)
	moc("10 giao dịch nữa tới hàng đợi của A")
	time.Sleep(2300 * time.Millisecond)

	var e engine.ExecutionPayloadEnvelope
	mang.Must(0, A.Eng.CallContext(ctx, &e, "engine_getPayloadV5", r.PayloadID))
	p := e.ExecutionPayload
	blk := mang.Must(engine.ExecutableDataToBlockNoHash(*p, nil, &root, [][]byte{}))
	moc("A: getPayload trả về khối %d, %d giao dịch, gas %d, %d byte, giá trị khối %d wei",
		p.Number, len(p.Transactions), p.GasUsed, blk.Size(), e.BlockValue)
	moc("lớp đồng thuận của A: đặt payload vào khối beacon, ký và phát đi (không mô phỏng)")

	st := B.NewPayload(p, root)
	moc("B: newPayload trả về %s", st.Status)
	fb := B.Fcu(p.BlockHash, gen, gen, nil)
	moc("B: forkchoiceUpdated trả về %s, đầu chuỗi của B là khối %d", fb.PayloadStatus.Status, mang.Must(B.Eth.BlockNumber(ctx)))
	A.NewPayload(p, root)
	A.Fcu(p.BlockHash, gen, gen, nil)
	moc("A: newPayload và forkchoiceUpdated cho chính khối của mình, đầu chuỗi của A là khối %d", mang.Must(A.Eth.BlockNumber(ctx)))

	ha := mang.Must(A.Eth.HeaderByNumber(ctx, nil))
	hb := mang.Must(B.Eth.HeaderByNumber(ctx, nil))
	carol := mang.Must(B.Eth.BalanceAt(ctx, mang.Carol, nil))
	fmt.Printf("hash khối ở hai nút trùng nhau: %v; stateRoot %s\n", ha.Hash() == hb.Hash(), hexutil.Encode(hb.Root[:4]))
	fmt.Printf("số dư của địa chỉ nhận phí ở nút B: %d wei; bằng giá trị khối: %v\n", carol, carol.Cmp(e.BlockValue) == 0)
	fmt.Printf("base fee %d wei; phí ưu tiên mỗi giao dịch: 21000 x 1 gwei = %d wei\n", p.BaseFeePerGas, 21000*int64(1e9))
}
