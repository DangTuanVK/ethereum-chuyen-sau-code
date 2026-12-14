// Hình thành một giao dịch loại 2 từng bước, không dùng hàm tiện ích: lấy nonce,
// lập dữ liệu gọi, ước lượng gas, chọn phí, tính hash để ký, ký, mã hóa, gửi.
package main

import (
	"bytes"
	"context"
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
)

func main() {
	ctx := context.Background()
	n := mang.New()
	alice := bind.NewKeyedTransactor(mang.AliceKey, n.ChainID)
	tk := hopdong.NewToken()
	token, _, err := bind.DeployContract(alice, common.FromHex(hopdong.TokenMetaData.Bin), n, tk.PackConstructor(big.NewInt(1000)))
	mang.Must(0, err)
	n.Commit()
	fmt.Println("ý định: Alice chuyển 70 token cho Bob; hợp đồng", token)

	// 1. nonce: số giao dịch Alice đã gửi, kể cả giao dịch còn trong hàng đợi.
	nonce := mang.Must(n.PendingNonceAt(ctx, mang.Alice))
	fmt.Println("1. nonce                 ", nonce)

	// 2. dữ liệu gọi: bộ chọn hàm và hai tham số, mỗi tham số 32 byte.
	data := tk.PackTransfer(mang.Bob, big.NewInt(70))
	fmt.Printf("2. dữ liệu gọi            %d byte: %x %x... %x\n", len(data), data[:4], data[4:20], data[36+28:])

	// 3. giới hạn gas: nút chạy thử giao dịch trên trạng thái hiện tại.
	gas := mang.Must(n.EstimateGas(ctx, ethereum.CallMsg{From: mang.Alice, To: &token, Data: data}))
	fmt.Println("3. gas ước lượng         ", gas)

	// 4. phí: base fee của khối kế tiếp nhiều nhất bằng 9/8 base fee hiện tại.
	head := mang.Must(n.HeaderByNumber(ctx, nil))
	tip := mang.Must(n.SuggestGasTipCap(ctx))
	feeCap := new(big.Int).Add(new(big.Int).Mul(head.BaseFee, big.NewInt(2)), tip)
	fmt.Printf("4. base fee %d, phí ưu tiên %d, phí tối đa 2b + t = %d wei\n", head.BaseFee, tip, feeCap)

	// 5. chín trường của nội dung và hash để ký.
	noiDung := []any{n.ChainID, nonce, tip, feeCap, gas, token, big.NewInt(0), data, types.AccessList{}}
	payload := mang.Must(rlp.EncodeToBytes(noiDung))
	h := crypto.Keccak256(append([]byte{0x02}, payload...))
	fmt.Printf("5. nội dung RLP %d byte; hash để ký %x\n", len(payload), h)

	// 6. chữ ký ECDSA trên secp256k1: 65 byte r || s || y_parity.
	sig := mang.Must(crypto.Sign(h, mang.AliceKey))
	r, s, v := new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:64]), uint64(sig[64])
	fmt.Printf("6. chữ ký: y_parity %d\n     r %x\n     s %x\n", v, sig[:32], sig[32:64])

	// 7. phong bì: byte loại và danh sách 12 trường.
	raw := append([]byte{0x02}, mang.Must(rlp.EncodeToBytes(append(noiDung, v, r, s)))...)
	txHash := crypto.Keccak256Hash(raw)
	fmt.Printf("7. giao dịch %d byte: %x...%x\n     hash %s\n", len(raw), raw[:6], raw[len(raw)-4:], txHash)

	// Đối chiếu với kiểu Transaction của Geth.
	tx := mang.Must(types.SignNewTx(mang.AliceKey, types.LatestSignerForChainID(n.ChainID), &types.DynamicFeeTx{
		ChainID: n.ChainID, Nonce: nonce, GasTipCap: tip, GasFeeCap: feeCap, Gas: gas, To: &token, Data: data}))
	fmt.Println("   trùng với SignNewTx của Geth:", bytes.Equal(mang.Must(tx.MarshalBinary()), raw), tx.Hash() == txHash)

	// 8. gửi chuỗi byte, chờ khối và đọc biên nhận.
	mang.Must(0, n.SendTransaction(ctx, tx))
	n.Commit()
	rc := mang.Must(n.TransactionReceipt(ctx, txHash))
	phi := new(big.Int).Mul(rc.EffectiveGasPrice, new(big.Int).SetUint64(rc.GasUsed))
	fmt.Printf("8. biên nhận: khối %d, trạng thái %d, gas dùng %d trên %d, giá thực trả %d wei, phí %d wei\n",
		rc.BlockNumber, rc.Status, rc.GasUsed, gas, rc.EffectiveGasPrice, phi)
	fmt.Println("   số dư token của Bob:", mang.Must(bind.Call(tk.Instance(n, token), nil, tk.PackBalanceOf(mang.Bob), tk.UnpackBalanceOf)))
}
