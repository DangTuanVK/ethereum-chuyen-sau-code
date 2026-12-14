// Đọc token của giao dịch ở chương 1 trên mạng chính bằng eth_call và giải mã bằng tay.
// Dùng: tokenthat <URL RPC>
package main

import (
	"context"
	"fmt"
	"math/big"
	"os"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	ctx := context.Background()
	c := mang.Must(ethclient.Dial(os.Args[1]))
	token := common.HexToAddress("0x57e114B691Db790C35207b2e685D4A43181e6061")
	call := func(sig string, args ...[]byte) []byte {
		d := crypto.Keccak256([]byte(sig))[:4]
		for _, a := range args {
			d = append(d, common.LeftPadBytes(a, 32)...)
		}
		return mang.Must(c.CallContract(ctx, ethereum.CallMsg{To: &token, Data: d}, nil))
	}
	tk := hopdong.NewToken()
	for _, s := range []string{"name()", "symbol()", "decimals()", "totalSupply()"} {
		fmt.Printf("%-14s %x\n", s, call(s))
	}
	fmt.Println("name", mang.Must(tk.UnpackName(call("name()"))), "| symbol", mang.Must(tk.UnpackSymbol(call("symbol()"))), "| decimals", mang.Must(tk.UnpackDecimals(call("decimals()"))))
	who := common.HexToAddress("0x0D48D1012B33500F7fBd0C620884c2b79B3387C1")
	fmt.Println("số dư người nhận", new(big.Int).SetBytes(call("balanceOf(address)", who[:])))
	fmt.Println("độ dài mã", len(mang.Must(c.CodeAt(ctx, token, nil))), "khối", mang.Must(c.BlockNumber(ctx)))
	slot := common.HexToHash("0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc")
	fmt.Printf("slot ERC-1967: %x\n", mang.Must(c.StorageAt(ctx, token, slot, nil)))
}
