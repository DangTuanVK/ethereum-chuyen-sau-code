// Package thu là môi trường chạy hợp đồng trên máy ảo của Geth, không cần tạo khối.
// Mỗi lời gọi được xem như một giao dịch riêng: lưu trữ tạm và tập đã truy cập được đặt lại.
package thu

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"ethbook/ch05/geth"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/eth/tracers"
	_ "github.com/ethereum/go-ethereum/eth/tracers/native"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"
)

// E là một trạng thái riêng trong bộ nhớ.
type E struct {
	State *state.StateDB
	Names map[common.Address]string
	Time  uint64                   // khác 0: thời điểm của khối
	Num   uint64                   // khác 0: số hiệu của khối
	Hash  func(uint64) common.Hash // giá trị BLOCKHASH, nếu cần
	Gas   uint64                   // gas của khung ngoài cùng ở lời gọi gần nhất, chưa trừ phần hoàn
}

// New tạo trạng thái có Alice, Bob và Carol, mỗi người 100 ETH.
func New() *E {
	e := &E{State: geth.Config(0, nil).State, Names: map[common.Address]string{mang.Alice: "Alice", mang.Bob: "Bob", mang.Carol: "Carol"}}
	for a := range e.Names {
		e.State.AddBalance(a, uint256.MustFromBig(Eth(100)), tracing.BalanceChangeUnspecified)
	}
	return e
}

// Eth đổi số ETH nguyên thành wei.
func Eth(n int64) *big.Int { return new(big.Int).Mul(big.NewInt(n), big.NewInt(params.Ether)) }

func (e *E) config(from common.Address, value *big.Int, h *tracing.Hooks) *runtime.Config {
	c := geth.Config(30_000_000, h)
	c.State, c.Origin, c.Value = e.State, from, value
	if e.Time > 0 {
		c.Time = e.Time
	}
	if e.Num > 0 {
		c.BlockNumber = new(big.Int).SetUint64(e.Num)
	}
	if e.Hash != nil {
		c.GetHashFn = e.Hash
	}
	return c
}

// Deploy triển khai hợp đồng và đặt tên để hiển thị.
func (e *E) Deploy(name string, from common.Address, value *big.Int, bin string, args []byte) common.Address {
	_, a, _, err := runtime.Create(append(common.FromHex(bin), args...), e.config(from, value, nil))
	mang.Must(0, err)
	e.done()
	e.Names[a] = name
	return a
}

func (e *E) done() {
	e.State.Finalise(params.MainnetChainConfig.Rules(big.NewInt(26618941), true, geth.OsakaTime))
}

// Call gửi một giao dịch. Lỗi khác nil khi khung ngoài cùng không thành công.
func (e *E) Call(from, to common.Address, value *big.Int, data []byte) ([]byte, error) {
	h := &tracing.Hooks{OnExit: func(d int, _ []byte, g uint64, _ error, _ bool) {
		if d == 0 {
			e.Gas = g
		}
	}}
	ret, _, err := runtime.Call(to, data, e.config(from, value, h))
	e.done()
	return ret, err
}

// Must gọi và dừng chương trình nếu thất bại.
func (e *E) Must(from, to common.Address, value *big.Int, data []byte) []byte {
	ret, err := e.Call(from, to, value, data)
	if err != nil {
		panic(fmt.Sprintf("%v %x", err, ret))
	}
	return ret
}

// Balance trả về số dư ETH tính bằng wei.
func (e *E) Balance(a common.Address) *big.Int { return e.State.GetBalance(a).ToBig() }

type frame struct {
	Type, From, To, Value, Input, Error, RevertReason string
	GasUsed                                           string
	Calls                                             []frame
}

// Trace chạy một giao dịch với callTracer của Geth và in cây lời gọi.
func (e *E) Trace(from, to common.Address, value *big.Int, data []byte, sigs map[string]string) error {
	t := mang.Must(tracers.DefaultDirectory.New("callTracer", new(tracers.Context), json.RawMessage("{}"), params.MainnetChainConfig))
	c := e.config(from, value, t.Hooks)
	_, _, err := runtime.Call(to, data, c)
	e.done()
	var f frame
	mang.Must(0, json.Unmarshal(mang.Must(t.GetResult()), &f))
	e.print(f, 0, sigs)
	return err
}

func (e *E) name(s string) string {
	if n, ok := e.Names[common.HexToAddress(s)]; ok {
		return n
	}
	return s[:10] + "..."
}

func (e *E) print(f frame, d int, sigs map[string]string) {
	fn := "nhận ETH"
	if len(f.Input) >= 10 {
		fn = f.Input[2:10]
		if s, ok := sigs[fn]; ok {
			fn = s
		}
	}
	v := new(big.Int).SetBytes(common.FromHex(pad(f.Value)))
	line := fmt.Sprintf("%s%s %s -> %s: %s", strings.Repeat("  ", d), f.Type, e.name(f.From), e.name(f.To), fn)
	if v.Sign() > 0 {
		line += ", " + Show(v)
	}
	if f.Error != "" {
		line += "  [" + f.Error + "]"
	}
	fmt.Println(line)
	for _, c := range f.Calls {
		e.print(c, d+1, sigs)
	}
}

func pad(s string) string {
	s = strings.TrimPrefix(s, "0x")
	if len(s)%2 == 1 {
		s = "0" + s
	}
	return s
}

// Show in một lượng wei theo ETH.
func Show(v *big.Int) string {
	f := new(big.Rat).SetFrac(v, big.NewInt(params.Ether))
	return strings.TrimRight(strings.TrimRight(f.FloatString(9), "0"), ".") + " ETH"
}

var _ = vm.CALL

// TraceRaw chạy một giao dịch với công cụ theo vết có tên cho trước và trả về kết quả JSON;
// trạng thái được khôi phục sau khi chạy.
func (e *E) TraceRaw(tracer string, from, to common.Address, value *big.Int, data []byte) json.RawMessage {
	t := mang.Must(tracers.DefaultDirectory.New(tracer, new(tracers.Context), json.RawMessage("{}"), params.MainnetChainConfig))
	if value == nil {
		value = new(big.Int)
	}
	snap := e.State.Snapshot()
	ret, _, err := runtime.Call(to, data, e.config(from, value, t.Hooks))
	if err != nil {
		panic(fmt.Sprintf("%v %x", err, ret))
	}
	e.State.RevertToSnapshot(snap)
	return mang.Must(t.GetResult())
}
