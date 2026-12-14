// Một phiên JSON-RPC với một nút Geth chạy trong tiến trình: yêu cầu và phản hồi
// được gửi dưới dạng JSON thô qua HTTP và WebSocket, in nguyên văn.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/ethereum/go-ethereum/node"
	"github.com/ethereum/go-ethereum/params"
	"github.com/gorilla/websocket"
)

const (
	httpURL = "http://127.0.0.1:28545"
	wsURL   = "ws://127.0.0.1:28546"
)

// Chuỗi hex dài được rút gọn khi in để dòng không quá dài.
var hexDai = regexp.MustCompile(`0x[0-9a-fA-F]{72,}`)

func gon(s string) string {
	s = hexDai.ReplaceAllStringFunc(s, func(h string) string {
		return fmt.Sprintf("%s…%s (%d byte)", h[:18], h[len(h)-8:], (len(h)-2)/2)
	})
	// Phản hồi dài (khối, biên nhận) chỉ in phần đầu.
	if r := []rune(s); len(r) > 700 {
		return fmt.Sprintf("%s… (cắt bớt, tổng %d ký tự)", string(r[:330]), len(r))
	}
	return s
}

// goi gửi một thân HTTP và trả về mã trạng thái cùng thân phản hồi.
func goi(than string) string {
	resp := mang.Must(http.Post(httpURL, "application/json", strings.NewReader(than)))
	defer resp.Body.Close()
	out := mang.Must(io.ReadAll(resp.Body))
	fmt.Printf("--> %s\n<-- [HTTP %d] %s\n", gon(than), resp.StatusCode, gon(string(bytes.TrimSpace(out))))
	return string(out)
}

func ketQua(than string) string {
	var m struct{ Result string }
	mang.Must(0, json.Unmarshal([]byte(than), &m))
	return m.Result
}

func main() {
	ctx := context.Background()
	eth100 := new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether))
	alloc := types.GenesisAlloc{mang.Alice: {Balance: eth100}, mang.Bob: {Balance: eth100}}
	// Cùng cấu hình với gói mang, thêm hai cổng JSON-RPC với ba không gian tên
	// mà lệnh geth bật mặc định.
	n := simulated.NewBackend(alloc, func(nc *node.Config, c *ethconfig.Config) {
		g := *c.Genesis
		conf := *g.Config
		conf.AmsterdamTime, conf.BogotaTime = nil, nil
		g.Config = &conf
		c.Genesis = &g
		nc.HTTPHost, nc.HTTPPort, nc.HTTPModules = "127.0.0.1", 28545, []string{"net", "web3", "eth"}
		nc.WSHost, nc.WSPort, nc.WSModules = "127.0.0.1", 28546, []string{"net", "web3", "eth"}
	})
	defer n.Close()
	cl := n.Client()
	chainID := mang.Must(cl.ChainID(ctx))
	alice := bind.NewKeyedTransactor(mang.AliceKey, chainID)
	tk := hopdong.NewToken()
	token, _, err := bind.DeployContract(alice, common.FromHex(hopdong.TokenMetaData.Bin), cl, tk.PackConstructor(big.NewInt(1000)))
	mang.Must(0, err)
	n.Commit()
	fmt.Println("Alice", mang.Alice, "| Bob", mang.Bob, "| hợp đồng token", token)

	fmt.Println("\n== 1. Lời gọi đơn ==")
	goi(`{"jsonrpc":"2.0","id":1,"method":"eth_chainId","params":[]}`)
	goi(`{"jsonrpc":"2.0","id":"a-2","method":"eth_getTransactionCount","params":["` + mang.Alice.Hex() + `","pending"]}`)
	goi(`{"jsonrpc":"2.0","id":3,"method":"eth_getBalance","params":["` + mang.Bob.Hex() + `","latest"]}`)
	goi(`{"jsonrpc":"2.0","id":4,"method":"rpc_modules","params":[]}`)

	fmt.Println("\n== 2. Một lô bốn lời gọi ==")
	data := tk.PackTransfer(mang.Bob, big.NewInt(70))
	callObj := fmt.Sprintf(`{"from":"%s","to":"%s","data":"%s"}`, mang.Alice.Hex(), token.Hex(), hexutil.Encode(data))
	lo := goi(`[{"jsonrpc":"2.0","id":10,"method":"eth_getTransactionCount","params":["` + mang.Alice.Hex() + `","pending"]},` +
		`{"jsonrpc":"2.0","id":11,"method":"eth_estimateGas","params":[` + callObj + `]},` +
		`{"jsonrpc":"2.0","id":12,"method":"eth_maxPriorityFeePerGas","params":[]},` +
		`{"jsonrpc":"2.0","id":13,"method":"eth_getBlockByNumber","params":["latest",false]}]`)
	var kq []struct {
		ID     int
		Result json.RawMessage
	}
	mang.Must(0, json.Unmarshal([]byte(lo), &kq))
	var nonce, gas hexutil.Uint64
	var tip hexutil.Big
	var head struct {
		Number        hexutil.Uint64
		BaseFeePerGas *hexutil.Big
	}
	for _, r := range kq {
		switch r.ID {
		case 10:
			mang.Must(0, json.Unmarshal(r.Result, &nonce))
		case 11:
			mang.Must(0, json.Unmarshal(r.Result, &gas))
		case 12:
			mang.Must(0, json.Unmarshal(r.Result, &tip))
		case 13:
			mang.Must(0, json.Unmarshal(r.Result, &head))
		}
	}
	b := head.BaseFeePerGas.ToInt()
	feeCap := new(big.Int).Add(new(big.Int).Mul(b, big.NewInt(2)), tip.ToInt())
	fmt.Printf("    đọc được: nonce %d, gas %d, phí ưu tiên %d, khối %d có base fee %d; chọn F = 2b + t = %d\n",
		nonce, gas, tip.ToInt(), head.Number, b, feeCap)

	fmt.Println("\n== 3. Các lỗi ==")
	goi(`{"jsonrpc":"2.0","id":20,"method":"eth_khongCo","params":[]}`)
	goi(`{"jsonrpc":"2.0","id":21,"method":"txpool_status","params":[]}`)
	goi(`{"jsonrpc":"2.0","id":22,"method":"eth_getBalance","params":["0x1234","latest"]}`)
	goi(`{"jsonrpc":"2.0","id":23,"method":"eth_getBlockByNumber","params":["0x01",false]}`)
	goi(`{"jsonrpc":"2.0","id":24,"method":"eth_chainId","params":[}`)
	goi(`{"id":25,"params":[]}`)
	goi(`[]`)
	// Lô có một lời gọi đúng, một lời gọi sai và một thông báo không có id.
	goi(`[{"jsonrpc":"2.0","id":32,"method":"eth_blockNumber"},{"jsonrpc":"2.0","id":33,"method":"eth_khongCo"},{"jsonrpc":"2.0","method":"eth_blockNumber"}]`)
	goi(`{"jsonrpc":"2.0","id":26,"method":"eth_subscribe","params":["newHeads"]}`)
	// Lời gọi bị hợp đồng hoàn tác: Bob chưa có token mà chuyển 5 token.
	revertObj := fmt.Sprintf(`{"from":"%s","to":"%s","data":"%s"}`, mang.Bob.Hex(), token.Hex(),
		hexutil.Encode(tk.PackTransfer(mang.Alice, big.NewInt(5))))
	goi(`{"jsonrpc":"2.0","id":27,"method":"eth_call","params":[` + revertObj + `,"latest"]}`)

	signer := types.LatestSignerForChainID(chainID)
	ky := func(inner types.TxData) string {
		tx := mang.Must(types.SignNewTx(mang.AliceKey, signer, inner))
		return hexutil.Encode(mang.Must(tx.MarshalBinary()))
	}
	gui := func(id int, raw string) string {
		return goi(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"eth_sendRawTransaction","params":["%s"]}`, id, raw))
	}
	// nonce 0 đã dùng cho giao dịch triển khai.
	gui(28, ky(&types.DynamicFeeTx{ChainID: chainID, Nonce: 0, GasTipCap: tip.ToInt(), GasFeeCap: feeCap, Gas: 21000, To: &mang.Bob}))
	// Phí tối đa 1000 gwei với 2 triệu gas là 2 ETH, vượt mức trần 1 ETH của nút.
	gui(29, ky(&types.DynamicFeeTx{ChainID: chainID, Nonce: uint64(nonce), GasTipCap: tip.ToInt(),
		GasFeeCap: big.NewInt(1000 * params.GWei), Gas: 2_000_000, To: &mang.Bob}))
	// Giao dịch loại 0 ký theo quy tắc trước EIP-155, không có chain_id.
	cu := mang.Must(types.SignNewTx(mang.AliceKey, types.HomesteadSigner{}, &types.LegacyTx{
		Nonce: uint64(nonce), GasPrice: feeCap, Gas: 21000, To: &mang.Bob}))
	gui(30, hexutil.Encode(mang.Must(cu.MarshalBinary())))
	gui(31, "0x02f8b0")

	fmt.Println("\n== 4. Đăng ký newHeads qua WebSocket, gửi giao dịch, chờ khối ==")
	ws, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	mang.Must(0, err)
	defer ws.Close()
	wsGui := func(s string) {
		fmt.Println("ws --> " + s)
		mang.Must(0, ws.WriteMessage(websocket.TextMessage, []byte(s)))
	}
	wsNhan := func() string {
		ws.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, m, err := ws.ReadMessage()
		mang.Must(0, err)
		return string(m)
	}
	wsGui(`{"jsonrpc":"2.0","id":40,"method":"eth_subscribe","params":["newHeads"]}`)
	fmt.Println("ws <-- " + wsNhan())

	raw := ky(&types.DynamicFeeTx{ChainID: chainID, Nonce: uint64(nonce), GasTipCap: tip.ToInt(), GasFeeCap: feeCap,
		Gas: uint64(gas), To: &token, Data: data})
	hash := ketQua(gui(41, raw))
	goi(`{"jsonrpc":"2.0","id":42,"method":"eth_getTransactionReceipt","params":["` + hash + `"]}`)
	goi(`{"jsonrpc":"2.0","id":43,"method":"eth_getTransactionCount","params":["` + mang.Alice.Hex() + `","latest"]}`)
	goi(`{"jsonrpc":"2.0","id":44,"method":"eth_getTransactionCount","params":["` + mang.Alice.Hex() + `","pending"]}`)
	gui(45, raw)

	n.Commit()
	// Thông báo: in các trường chính của header.
	tb := wsNhan()
	var thongBao struct {
		Method string
		Params struct {
			Subscription string
			Result       map[string]any
		}
	}
	mang.Must(0, json.Unmarshal([]byte(tb), &thongBao))
	r := thongBao.Params.Result
	fmt.Println("ws <-- " + gon(tb))
	fmt.Printf("    thông báo %d byte: method %s, subscription %s\n       result: number %v, hash %v, parentHash %v,\n       gasUsed %v, baseFeePerGas %v, và %d trường khác\n",
		len(tb), thongBao.Method, thongBao.Params.Subscription, r["number"], r["hash"], r["parentHash"], r["gasUsed"], r["baseFeePerGas"], len(r)-5)

	bn := goi(`{"jsonrpc":"2.0","id":46,"method":"eth_getTransactionReceipt","params":["` + hash + `"]}`)
	var rc struct {
		Result map[string]any
	}
	mang.Must(0, json.Unmarshal([]byte(bn), &rc))
	fmt.Printf("    biên nhận %d byte: blockNumber %v, status %v, gasUsed %v, effectiveGasPrice %v, type %v, số log %d\n",
		len(bn), rc.Result["blockNumber"], rc.Result["status"], rc.Result["gasUsed"], rc.Result["effectiveGasPrice"],
		rc.Result["type"], len(rc.Result["logs"].([]any)))

	fmt.Println("\n== 5. Tham số khối ==")
	for i, the := range []string{"earliest", "finalized", "safe", "latest", "pending", "0x2", "0x63"} {
		than := goi(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"eth_getBlockByNumber","params":["%s",false]}`, 50+i, the))
		var blk struct {
			Result map[string]any
		}
		mang.Must(0, json.Unmarshal([]byte(than), &blk))
		if blk.Result != nil {
			fmt.Printf("    %-9s -> khối %v, hash %v\n", the, blk.Result["number"], blk.Result["hash"])
		}
	}
	balObj := func(id int, khoi string) {
		goi(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"eth_call","params":[{"to":"%s","data":"%s"},%s]}`, id, token.Hex(),
			hexutil.Encode(tk.PackBalanceOf(mang.Bob)), khoi))
	}
	balObj(60, `"0x1"`)
	balObj(61, `"latest"`)
	h2 := mang.Must(cl.HeaderByNumber(ctx, big.NewInt(2))).Hash()
	balObj(62, `{"blockHash":"`+h2.Hex()+`"}`)

	wsGui(`{"jsonrpc":"2.0","id":63,"method":"eth_unsubscribe","params":["` + thongBao.Params.Subscription + `"]}`)
	fmt.Println("ws <-- " + wsNhan())
}
