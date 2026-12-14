// Ba loại token, ERC-721 tối giản và thứ tự kế thừa.
package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	alice := bind.NewKeyedTransactor(mang.AliceKey, n.ChainID)
	deploy := func(bin string) common.Address {
		a, _, err := bind.DeployContract(alice, common.FromHex(bin), n, nil)
		mang.Must(0, err)
		n.Commit()
		return a
	}
	cat := hopdong.NewChuyenAnToan()
	c := deploy(hopdong.ChuyenAnToanMetaData.Bin)
	for _, t := range []struct {
		name string
		addr common.Address
	}{
		{"đúng chuẩn", deploy(hopdong.TokenDungMetaData.Bin)},
		{"không trả về gì", deploy(hopdong.TokenKhongTraMetaData.Bin)},
		{"trả về false", deploy(hopdong.TokenTraFalseMetaData.Bin)},
		{"địa chỉ không có mã", common.HexToAddress("0xdead")},
	} {
		for _, f := range []struct {
			name string
			data []byte
		}{{"direct", cat.PackDirect(t.addr, mang.Bob, big.NewInt(1))}, {"safe", cat.PackSafe(t.addr, mang.Bob, big.NewInt(1))}} {
			out, err := n.CallContract(ctx, ethereum.CallMsg{From: mang.Alice, To: &c, Data: f.data}, nil)
			var de rpc.DataError
			res := fmt.Sprintf("thành công, trả về %d byte", len(out))
			if len(out) == 32 {
				res += fmt.Sprintf(" = %d", out[31])
			}
			if errors.As(err, &de) {
				res = fmt.Sprintf("hoàn tác, dữ liệu %v", de.ErrorData())
			} else if err != nil {
				res = "hoàn tác: " + err.Error()
			}
			fmt.Printf("%-22s %-7s %s\n", t.name, f.name, res)
		}
	}

	fmt.Println("== ERC-721")
	nf := hopdong.NewNft()
	a := deploy(hopdong.NftMetaData.Bin)
	nft := nf.Instance(n, a)
	tx := func(name string, o *bind.TransactOpts, data []byte) {
		t, err := bind.Transact(nft, o, data)
		mang.Must(0, err)
		n.Commit()
		r := mang.Must(n.TransactionReceipt(ctx, t.Hash()))
		g0 := uint64(21000)
		for _, b := range data {
			if b == 0 {
				g0 += 4
			} else {
				g0 += 16
			}
		}
		fmt.Printf("%-34s gas %6d, nội tại %5d, khung trừ hoàn %6d, %d chủ đề, trạng thái %d\n", name, r.GasUsed, g0, r.GasUsed-g0, len(r.Logs[0].Topics), r.Status)
	}
	bob := bind.NewKeyedTransactor(mang.BobKey, n.ChainID)
	one, two := big.NewInt(1), big.NewInt(2)
	tx("Alice tạo số 1", alice, nf.PackMint(one))
	tx("Alice tạo số 2", alice, nf.PackMint(two))
	tx("chuyển số 1 cho Bob (lần đầu)", alice, nf.PackTransferFrom(mang.Alice, mang.Bob, one))
	tx("Alice cho phép Bob lấy số 2", alice, nf.PackApprove(mang.Bob, two))
	tx("Bob lấy số 2", bob, nf.PackTransferFrom(mang.Alice, mang.Bob, two))
	fmt.Println("chủ số 2:", mang.Must(bind.Call(nft, nil, nf.PackOwnerOf(two), nf.UnpackOwnerOf)) == mang.Bob)

	k := hopdong.NewCuoi()
	ka := deploy(hopdong.CuoiMetaData.Bin)
	out := mang.Must(n.CallContract(ctx, ethereum.CallMsg{To: &ka, Data: k.PackPath()}, nil))
	fmt.Println("== thứ tự kế thừa:", mang.Must(k.UnpackPath(out)))
	fmt.Printf("kết quả trả về %d byte: %x\n", len(out), out)
	_ = types.Receipt{}
}
