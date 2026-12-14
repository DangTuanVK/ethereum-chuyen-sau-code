// Số liệu cho mục bài toán có lời giải của chương 7.
package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func sel(s string) []byte { return crypto.Keccak256([]byte(s))[:4] }

func main() {
	ctx := context.Background()
	fmt.Println("== mã hóa execute với hai lời gọi")
	gn, tk := hopdong.NewGoiNhieu(), hopdong.NewToken()
	token := crypto.CreateAddress(mang.Alice, 0)
	d := gn.PackExecute([]hopdong.GoiNhieuCall{
		{To: token, Value: new(big.Int), Data: tk.PackTransfer(mang.Carol, big.NewInt(5))},
		{To: mang.Alice, Value: big.NewInt(1000), Data: nil},
	})
	fmt.Printf("%d byte, chọn hàm %x = %x\n", len(d), d[:4], sel("execute((address,uint256,bytes)[])"))
	for i := 4; i < len(d); i += 32 {
		fmt.Printf("  %03x %x\n", i-4, d[i:min(i+32, len(d))])
	}

	fmt.Println("== trùng bộ chọn hàm")
	fmt.Printf("%x %x\n", sel("burn(uint256)"), sel("collate_propagate_storage(bytes16)"))
	seen := map[uint32]uint64{}
	for k := uint64(0); ; k++ {
		h := binary.BigEndian.Uint32(sel(fmt.Sprintf("g%d()", k)))
		if j, ok := seen[h]; ok {
			fmt.Printf("cặp trùng đầu tiên trong g0(), g1(), ...: g%d() và g%d(), %08x\n", j, k, h)
			break
		}
		seen[h] = k
	}

	fmt.Println("== đuôi siêu dữ liệu của mã Token")
	n := mang.New()
	_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: 3e6, Data: append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...)})
	code := mang.Must(n.CodeAt(ctx, r.ContractAddress, nil))
	l := int(binary.BigEndian.Uint16(code[len(code)-2:]))
	fmt.Printf("mã %d byte, độ dài CBOR %d, phần CBOR %x\n", len(code), l, code[len(code)-2-l:len(code)-2])

	fmt.Println("== ủy nhiệm")
	nonce := uint64(1)
	send := func(to *common.Address, data []byte) *types.Receipt {
		_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: 3e6, To: to, Data: data})
		nonce++
		return r
	}
	impl := send(nil, common.FromHex(hopdong.BoDemMetaData.Bin)).ContractAddress
	px := send(nil, append(common.FromHex(hopdong.UyNhiemMetaData.Bin), hopdong.NewUyNhiem().PackConstructor(impl)...)).ContractAddress
	bd := hopdong.NewBoDem()
	for i := 0; i < 3; i++ {
		send(&px, bd.PackIncrement())
	}
	r1, r2 := send(&px, bd.PackIncrement()), (*types.Receipt)(nil)
	send(&impl, bd.PackIncrement())
	r2 = send(&impl, bd.PackIncrement())
	slot := common.BigToHash(new(big.Int).Sub(crypto.Keccak256Hash([]byte("eip1967.proxy.implementation")).Big(), big.NewInt(1)))
	at := func(a common.Address, h common.Hash) *big.Int {
		return new(big.Int).SetBytes(mang.Must(n.StorageAt(ctx, a, h, nil)))
	}
	fmt.Println("slot ERC-1967", slot, "chứa", common.BigToAddress(at(px, slot)), "impl", impl)
	fmt.Println("bộ đếm ở ủy nhiệm", at(px, common.Hash{}), "ở hợp đồng logic", at(impl, common.Hash{}), "| gas qua ủy nhiệm", r1.GasUsed, "gọi thẳng", r2.GasUsed)

	fmt.Println("== slot của allowance[Alice][Shop] và pending[Alice]")
	w := func(x int64) []byte { return common.LeftPadBytes(big.NewInt(x).Bytes(), 32) }
	shop := crypto.CreateAddress(mang.Alice, 1)
	in := crypto.Keccak256(common.LeftPadBytes(mang.Alice[:], 32), w(2))
	fmt.Printf("trong %x\nngoài %x\n", in, crypto.Keccak256(common.LeftPadBytes(shop[:], 32), in))
	o := crypto.Keccak256Hash(w(0)).Big()
	fmt.Printf("orders[0] ở %x, orders[3].token ở %x\n", o, new(big.Int).Add(o, big.NewInt(3*2+1)))
}
