// Chạy ba hàm của OpenZeppelin trên mạng thử và so với bản viết gọn của sách:
// safeTransfer, transferFrom của ERC-721, và permit của ERC-2612.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"
	"ethbook/thuvien"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

const src = `// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;
import "./contracts/token/ERC721/ERC721.sol";
import "./contracts/token/ERC20/extensions/ERC20Permit.sol";
import "./contracts/token/ERC20/utils/SafeERC20.sol";
contract N is ERC721("N", "N") { function mint(uint256 id) external { _mint(msg.sender, id); } }
contract P is ERC20Permit { constructor() ERC20("T", "T") ERC20Permit("T") { _mint(msg.sender, 1000); } }
contract A { function safe(IERC20 t, address to, uint256 v) external { SafeERC20.safeTransfer(t, to, v); } }`

func main() {
	ctx := context.Background()
	n := mang.New()
	bins := thuvien.Compile(src)
	nonce := uint64(0)
	send := func(to *common.Address, data []byte) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(20e9), Gas: 5e6, To: to, Data: data})
		nonce++
		return r
	}
	deploy := func(b []byte) common.Address { return send(nil, b).ContractAddress }
	call := func(to common.Address, data []byte) ([]byte, error) {
		return n.CallContract(ctx, ethereum.CallMsg{From: mang.Alice, To: &to, Data: data}, nil)
	}
	frame := func(r *types.Receipt, data []byte) uint64 { // gas của khung, đã trừ gas nội tại
		g := uint64(21000)
		for _, b := range data {
			g += 4
			if b != 0 {
				g += 12
			}
		}
		return r.GasUsed - g
	}

	fmt.Println("== safeTransfer")
	a, b := deploy(bins["A"]), deploy(common.FromHex(hopdong.ChuyenAnToanMetaData.Bin))
	cat := hopdong.NewChuyenAnToan()
	for _, t := range []struct {
		name string
		addr common.Address
	}{{"đúng chuẩn", deploy(common.FromHex(hopdong.TokenDungMetaData.Bin))}, {"không trả về gì", deploy(common.FromHex(hopdong.TokenKhongTraMetaData.Bin))},
		{"trả về false", deploy(common.FromHex(hopdong.TokenTraFalseMetaData.Bin))}, {"địa chỉ không có mã", common.HexToAddress("0xdead")}} {
		data := cat.PackSafe(t.addr, mang.Bob, big.NewInt(1))
		_, e1 := call(a, data)
		_, e2 := call(b, data)
		fmt.Printf("%-20s OpenZeppelin: thành công %v; hàm safe của sách: %v\n", t.name, e1 == nil, e2 == nil)
	}

	fmt.Println("== ERC-721, Alice chuyển số 1 trong hai đơn vị cho Bob")
	nf := hopdong.NewNft()
	for _, x := range []struct {
		name string
		bin  []byte
	}{{"OpenZeppelin", bins["N"]}, {"Nft của sách", common.FromHex(hopdong.NftMetaData.Bin)}} {
		c := deploy(x.bin)
		send(&c, nf.PackMint(big.NewInt(1)))
		send(&c, nf.PackMint(big.NewInt(2)))
		data := nf.PackTransferFrom(mang.Alice, mang.Bob, big.NewInt(1))
		r := send(&c, data)
		fmt.Printf("%-14s trạng thái %d, khung %d gas\n", x.name, r.Status, frame(r, data))
	}

	fmt.Println("== permit: Alice cho phép Bob, chữ ký EIP-712")
	gp := hopdong.NewGiayPhep()
	for _, x := range []struct {
		name string
		bin  []byte
	}{{"OpenZeppelin", bins["P"]}, {"GiayPhep", common.FromHex(hopdong.GiayPhepMetaData.Bin)}} {
		c := deploy(x.bin)
		dom := mang.Must(call(c, gp.PackDOMAINSEPARATOR()))
		sign := func(v, nonce int64) (uint8, [32]byte, [32]byte, *big.Int) {
			dl := big.NewInt(1 << 40)
			w := func(x *big.Int) []byte { return common.BigToHash(x).Bytes() }
			h := crypto.Keccak256(crypto.Keccak256([]byte("Permit(address owner,address spender,uint256 value,uint256 nonce,uint256 deadline)")),
				common.LeftPadBytes(mang.Alice[:], 32), common.LeftPadBytes(mang.Bob[:], 32), w(big.NewInt(v)), w(big.NewInt(nonce)), w(dl))
			s := mang.Must(crypto.Sign(crypto.Keccak256([]byte{0x19, 1}, dom, h), mang.AliceKey))
			return s[64] + 27, [32]byte(s[:32]), [32]byte(s[32:64]), dl
		}
		v, r, s, dl := sign(70, 0)
		data := gp.PackPermit(mang.Alice, mang.Bob, big.NewInt(70), dl, v, r, s)
		rc := send(&c, data)
		_, replay := call(c, data)
		_, zero := call(c, gp.PackPermit(common.Address{}, mang.Bob, big.NewInt(70), dl, 99, r, s))
		out := mang.Must(call(c, gp.PackAllowance(mang.Alice, mang.Bob)))
		fmt.Printf("%-14s trạng thái %d, hạn mức %d, khung %d gas; phát lại bị từ chối: %v; chủ là địa chỉ 0 bị từ chối: %v\n",
			x.name, rc.Status, new(big.Int).SetBytes(out), frame(rc, data), replay != nil, zero != nil)
	}
}
