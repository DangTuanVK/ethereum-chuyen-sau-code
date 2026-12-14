// Bài kiểm thử hợp đồng Shop bằng công cụ kiểm thử của Go.
package kiemthu

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"os"
	"testing"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/rpc"
)

var price = big.NewInt(1e15)

// Biến môi trường SHOP_BIN cho phép chạy bộ kiểm thử trên một bản Shop đã sửa (xem dotbien.sh).
func init() {
	if b := os.Getenv("SHOP_BIN"); b != "" {
		hopdong.ShopMetaData.Bin = b
	}
}

// env là một mạng thử đã triển khai Token và Shop, Alice đã cho phép Shop dùng 100 token.
type env struct {
	t           *testing.T
	n           *mang.Net
	tk          *hopdong.Token
	sh          *hopdong.Shop
	token, shop common.Address
}

func setup(t *testing.T) *env {
	e := &env{t: t, n: mang.New(), tk: hopdong.NewToken(), sh: hopdong.NewShop()}
	e.token = e.deploy(hopdong.TokenMetaData.Bin, e.tk.PackConstructor(big.NewInt(1000)))
	e.shop = e.deploy(hopdong.ShopMetaData.Bin, nil)
	e.must(mang.Alice, e.token, nil, e.tk.PackApprove(e.shop, big.NewInt(100)))
	return e
}

func (e *env) deploy(bin string, args []byte) common.Address {
	a, _, err := bind.DeployContract(bind.NewKeyedTransactor(mang.AliceKey, e.n.ChainID), common.FromHex(bin), e.n, args)
	if err != nil {
		e.t.Fatal(err)
	}
	e.n.Commit()
	return a
}

// send gửi một giao dịch; nếu hoàn tác, trả về dữ liệu lỗi.
func (e *env) send(from, to common.Address, value *big.Int, data []byte) []byte {
	_, err := e.n.CallContract(context.Background(), ethereum.CallMsg{From: from, To: &to, Value: value, Data: data}, nil)
	if err != nil {
		var de rpc.DataError
		if errors.As(err, &de) {
			return common.FromHex(de.ErrorData().(string))
		}
		e.t.Fatal(err)
	}
	key := mang.AliceKey
	if from == mang.Bob {
		key = mang.BobKey
	}
	opts := bind.NewKeyedTransactor(key, e.n.ChainID)
	opts.Value = value
	if _, err := bind.NewBoundContract(to, e.sh.GetABI(), e.n, e.n, e.n).RawTransact(opts, data); err != nil {
		e.t.Fatal(err)
	}
	e.n.Commit()
	return nil
}

func (e *env) must(from, to common.Address, value *big.Int, data []byte) {
	e.t.Helper()
	if raw := e.send(from, to, value, data); raw != nil {
		e.t.Fatalf("giao dịch hoàn tác: %x", raw)
	}
}

func (e *env) list() {
	e.t.Helper()
	e.must(mang.Alice, e.shop, nil, e.sh.PackList(e.token, big.NewInt(70), price))
}

func TestBuyMovesTokens(t *testing.T) {
	e := setup(t)
	e.list()
	e.must(mang.Bob, e.shop, price, e.sh.PackBuy(big.NewInt(0)))
	tok := e.tk.Instance(e.n, e.token)
	got, err := bind.Call(tok, nil, e.tk.PackBalanceOf(mang.Bob), e.tk.UnpackBalanceOf)
	if err != nil || got.Int64() != 70 {
		t.Fatalf("Bob có %v token, cần 70 (%v)", got, err)
	}
}

func TestBuyRejects(t *testing.T) {
	zero := big.NewInt(0)
	for _, c := range []struct {
		name  string
		prep  func(e *env)
		id    int64
		value *big.Int
		want  string
	}{
		{"trả thiếu", func(e *env) { e.list() }, 0, big.NewInt(5), "WrongPayment"},
		{"không trả", func(e *env) { e.list() }, 0, zero, "WrongPayment"},
		{"mua hai lần", func(e *env) { e.list(); e.must(mang.Bob, e.shop, price, e.sh.PackBuy(zero)) }, 0, price, "NotForSale"},
		{"tạm dừng", func(e *env) { e.list(); e.must(mang.Alice, e.shop, nil, e.sh.PackSetPaused(true)) }, 0, price, "Paused"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := setup(t)
			c.prep(e)
			raw := e.send(mang.Bob, e.shop, c.value, e.sh.PackBuy(big.NewInt(c.id)))
			id := e.sh.GetABI().Errors[c.want].ID
			if !bytes.HasPrefix(raw, id[:4]) {
				t.Fatalf("nhận %x, cần lỗi %s", raw, c.want)
			}
		})
	}
}

// Số thứ tự vượt độ dài mảng phải hoàn tác với Panic(0x32).
func TestBuyUnknownID(t *testing.T) {
	e := setup(t)
	raw := e.send(mang.Bob, e.shop, price, e.sh.PackBuy(big.NewInt(9)))
	if len(raw) != 36 || raw[35] != 0x32 {
		t.Fatalf("nhận %x, cần Panic(0x32)", raw)
	}
}

// Phí và phần của người bán cộng lại đúng bằng số tiền, kể cả khi phép chia có dư.
func TestFeeSplit(t *testing.T) {
	for _, p := range []int64{0, 1, 99, 100, 101, 12345} {
		e := setup(t)
		e.must(mang.Alice, e.token, nil, e.tk.PackTransfer(mang.Bob, big.NewInt(10)))
		e.must(mang.Bob, e.token, nil, e.tk.PackApprove(e.shop, big.NewInt(10)))
		e.must(mang.Bob, e.shop, nil, e.sh.PackList(e.token, big.NewInt(10), big.NewInt(p)))
		e.must(mang.Alice, e.shop, big.NewInt(p), e.sh.PackBuy(big.NewInt(0)))
		s := e.sh.Instance(e.n, e.shop)
		pend := func(a common.Address) int64 {
			return mang.Must(bind.Call(s, nil, e.sh.PackPending(a), e.sh.UnpackPending)).Int64()
		}
		fee, seller := pend(mang.Alice), pend(mang.Bob)
		t.Logf("giá %d: phí %d, người bán %d", p, fee, seller)
		if fee+seller != p || fee != p/100 {
			t.Fatalf("giá %d: phí %d + người bán %d", p, fee, seller)
		}
	}
}
