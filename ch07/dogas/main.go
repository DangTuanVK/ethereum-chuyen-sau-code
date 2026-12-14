// So sánh gas của các cách viết, và của các mức tối ưu hóa.
package main

import (
	"context"
	"fmt"
	"math/big"
	"os/exec"
	"strings"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"
)

type chain struct {
	*mang.Net
	nonce uint64
}

func (c *chain) send(to *common.Address, data []byte, val int64) *types.Receipt {
	_, r := c.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: c.ChainID, Nonce: c.nonce, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(10e9), Gas: 5e6, To: to, Data: data, Value: big.NewInt(val)})
	c.nonce++
	return r
}

func intrinsic(data []byte) uint64 {
	rules := params.MainnetChainConfig.Rules(big.NewInt(26618941), true, 1797136115)
	to := common.Address{1}
	return mang.Must(core.IntrinsicGas(data, nil, nil, mang.Alice, &to, new(uint256.Int), rules))
}

func main() {
	c := &chain{Net: mang.New()}
	dg := hopdong.NewDoGas()
	dep := c.send(nil, common.FromHex(hopdong.DoGasMetaData.Bin), 0)
	a := dep.ContractAddress
	x := big.NewInt(5)
	code := mang.Must(c.CodeAt(context.Background(), a, nil))
	slots := map[common.Hash]common.Hash{} // lưu trữ mang sang lần chạy sau
	run := func(name string, data []byte) {
		r := c.send(&a, data, 0)
		g0, tokens := intrinsic(data), (intrinsic(data)-21000)/4
		fmt.Printf("%-24s khung %6d, nội tại %6d, sàn %6d, biên nhận %6d\n", name, frame(code, data, slots), g0, 21000+10*tokens, r.GasUsed)
	}
	fmt.Println("== gộp biến (ghi lần đầu, sau đó ghi lại)")
	run("packed, lần đầu", dg.PackPacked(x))
	run("unpacked, lần đầu", dg.PackUnpacked(x))
	run("packed, ghi lại", dg.PackPacked(big.NewInt(6)))
	run("unpacked, ghi lại", dg.PackUnpacked(big.NewInt(6)))
	v := make([]*big.Int, 100)
	for i := range v {
		v[i] = big.NewInt(int64(i + 1))
	}
	fmt.Println("== cộng mảng 100 phần tử")
	run("sumMemory", dg.PackSumMemory(v))
	run("sumCalldata", dg.PackSumCalldata(v))
	run("sumUnchecked", dg.PackSumUnchecked(v))
	run("addEach (slot = 0)", dg.PackAddEach(v))
	run("addEach (slot khác 0)", dg.PackAddEach(v))
	run("addOnce (slot khác 0)", dg.PackAddOnce(v))

	fmt.Println("== dữ liệu lỗi")
	for _, f := range []struct {
		name string
		data []byte
	}{
		{"require, chuỗi", dg.PackFailString(x)}, {"require, lỗi tùy biến", dg.PackFailCustom(x)}, {"require, không lý do", dg.PackFailEmpty(x)},
		{"assert", dg.PackFailAssert(x)}, {"trừ ra số âm", dg.PackFailSub(x)}, {"chỉ số vượt mảng", dg.PackFailIndex(x)},
	} {
		raw := revert(c, a, f.data)
		reason, err := abi.UnpackRevert(raw)
		r := c.send(&a, f.data, 0)
		sel := ""
		if len(raw) >= 4 {
			sel = common.Bytes2Hex(raw[:4])
		}
		fmt.Printf("%-24s %3d byte, %-8s gas thực thi %4d, UnpackRevert %q %v\n", f.name, len(raw), sel, r.GasUsed-intrinsic(f.data), reason, err)
	}

	fmt.Println("== mức tối ưu của Token.sol")
	tk := hopdong.NewToken()
	for _, o := range [][]string{{}, {"--optimize", "--optimize-runs", "1"}, {"--optimize"}, {"--optimize", "--optimize-runs", "1000000"}, {"--optimize", "--via-ir"}} {
		out := mang.Must(exec.Command("solc", append(append([]string{"--bin"}, o...), "hopdong/Token.sol")...).Output())
		ls := strings.Split(strings.TrimSpace(string(out)), "\n")
		bin := common.FromHex(ls[len(ls)-1])
		m := &chain{Net: mang.New()}
		d := m.send(nil, append(bin, tk.PackConstructor(big.NewInt(1000))...), 0)
		rt := mang.Must(m.CodeAt(context.Background(), d.ContractAddress, nil))
		t1 := m.send(&d.ContractAddress, tk.PackTransfer(mang.Bob, big.NewInt(70)), 0)
		t2 := m.send(&d.ContractAddress, tk.PackTransfer(mang.Bob, big.NewInt(1)), 0)
		fmt.Printf("%-38s mã %5d byte, triển khai %7d, chuyển lần đầu %d, lần sau %d\n", strings.Join(o, " "), len(rt), d.GasUsed, t1.GasUsed, t2.GasUsed)
	}
}

// revert trả về dữ liệu hoàn tác của một lời gọi thất bại.
func revert(c *chain, to common.Address, data []byte) []byte {
	_, err := c.CallContract(context.Background(), callMsg(to, data), nil)
	if de, ok := err.(interface{ ErrorData() interface{} }); ok {
		if s, ok := de.ErrorData().(string); ok {
			return common.FromHex(s)
		}
	}
	return nil
}
