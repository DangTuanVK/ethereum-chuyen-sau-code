// Vòng đời của một ví ERC-4337 trên mạng thử, với mã EntryPoint v0.9 lấy từ mạng chính.
// Alice giữ khóa của ví và không gửi giao dịch nào ở phần đầu; Bob là bên gom thao tác.
package main

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"time"

	"ethbook/ch08/vi4337"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rpc"
)

var (
	ctx   = context.Background()
	n     = mang.NewWith(vi4337.Alloc())
	ep    = hopdong.NewIEntryPoint()
	ví    = hopdong.NewViThongMinh()
	nhà   = hopdong.NewNhaMayVi()
	trả   = hopdong.NewTraBangToken()
	tk    = hopdong.NewTokenTra()
	tip   = uint64(1e9)
	cap   = uint64(5e9)
	milli = func(x int64) *big.Int { return new(big.Int).Mul(big.NewInt(x), big.NewInt(params.Ether/1000)) }
	zero  = new(big.Int)
)

func send(key *ecdsa.PrivateKey, to *common.Address, v *big.Int, data []byte) *types.Receipt {
	from := crypto.PubkeyToAddress(key.PublicKey)
	_, r := n.Send(key, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: mang.Must(n.NonceAt(ctx, from, nil)),
		GasTipCap: new(big.Int).SetUint64(tip), GasFeeCap: new(big.Int).SetUint64(cap), Gas: 8e6, To: to, Value: v, Data: data})
	return r
}

func deploy(bin string, args []byte) common.Address {
	return send(mang.BobKey, nil, nil, append(common.FromHex(bin), args...)).ContractAddress
}

func view(to common.Address, data []byte) []byte {
	return mang.Must(n.CallContract(ctx, ethereum.CallMsg{To: &to, Data: data}, nil))
}

func nonce(a common.Address, key int64) *big.Int {
	return mang.Must(ep.UnpackGetNonce(view(vi4337.EntryPoint, ep.PackGetNonce(a, big.NewInt(key)))))
}

func op(sender common.Address, call []byte) vi4337.Op {
	return vi4337.Op{Sender: sender, Nonce: nonce(sender, 0), CallData: call, AccountGasLimits: vi4337.Pack(150000, 100000),
		PreVerificationGas: big.NewInt(50000), GasFees: vi4337.Pack(tip, cap)}
}

func sign(o vi4337.Op, key *ecdsa.PrivateKey) vi4337.Op {
	o.Signature = vi4337.Sign(vi4337.Hash(o, n.ChainID), key)
	return o
}

// simulate là bước bên gom chạy thử trước khi gửi.
func simulate(ops ...vi4337.Op) string {
	_, err := n.CallContract(ctx, ethereum.CallMsg{From: mang.Bob, To: &vi4337.EntryPoint, Gas: 8e6,
		GasPrice: new(big.Int).SetUint64(cap), Data: ep.PackHandleOps(ops, mang.Bob)}, nil)
	if err == nil {
		return "chấp nhận"
	}
	var de rpc.DataError
	if errors.As(err, &de) {
		return "từ chối, " + vi4337.Reason(common.FromHex(de.ErrorData().(string)))
	}
	return err.Error()
}

func bundle(title string, ops ...vi4337.Op) *types.Receipt {
	before := mang.Must(n.BalanceAt(ctx, mang.Bob, nil))
	r := send(mang.BobKey, &vi4337.EntryPoint, nil, ep.PackHandleOps(ops, mang.Bob))
	gain := new(big.Int).Sub(mang.Must(n.BalanceAt(ctx, mang.Bob, nil)), before)
	fmt.Printf("%s: trạng thái %d, gas giao dịch %d, gas mỗi thao tác %d, Bob lời %s gwei\n", title, r.Status, r.GasUsed,
		r.GasUsed/uint64(len(ops)), new(big.Int).Div(gain, big.NewInt(params.GWei)))
	for _, l := range r.Logs {
		if e, err := ep.UnpackUserOperationEventEvent(l); err == nil && len(ops) == 1 {
			fmt.Printf("  UserOperationEvent: thành công=%v, gas tính cho thao tác %v, phí %v gwei, trả hộ %v\n",
				e.Success, e.ActualGasUsed, new(big.Int).Div(e.ActualGasCost, big.NewInt(params.GWei)), e.Paymaster != common.Address{})
		}
	}
	return r
}

func main() {
	fmt.Println("== tạo ví bằng thao tác đầu tiên")
	factory := deploy(hopdong.NhaMayViMetaData.Bin, nhà.PackConstructor(vi4337.EntryPoint))
	w := mang.Must(nhà.UnpackPredict(view(factory, nhà.PackPredict(mang.Alice, zero))))
	fmt.Println("địa chỉ tính trước:", w, "mã:", len(mang.Must(n.CodeAt(ctx, w, nil))), "byte")
	send(mang.BobKey, &w, milli(1000), nil) // nạp 1 ETH trước khi ví tồn tại
	o := op(w, ví.PackExecute(mang.Carol, milli(100), nil))
	o.InitCode = append(factory.Bytes(), nhà.PackCreate(mang.Alice, zero)...)
	o.AccountGasLimits = vi4337.Pack(1000000, 100000)
	h := vi4337.Hash(o, n.ChainID)
	got := mang.Must(ep.UnpackGetUserOpHash(view(vi4337.EntryPoint, ep.PackGetUserOpHash(o))))
	fmt.Println("userOpHash khớp EntryPoint:", common.Hash(got) == h)
	o = sign(o, mang.AliceKey)
	bundle("gói 1", o)
	fmt.Println("  mã ví:", len(mang.Must(n.CodeAt(ctx, w, nil))), "byte; Carol có", mang.Must(n.BalanceAt(ctx, mang.Carol, nil)), "wei; giao dịch của Alice:", mang.Must(n.NonceAt(ctx, mang.Alice, nil)))

	fmt.Println("== thao tác bị từ chối khi chạy thử")
	pay := ví.PackExecute(mang.Carol, milli(1), nil)
	good := sign(op(w, pay), mang.AliceKey)
	fmt.Println("đúng:", simulate(good))
	fmt.Println("ký bằng khóa của Bob:", simulate(sign(op(w, pay), mang.BobKey)))
	bad := good
	bad.CallData = ví.PackExecute(mang.Bob, milli(1), nil)
	fmt.Println("đổi người nhận sau khi ký:", simulate(bad))
	fmt.Println("phát lại thao tác đầu:", simulate(o))
	low := op(w, pay)
	low.AccountGasLimits = vi4337.Pack(10000, 100000)
	fmt.Println("gas xác minh 10000:", simulate(sign(low, mang.AliceKey)))
	fmt.Println("gói hai thao tác, thao tác sau sai:", simulate(good, bad))

	fmt.Println("== chuyển ETH: so với giao dịch thường")
	bundle("chuyển tiền", good)
	r := send(mang.AliceKey, &mang.Carol, milli(1), nil)
	fmt.Println("giao dịch thường của Alice:", r.GasUsed)

	fmt.Println("== lời gọi bên trong thất bại")
	bundle("gửi 100 ETH không có", sign(op(w, ví.PackExecute(mang.Carol, milli(100000), nil)), mang.AliceKey))

	fmt.Println("== khóa phiên: Carol nhận tối đa 0,01 ETH mỗi lần, trong một giờ")
	sk := mang.Must(crypto.HexToECDSA("4848484848484848484848484848484848484848484848484848484848484848"))
	now := mang.Must(n.HeaderByNumber(ctx, nil)).Time
	s := hopdong.ViThongMinhSession{Target: mang.Carol, Until: new(big.Int).SetUint64(now + 3600), Limit: milli(10)}
	bundle("đặt khóa phiên", sign(op(w, ví.PackExecute(w, zero, ví.PackSetSession(crypto.PubkeyToAddress(sk.PublicKey), s))), mang.AliceKey))
	fmt.Println("0,01 ETH:", simulate(sign(op(w, ví.PackExecute(mang.Carol, milli(10), nil)), sk)))
	fmt.Println("0,02 ETH:", simulate(sign(op(w, ví.PackExecute(mang.Carol, milli(20), nil)), sk)))
	fmt.Println("gửi cho Bob:", simulate(sign(op(w, ví.PackExecute(mang.Bob, milli(1), nil)), sk)))
	late := sign(op(w, ví.PackExecute(mang.Carol, milli(10), nil)), sk)
	mang.Must(0, n.AdjustTime(2*time.Hour))
	n.Commit()
	fmt.Println("sau hai giờ:", simulate(late))

	fmt.Println("== trả phí bằng token")
	token := deploy(hopdong.TokenTraMetaData.Bin, nil)
	pm := deploy(hopdong.TraBangTokenMetaData.Bin, trả.PackConstructor(vi4337.EntryPoint, token))
	send(mang.BobKey, &vi4337.EntryPoint, milli(1000), ep.PackDepositTo(pm))
	w2 := mang.Must(nhà.UnpackPredict(view(factory, nhà.PackPredict(mang.Alice, big.NewInt(1)))))
	send(mang.BobKey, &factory, nil, nhà.PackCreate(mang.Alice, big.NewInt(1)))
	send(mang.BobKey, &token, nil, tk.PackMint(w2, big.NewInt(10000)))
	send(mang.AliceKey, &w2, nil, ví.PackExecute(token, zero, tk.PackApprove(pm, big.NewInt(1000000))))
	bal := func() *big.Int { return mang.Must(tk.UnpackBalanceOf(view(token, tk.PackBalanceOf(w2)))) }
	o = op(w2, ví.PackExecute(token, zero, tk.PackTransfer(mang.Carol, big.NewInt(500))))
	g := vi4337.Pack(100000, 60000)
	o.PaymasterAndData = append(pm.Bytes(), g[:]...)
	o = sign(o, mang.AliceKey)
	dep := func() *big.Int { return mang.Must(ep.UnpackBalanceOf(view(vi4337.EntryPoint, ep.PackBalanceOf(pm)))) }
	b0, d0 := bal(), dep()
	bundle("trả hộ", o)
	fmt.Printf("  ETH của ví: %v; token của ví %v -> %v (500 chuyển cho Carol); đặt cọc của bên trả hộ giảm %v gwei\n",
		mang.Must(n.BalanceAt(ctx, w2, nil)), b0, bal(), new(big.Int).Div(new(big.Int).Sub(d0, dep()), big.NewInt(params.GWei)))

	fmt.Println("== gom nhiều ví vào một gói")
	for _, m := range []int{1, 2, 5, 10, 20} {
		var ops []vi4337.Op
		for i := 0; i < m; i++ {
			salt := big.NewInt(int64(100*m + i))
			a := mang.Must(nhà.UnpackPredict(view(factory, nhà.PackPredict(mang.Alice, salt))))
			send(mang.BobKey, &factory, nil, nhà.PackCreate(mang.Alice, salt))
			send(mang.BobKey, &a, milli(100), nil)
			send(mang.AliceKey, &a, nil, ví.PackExecute(vi4337.EntryPoint, milli(50), ep.PackDepositTo(a)))
			ops = append(ops, sign(op(a, pay), mang.AliceKey))
		}
		bundle(fmt.Sprintf("%2d thao tác", m), ops...)
	}

	fmt.Println("== nonce hai chiều")
	a1, a2 := op(w, pay), op(w, pay)
	a1.Nonce, a2.Nonce = nonce(w, 7), nonce(w, 8)
	fmt.Println("khóa 7 và 8, cùng số thứ tự 0:", a1.Nonce, a2.Nonce)
	fmt.Println("gửi khóa 8 trước khóa 7:", simulate(sign(a2, mang.AliceKey), sign(a1, mang.AliceKey)))

	fmt.Println("== ERC-1271")
	msg := crypto.Keccak256Hash([]byte("dat mua 1 ETH"))
	raw := vi4337.Sign(msg, mang.AliceKey)
	ask := func(a common.Address, sig []byte) string {
		v := mang.Must(ví.UnpackIsValidSignature(view(a, ví.PackIsValidSignature(msg, sig))))
		return fmt.Sprintf("%x", v)
	}
	wrap := func(a common.Address) []byte {
		k := crypto.Keccak256
		d := k(k([]byte("EIP712Domain(uint256 chainId,address verifyingContract)")), common.BigToHash(n.ChainID).Bytes(), common.LeftPadBytes(a[:], 32))
		return vi4337.Sign(common.Hash(k([]byte{0x19, 1}, d, k(k([]byte("ViThongMinh(bytes32 hash)")), msg[:]))), mang.AliceKey)
	}
	fmt.Println("chữ ký trên h:", ask(w, raw))
	fmt.Println("chữ ký gắn với ví 1, hỏi ví 1:", ask(w, wrap(w)))
	fmt.Println("chữ ký gắn với ví 1, hỏi ví 2:", ask(w2, wrap(w)))
}
