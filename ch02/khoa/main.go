// Khóa, địa chỉ, chữ ký và khôi phục người gửi với gói crypto của Geth.
package main

import (
	"context"
	"crypto/sha3"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	fmt.Printf("Keccak-256(\"\") = %x\n", crypto.Keccak256(nil))
	fmt.Printf("SHA3-256(\"\")   = %x\n", sha3.Sum256(nil))

	// Khóa mẫu công khai trong EIP-155, không dùng để giữ tài sản.
	key := must(crypto.HexToECDSA("4646464646464646464646464646464646464646464646464646464646464646"))
	pub := crypto.FromECDSAPub(&key.PublicKey)
	h := crypto.Keccak256(pub[1:])
	addr := crypto.PubkeyToAddress(key.PublicKey)
	fmt.Printf("khóa công khai = %x\nbăm            = %x\nđịa chỉ        = %s\n", pub, h, addr)
	fmt.Println("hợp đồng tạo ở nonce 0, 1:", crypto.CreateAddress(addr, 0), crypto.CreateAddress(addr, 1))

	digest := crypto.Keccak256([]byte("Alice"))
	sig := must(crypto.Sign(digest, key))
	fmt.Printf("hash  = %x\nr = %x\ns = %x\nv = %d\n", digest, sig[:32], sig[32:64], sig[64])
	fmt.Println("khôi phục đúng:", crypto.PubkeyToAddress(*must(crypto.SigToPub(digest, sig))) == addr)
	// Chữ ký đối: s' = n - s, v' = 1 - v khôi phục cùng địa chỉ.
	n := crypto.S256().Params().N
	s2 := new(big.Int).Sub(n, new(big.Int).SetBytes(sig[32:64]))
	alt := append(append(append([]byte{}, sig[:32]...), common.LeftPadBytes(s2.Bytes(), 32)...), 1-sig[64])
	fmt.Println("chữ ký đối cho cùng địa chỉ:", crypto.PubkeyToAddress(*must(crypto.SigToPub(digest, alt))) == addr)
	fmt.Println("giao dịch chấp nhận chữ ký đối:", crypto.ValidateSignatureValues(alt[64], new(big.Int).SetBytes(alt[:32]), s2, true))
	low := strings.ToLower(addr.Hex()[2:])
	fmt.Printf("ERC-55: %s\n  băm:  %x\n", low, crypto.Keccak256([]byte(low))[:20])
	const rounds = 2000
	start := time.Now()
	for i := 0; i < rounds; i++ {
		crypto.Ecrecover(digest, sig)
	}
	fmt.Println("một lần khôi phục khóa:", (time.Since(start) / rounds).Round(time.Microsecond))
	if len(os.Args) < 3 {
		return
	}
	// Giao dịch thật của chương 1.
	c := must(ethclient.Dial(os.Args[1]))
	tx, _, err := c.TransactionByHash(context.Background(), common.HexToHash(os.Args[2]))
	if err != nil {
		log.Fatal(err)
	}
	raw := must(tx.MarshalBinary())
	v, r, s := tx.RawSignatureValues()
	signer := types.LatestSignerForChainID(tx.ChainId())
	fmt.Printf("giao dịch thật: %d byte\n%x\n", len(raw), raw)
	fmt.Printf("hash = %x khớp %v\nhash để ký = %x\n", crypto.Keccak256(raw), crypto.Keccak256Hash(raw) == tx.Hash(), signer.Hash(tx))
	fmt.Printf("v=%v\nr=%x\ns=%x\nngười gửi = %s\n", v, r, s, must(types.Sender(signer, tx)))
}
