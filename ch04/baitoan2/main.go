// Số liệu cho bài toán về danh sách truy cập và giá sàn dữ liệu của chương 4.
package main

import (
	"bytes"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

var tip, cap = big.NewInt(2e9), big.NewInt(10e9)

// slot trả về vị trí của balanceOf[a] (ánh xạ ở slot 1).
func slot(a common.Address) common.Hash {
	return crypto.Keccak256Hash(common.LeftPadBytes(a[:], 32), common.LeftPadBytes([]byte{1}, 32))
}

func main() {
	n := mang.New()
	tk, bc := hopdong.NewToken(), hopdong.NewGoiNhieu()
	nonceA := uint64(0)
	sendA := func(to *common.Address, data []byte, al types.AccessList) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonceA, GasTipCap: tip, GasFeeCap: cap, Gas: 3e6, To: to, Data: data, AccessList: al})
		nonceA++
		return r
	}
	token := sendA(nil, append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...), nil).ContractAddress
	batch := sendA(nil, common.FromHex(hopdong.GoiNhieuMetaData.Bin), nil).ContractAddress
	// Lần chuyển đầu cho Bob và Carol để mọi slot số dư đều khác 0.
	sendA(&token, tk.PackTransfer(mang.Bob, big.NewInt(300)), nil)
	sendA(&token, tk.PackTransfer(mang.Carol, big.NewInt(1)), nil)

	fmt.Println("== 7a. gọi thẳng token: Alice chuyển 1 cho Bob")
	d := tk.PackTransfer(mang.Bob, big.NewInt(1))
	al := types.AccessList{{Address: token, StorageKeys: []common.Hash{slot(mang.Alice), slot(mang.Bob)}}}
	g0, g1 := sendA(&token, d, nil), sendA(&token, d, al)
	fmt.Println("không có danh sách", g0.GasUsed, "có danh sách", g1.GasUsed, "chênh", int64(g1.GasUsed)-int64(g0.GasUsed), "trạng thái", g0.Status, g1.Status)

	fmt.Println("== 7b. gọi gián tiếp qua mã ủy quyền của Bob: Bob chuyển 1 cho Carol")
	a := mang.Must(types.SignSetCode(mang.BobKey, types.SetCodeAuthorization{ChainID: *uint256.MustFromBig(n.ChainID), Address: batch}))
	n.Send(mang.AliceKey, &types.SetCodeTx{ChainID: uint256.MustFromBig(n.ChainID), Nonce: nonceA, GasTipCap: uint256.MustFromBig(tip), GasFeeCap: uint256.MustFromBig(cap), Gas: 100000, To: mang.Carol, AuthList: []types.SetCodeAuthorization{a}})
	nonceA++
	call := bc.PackExecute([]hopdong.GoiNhieuCall{{To: token, Value: new(big.Int), Data: tk.PackTransfer(mang.Carol, big.NewInt(1))}})
	al = types.AccessList{{Address: token, StorageKeys: []common.Hash{slot(mang.Bob), slot(mang.Carol)}}}
	var g [2]*types.Receipt
	for i, l := range []types.AccessList{nil, al} {
		_, g[i] = n.Send(mang.BobKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: uint64(1 + i), GasTipCap: tip, GasFeeCap: cap, Gas: 200000, To: &mang.Bob, Data: call, AccessList: l})
	}
	fmt.Println("không có danh sách", g[0].GasUsed, "có danh sách", g[1].GasUsed, "chênh", int64(g[1].GasUsed)-int64(g[0].GasUsed), "trạng thái", g[0].Status, g[1].Status)

	fmt.Println("== 8. giá sàn dữ liệu (gửi tới Carol, không có mã)")
	for _, c := range []struct{ nz, z int }{{0, 0}, {1000, 0}, {10000, 0}, {0, 10000}, {5000, 5000}} {
		data := append(bytes.Repeat([]byte{0xff}, c.nz), make([]byte, c.z)...)
		r := sendA(&mang.Carol, data, nil)
		t := 4*c.nz + c.z
		fmt.Printf("%5d byte khác 0, %5d byte 0: thẻ %5d, thường %6d, sàn %6d, biên nhận %6d\n", c.nz, c.z, t, 21000+4*t, 21000+10*t, r.GasUsed)
	}
	for _, x := range []struct {
		ten string
		r   *types.Receipt
		d   []byte
	}{{"transfer thẳng", g0, d}, {"qua mã ủy quyền", g[0], call}} {
		z := bytes.Count(x.d, []byte{0})
		t := 4*(len(x.d)-z) + z
		fmt.Printf("%s: %d byte, thẻ %d, sàn %d, đã dùng %d\n", x.ten, len(x.d), t, 21000+10*t, x.r.GasUsed)
	}
}
