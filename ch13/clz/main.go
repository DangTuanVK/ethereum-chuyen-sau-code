// CLZ (EIP-7939): so lệnh với hai cách viết bằng Solidity, và chuỗi byte tối thiểu dưới Prague và Osaka.
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"math/big"
	"os"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
)

func main() {
	conf := *params.MergedTestChainConfig // các nâng cấp tới Osaka có hiệu lực từ khối gốc
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	osaka := &runtime.Config{ChainConfig: &conf, GasLimit: 1_000_000}

	// 1. Chuỗi byte tối thiểu: PUSH32 x, CLZ, ghi vào bộ nhớ, RETURN.
	code := append([]byte{0x7f}, common.BigToHash(new(big.Int).Lsh(common.Big1, 254)).Bytes()...)
	code = append(code, 0x1e, 0x5f, 0x52, 0x60, 0x20, 0x5f, 0xf3)
	prague := conf
	prague.OsakaTime = nil
	prague.BPO1Time, prague.BPO2Time, prague.BPO3Time, prague.BPO4Time, prague.BPO5Time = nil, nil, nil, nil, nil
	out, _, err := runtime.Execute(code, nil, osaka)
	fmt.Printf("CLZ(2^254), Osaka : kết quả %d, lỗi %v\n", new(big.Int).SetBytes(out), err)
	_, _, err = runtime.Execute(code, nil, &runtime.Config{ChainConfig: &prague, GasLimit: 1_000_000})
	fmt.Printf("CLZ(2^254), Prague: lỗi %v\n", err)

	// 2. Ba cách tính trong hợp đồng DemBit. Gas đã trừ phần điều phối đo bằng hàm rỗng.
	c := hopdong.NewDemBit()
	deployed, _, _, err := runtime.Create(common.FromHex(hopdong.DemBitMetaData.Bin), &runtime.Config{ChainConfig: &conf, GasLimit: 10_000_000})
	mang.Must(0, err)
	addr := common.HexToAddress("0xc0de")
	_, st, err := runtime.Execute(nil, nil, osaka)
	mang.Must(0, err)
	st.SetCode(addr, deployed, tracing.CodeChangeUnspecified)
	call := &runtime.Config{ChainConfig: &conf, GasLimit: 1_000_000, State: st}
	names := []string{"timNhiPhan", "bangTra", "lenhClz", "rong"}
	pack := map[string]func(*big.Int) []byte{"timNhiPhan": c.PackTimNhiPhan, "bangTra": c.PackBangTra, "lenhClz": c.PackLenhClz, "rong": c.PackRong}
	run := func(name string, x *big.Int) (uint64, uint64) {
		in := pack[name](x)
		res, left, err := runtime.Call(addr, in, call)
		mang.Must(0, err)
		return new(big.Int).SetBytes(res).Uint64(), 1_000_000 - left
	}
	fmt.Println("độ dài bytecode khi chạy:", len(deployed))
	fmt.Printf("%-10s %6s | %10s %10s %10s %10s\n", "x", "clz", names[0], names[1], names[2], names[3])
	samples := []struct {
		name string
		x    *big.Int
	}{
		{"0", new(big.Int)}, {"1", big.NewInt(1)}, {"255", big.NewInt(255)},
		{"2^128", new(big.Int).Lsh(common.Big1, 128)}, {"2^256-1", new(big.Int).Sub(new(big.Int).Lsh(common.Big1, 256), common.Big1)},
	}
	for _, s := range samples {
		v, _ := run("lenhClz", s.x)
		fmt.Printf("%-10s %6d |", s.name, v)
		for _, n := range names {
			r, g := run(n, s.x)
			if n != "rong" && r != v {
				panic(n)
			}
			fmt.Printf(" %10d", g)
		}
		fmt.Println()
	}

	// 3. Mọi độ dài bit và 20000 giá trị băm: ba cách phải cho cùng kết quả; ghi ra để đối chiếu đặc tả.
	f := mang.Must(os.Create("ch13/ket-qua/clz-geth.txt"))
	w := bufio.NewWriter(f)
	minG, maxG, n := map[string]uint64{}, map[string]uint64{}, 0
	check := func(x *big.Int) {
		v, _ := run("lenhClz", x)
		for _, name := range names[:3] {
			r, g := run(name, x)
			if r != v || r != uint64(256-x.BitLen()) {
				panic(fmt.Sprint(name, x))
			}
			if m, ok := minG[name]; !ok || g < m {
				minG[name] = g
			}
			maxG[name] = max(maxG[name], g)
		}
		fmt.Fprintf(w, "%x %d\n", x, v)
		n++
	}
	for i := 0; i <= 256; i++ {
		check(new(big.Int).Rsh(new(big.Int).Sub(new(big.Int).Lsh(common.Big1, 256), common.Big1), uint(i)))
		check(new(big.Int).Rsh(new(big.Int).Lsh(common.Big1, 255), uint(i)))
	}
	for i := uint64(0); i < 20000; i++ {
		h := crypto.Keccak256Hash(binary.BigEndian.AppendUint64(nil, i)).Big()
		check(h.Rsh(h, uint(i%257)))
	}
	mang.Must(0, w.Flush())
	f.Close()
	_, base := run("rong", common.Big1)
	fmt.Println("số giá trị đã thử:", n, "; gas hàm rỗng", base)
	for _, name := range names[:3] {
		fmt.Printf("  %-11s gas %d..%d, trừ hàm rỗng %d..%d\n", name, minG[name], maxG[name], int(minG[name])-int(base), int(maxG[name])-int(base))
	}
}
