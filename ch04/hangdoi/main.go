// Quan sát hàng đợi giao dịch của một nút geth --dev không tạo khối.
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	ctx := context.Background()
	c := mang.Must(ethclient.Dial(os.Args[1]))
	key := mang.Must(crypto.HexToECDSA("b71c71a67e1177ad4e901695e1b4b9ee17ae16c6668d313eac2f96dbcda3f291")) // khóa có sẵn của geth --dev
	from := crypto.PubkeyToAddress(key.PublicKey)
	id := mang.Must(c.ChainID(ctx))
	signer := types.LatestSignerForChainID(id)
	status := func() string {
		time.Sleep(300 * time.Millisecond)
		var s map[string]hexutil.Uint
		if err := c.Client().Call(&s, "txpool_status"); err != nil {
			panic(err)
		}
		return fmt.Sprintf("chạy được %d, chờ %d", s["pending"], s["queued"])
	}
	send := func(note string, nonce uint64, tip, cap int64, gas uint64) {
		to := mang.Bob
		tx := mang.Must(types.SignNewTx(key, signer, &types.DynamicFeeTx{ChainID: id, Nonce: nonce, GasTipCap: big.NewInt(tip * 1e7), GasFeeCap: big.NewInt(cap * 1e7), Gas: gas, To: &to, Value: big.NewInt(1)}))
		err := c.SendTransaction(ctx, tx)
		res := "nhận"
		if err != nil {
			res = err.Error()
		}
		fmt.Printf("%-34s nonce %d, phí %s/%s gwei: %s [%s]\n", note, nonce, f(tip), f(cap), res, status())
	}
	base := mang.Must(c.NonceAt(ctx, from, nil))
	send("nonce kế tiếp", base, 100, 1000, 21000)
	send("bỏ cách một nonce", base+2, 100, 1000, 21000)
	send("lấp chỗ trống", base+1, 100, 1000, 21000)
	send("thay thế, chỉ tăng 9%", base+1, 109, 1090, 21000)
	send("thay thế, chỉ tăng phí ưu tiên", base+1, 200, 1000, 21000)
	send("thay thế, tăng cả hai mức 10%", base+1, 110, 1100, 21000)
	send("phí ưu tiên lớn hơn phí tối đa", base+3, 300, 200, 21000)
	send("gas dưới mức nội tại", base+3, 100, 1000, 20999)
	send("gas trên trần EIP-7825", base+3, 100, 1000, 16777217)
	var content map[string]map[string]map[string]map[string]any
	if err := c.Client().Call(&content, "txpool_content"); err != nil {
		panic(err)
	}
	fmt.Println("danh sách chạy được:", len(content["pending"][from.Hex()]), "giao dịch; base fee", mang.Must(c.HeaderByNumber(ctx, nil)).BaseFee)
}

func f(x int64) string { return strconv.FormatFloat(float64(x)/100, 'g', -1, 64) }
