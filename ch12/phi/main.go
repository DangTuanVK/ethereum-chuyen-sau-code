// Phí blob: hàm mũ, giá sàn theo EIP-7918, lịch tham số và so sánh với calldata.
package main

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/consensus/misc/eip4844"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
)

const G = params.BlobTxBlobGasPerBlob

func main() {
	c := params.MainnetChainConfig
	type sch struct {
		name string
		t    uint64
	}
	l := []sch{{"Cancun", *c.CancunTime}, {"Prague", *c.PragueTime}, {"Osaka", *c.OsakaTime}, {"BPO1", *c.BPO1Time}, {"BPO2", *c.BPO2Time}}
	one := func(excess uint64, t uint64) *big.Int {
		return eip4844.CalcBlobFee(c, &types.Header{Time: t, ExcessBlobGas: &excess, Number: big.NewInt(26618941)})
	}
	for _, s := range l {
		tg, mx := eip4844.TargetBlobsPerBlock(c, s.t), eip4844.MaxBlobsPerBlock(c, s.t)
		base := uint64(400_000_000)
		f0, f1, f2 := one(base, s.t), one(base+uint64(mx-tg)*G, s.t), one(base-uint64(tg)*G, s.t)
		r := func(a *big.Int) float64 { x, _ := new(big.Rat).SetFrac(a, f0).Float64(); return 100 * (x - 1) }
		fmt.Printf("%-7s mục tiêu %2d, tối đa %2d; khối đầy %+.2f%%, khối không blob %+.2f%%; dung lượng mục tiêu %.1f KB/s, tối đa %.1f KB/s\n", s.name, tg, mx, r(f1), r(f2), float64(tg*G)/12e3, float64(mx*G)/12e3)
	}
	// Khối thật 26618941.
	ex, used, bf := uint64(175545966), uint64(16*G), big.NewInt(59581183)
	t := uint64(1797136115)
	fee := one(ex, t)
	fmt.Println("khối 26618941: excess", ex, "-> phí blob", fee, "wei mỗi blob gas; một blob", new(big.Int).Mul(fee, big.NewInt(G)), "wei")
	res := new(big.Int).Div(new(big.Int).Mul(bf, big.NewInt(params.BlobBaseCost)), big.NewInt(G))
	fmt.Println("giá sàn (base fee / 16):", res, "wei")
	h := &types.Header{Number: big.NewInt(26618941), Time: t, ExcessBlobGas: &ex, BlobGasUsed: &used, BaseFee: bf}
	nx := eip4844.CalcExcessBlobGas(c, h, t+12)
	fmt.Printf("excess của khối sau: %d (thay đổi %+d blob gas); phí %v wei\n", nx, int64(nx)-int64(ex), one(nx, t+12))
	fmt.Printf("nếu chỉ dùng công thức EIP-4844: thay đổi %+d\n", int64(used)-14*G)

	// Thời gian phí tăng 1000 lần khi mọi khối đều đầy.
	n, e := 0, uint64(0)
	for one(e, t).Cmp(big.NewInt(1_000_000_000)) < 0 {
		e += 7 * G
		n++
	}
	fmt.Printf("từ 1 wei tới 1 gwei với khối đầy liên tục (không có giá sàn): %d khối, %.0f phút\n", n, float64(n)*12/60)

	// So sánh với calldata: 126976 byte dữ liệu hữu ích trong một blob (31 byte mỗi phần tử).
	const useful = 4096 * 31
	for _, gw := range []float64{0.06, 1, 10, 30} {
		base := gw * 1e9
		call := float64(useful) * 40 * base // giá sàn EIP-7623, byte khác 0
		std := float64(useful) * 16 * base
		blobMin := base / 16 * G
		fmt.Printf("base fee %5.2f gwei: calldata %.6f ETH (giá sàn) hoặc %.6f ETH (giá thường); blob ở giá sàn %.6f ETH; rẻ hơn %.0f lần\n", gw, call/1e18, std/1e18, blobMin/1e18, call/blobMin)
	}
}
