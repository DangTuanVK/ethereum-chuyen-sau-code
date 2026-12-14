// Theo dõi sự kiện Transfer của hợp đồng Token qua eth_subscribe, kể cả khi
// chuỗi đổi nhánh: nhật ký của khối bị gỡ được báo lại với removed = true.
package main

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	alice := bind.NewKeyedTransactor(mang.AliceKey, n.ChainID)
	tk := hopdong.NewToken()
	addr, _, err := bind.DeployContract(alice, common.FromHex(hopdong.TokenMetaData.Bin), n, tk.PackConstructor(big.NewInt(1000)))
	mang.Must(0, err)
	n.Commit()
	token := tk.Instance(n, addr)

	// Đăng ký nhận nhật ký của hợp đồng: lệnh eth_subscribe với tham số "logs".
	logs := make(chan types.Log, 16)
	sub := mang.Must(n.SubscribeFilterLogs(ctx, ethereum.FilterQuery{Addresses: []common.Address{addr}}, logs))
	defer sub.Unsubscribe()

	var start time.Time
	wait := func(k int) {
		for i := 0; i < k; i++ {
			select {
			case l := <-logs:
				ev := mang.Must(tk.UnpackTransferEvent(&l))
				fmt.Printf("  +%4d µs  khối %d %x  removed=%-5v  Transfer(%s -> %s, %d)\n",
					time.Since(start).Microseconds(), l.BlockNumber, l.BlockHash[:4], l.Removed,
					ten(ev.From), ten(ev.To), ev.Value)
			case <-time.After(2 * time.Second):
				fmt.Println("  hết thời gian chờ")
				return
			}
		}
	}
	goc := mang.Must(n.HeaderByNumber(ctx, nil)).Hash()

	fmt.Println("1. Alice chuyển 70 token cho Bob, khối 2 được tạo:")
	_, err = bind.Transact(token, alice, tk.PackTransfer(mang.Bob, big.NewInt(70)))
	mang.Must(0, err)
	start = time.Now()
	n.Commit()
	wait(1)

	fmt.Println("2. Đổi nhánh: lớp đồng thuận đưa đầu chuỗi về khối 1, khối 2 bị gỡ:")
	start = time.Now()
	mang.Must(0, n.Fork(goc))
	wait(2)

	fmt.Println("3. Khối 2 mới trên khối 1; lệnh chuyển đã trở lại hàng đợi nên vào khối này:")
	start = time.Now()
	n.Commit()
	wait(1)
	h := mang.Must(n.HeaderByNumber(ctx, nil))
	bal := func(a common.Address) *big.Int {
		return mang.Must(bind.Call(token, nil, tk.PackBalanceOf(a), tk.UnpackBalanceOf))
	}
	fmt.Printf("đầu chuỗi: khối %d; số dư token: Alice %d, Bob %d\n", h.Number, bal(mang.Alice), bal(mang.Bob))
}

func ten(a common.Address) string {
	switch a {
	case mang.Alice:
		return "Alice"
	case mang.Bob:
		return "Bob"
	}
	return a.Hex()[:8]
}
