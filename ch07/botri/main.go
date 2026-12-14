// Đọc lưu trữ của BoTri và tính vị trí các slot theo quy tắc của Solidity.
package main

import (
	"context"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func w(n int64) []byte { return common.LeftPadBytes(big.NewInt(n).Bytes(), 32) }

func main() {
	n := mang.New()
	bt := hopdong.NewBoTri()
	_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: 3e6, Data: append(common.FromHex(hopdong.BoTriMetaData.Bin), bt.PackConstructor(mang.Alice, mang.Bob)...)})
	if r.Status != 1 {
		panic("triển khai thất bại")
	}
	get := func(h common.Hash) []byte {
		return mang.Must(n.StorageAt(context.Background(), r.ContractAddress, h, nil))
	}
	show := func(name string, h common.Hash) { fmt.Printf("%-22s %x\n   = %x\n", name, h, get(h)) }
	for i := int64(0); i <= 9; i++ {
		fmt.Printf("slot %d  %x\n", i, get(common.BytesToHash(w(i))))
	}
	// Mảng động ở slot 2: dữ liệu bắt đầu ở keccak(2), mỗi slot bốn phần tử uint64.
	base := crypto.Keccak256Hash(w(2))
	show("list[0..3]", base)
	show("list[4]", common.BigToHash(new(big.Int).Add(base.Big(), big.NewInt(1))))
	// Ánh xạ lồng nhau ở slot 3.
	in := crypto.Keccak256(common.LeftPadBytes(mang.Alice[:], 32), w(3))
	show("nested[Alice][Bob]", crypto.Keccak256Hash(common.LeftPadBytes(mang.Bob[:], 32), in))
	// Chuỗi dài ở slot 5.
	ls := crypto.Keccak256Hash(w(5))
	show("long, 32 byte đầu", ls)
	show("long, phần sau", common.BigToHash(new(big.Int).Add(ls.Big(), big.NewInt(1))))
	fmt.Println("độ dài chuỗi dài:", len("Ethereum chuyen sau: tu giao dich den dong thuan"), "; chuỗi ngắn:", len("Token Sach"))
	fmt.Println("gas triển khai", r.GasUsed)
}
