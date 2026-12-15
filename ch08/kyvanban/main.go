// Ký văn bản theo EIP-191 phiên bản 0x45 (personal_sign) bằng hàm của Geth,
// và kiểm tra rằng dữ liệu được ký không giải mã được thành một giao dịch.
package main

import (
	"fmt"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

func main() {
	data := []byte("Đăng nhập vào ví dụ của sách, nonce 7")
	hash, msg := accounts.TextAndHash(data)
	fmt.Printf("văn bản %d byte; dữ liệu được băm %d byte, bắt đầu bằng %x\n", len(data), len(msg), []byte(msg)[:4])
	fmt.Printf("hash EIP-191: %x\n", hash)
	fmt.Printf("Keccak của văn bản gốc: %x\n", crypto.Keccak256(data))

	sig := mang.Must(crypto.Sign(hash, mang.AliceKey))
	pub := mang.Must(crypto.SigToPub(hash, sig))
	fmt.Printf("chữ ký %d byte; khôi phục được địa chỉ Alice: %v\n", len(sig), crypto.PubkeyToAddress(*pub) == mang.Alice)
	other, _ := accounts.TextAndHash([]byte("Đăng nhập vào ví dụ của sách, nonce 8"))
	pub2 := mang.Must(crypto.SigToPub(other, sig))
	fmt.Printf("cùng chữ ký trên văn bản nonce 8 cho địa chỉ Alice: %v\n", crypto.PubkeyToAddress(*pub2) == mang.Alice)

	// Dữ liệu được ký không phải một giao dịch hay một giá trị RLP duy nhất.
	var tx types.Transaction
	fmt.Println("giải mã thành giao dịch:", tx.UnmarshalBinary([]byte(msg)))
	k, content, rest, err := rlp.Split([]byte(msg))
	fmt.Printf("giá trị RLP đầu tiên: loại %v, nội dung %x, còn lại %d byte, lỗi %v\n", k, content, len(rest), err)
	var v []byte
	fmt.Println("giải mã thành một giá trị RLP duy nhất:", rlp.DecodeBytes([]byte(msg), &v))
}
