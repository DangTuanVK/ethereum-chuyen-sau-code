// So sánh gas đã dùng với giới hạn gas nhỏ nhất để giao dịch thành công.
package main

import (
	"bytes"
	"context"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	nonce := uint64(0)
	send := func(to *common.Address, data []byte, gas uint64) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: gas, To: to, Data: data})
		nonce++
		return r
	}
	tk := hopdong.NewToken()
	token := send(nil, append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...), 2e6).ContractAddress
	rt := common.FromHex("5f358060f81c9060f01c60ff16" + "5b" + "8015601d57" + "81815560019003600d56" + "5b00")
	xoa := send(nil, append(common.FromHex(fmt.Sprintf("60%02x8060095f395ff3", len(rt))), rt...), 1e6).ContractAddress
	// Hợp đồng gọi L (tính tổng, n = 961) và hoàn tác nếu lời gọi thất bại.
	sum := common.FromHex("5f5f355b801560145780910190600190036003565b505f5260205ff3")
	L := send(nil, append(common.FromHex("601c8060095f395ff3"), sum...), 1e6).ContractAddress
	mc := append(append(common.FromHex("6103c15f52"+"5f5f60205f5f73"), L[:]...), common.FromHex("5af1"+"602857"+"5f5ffd"+"5b00")...)
	goi := send(nil, append(common.FromHex(fmt.Sprintf("60%02x8060095f395ff3", len(mc))), mc...), 1e6).ContractAddress

	// least tìm giới hạn nhỏ nhất bằng eth_call với gas cho trước.
	least := func(m ethereum.CallMsg) uint64 {
		lo, hi := uint64(20999), uint64(2_000_000)
		for lo+1 < hi {
			mid := (lo + hi) / 2
			m.Gas = mid
			if _, err := n.CallContract(ctx, m, nil); err != nil {
				lo = mid
			} else {
				hi = mid
			}
		}
		return hi
	}
	for _, c := range []struct {
		name string
		to   common.Address
		data []byte
		pre  []byte
	}{
		{"chuyển ETH", mang.Bob, nil, nil},
		{"chuyển 70 token", token, tk.PackTransfer(mang.Bob, big.NewInt(70)), nil},
		{"xóa 5 slot", xoa, []byte{0, 5}, []byte{1, 5}},
		{"xóa 5 slot, 1000 byte thừa", xoa, append([]byte{0, 5}, bytes.Repeat([]byte{0xff}, 1000)...), []byte{1, 5}},
		{"gọi hợp đồng con cần 50015 gas", goi, nil, nil},
	} {
		if c.pre != nil {
			send(&c.to, c.pre, 1e6)
		}
		m := ethereum.CallMsg{From: mang.Alice, To: &c.to, Data: c.data}
		min := least(m)
		est := mang.Must(n.EstimateGas(ctx, m))
		r := send(&c.to, c.data, min)
		fmt.Printf("%-32s giới hạn nhỏ nhất %6d, EstimateGas %6d, biên nhận %6d, trạng thái %d\n", c.name, min, est, r.GasUsed, r.Status)
	}
}
