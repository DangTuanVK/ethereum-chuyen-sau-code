// Thưởng, phạt, rò rỉ và cắt giảm: ví dụ 64 validator và ước lượng trên mạng chính.
package main

import (
	"fmt"
	"math"

	"ethbook/ch09/pos"
)

const E = pos.Increment

func group() []pos.Validator {
	vs := make([]pos.Validator, 64)
	for i := range vs {
		v := &vs[i]
		v.Balance, v.Effective = 32*E, 32*E
		switch {
		case i < 50:
			v.Flags = [3]bool{true, true, true}
		case i < 56:
			v.Flags = [3]bool{true, true, false}
		case i < 58:
			v.Flags = [3]bool{true, false, false}
		}
	}
	return vs
}

func main() {
	fmt.Println("== 64 validator, 32 ETH mỗi bên; 50 đủ ba cờ, 6 sai đầu chuỗi, 2 chỉ đúng nguồn, 6 vắng mặt")
	fmt.Println("phần thưởng cơ sở mỗi ETH:", pos.PerIncrement(64*32*E), "gwei")
	vs := group()
	pos.Epoch(vs, false)
	for _, i := range []int{0, 50, 56, 58} {
		fmt.Printf("validator %2d: thay đổi %+d gwei, điểm %d\n", i, int64(vs[i].Balance)-32*E, vs[i].Score)
	}
	vs = group()
	for k := 0; k < 3; k++ {
		pos.Epoch(vs, true)
	}
	fmt.Println("đang rò rỉ, sau 3 epoch:")
	for _, i := range []int{0, 50, 56, 58} {
		fmt.Printf("validator %2d: thay đổi %+d gwei, điểm %d\n", i, int64(vs[i].Balance)-32*E, vs[i].Score)
	}

	fmt.Println("== mạng chính, tổng cọc suy ra từ phần thưởng của ủy ban đồng bộ")
	// Khối đầu chuỗi lúc đo: người đề xuất nhận 1874859 gwei từ ủy ban đồng bộ.
	lo, hi := uint64(0), uint64(0)
	for T := uint64(30_000_000); T < 60_000_000; T++ {
		p := pos.PerIncrement(T*E) * T * pos.SyncWeight / pos.WeightDenom / 32 / pos.SyncSize
		r := p * pos.ProposerWeight / (pos.WeightDenom - pos.ProposerWeight)
		for k := uint64(500); k <= 512; k++ {
			if r*k == 1874859 {
				if lo == 0 {
					lo = T
					fmt.Println("thưởng mỗi thành viên", p, "gwei, số thành viên ký", k, ", phần của người đề xuất cho mỗi chữ ký", r)
				}
				hi = T
			}
		}
	}
	fmt.Printf("tổng cọc từ %d đến %d ETH\n", lo, hi)
	T := (lo + hi) / 2
	b := pos.PerIncrement(T * E)
	fmt.Println("phần thưởng cơ sở mỗi ETH:", b, "gwei; cho 32 ETH:", 32*b)
	year := 365.25 * 86400 / 384
	for f, w := range pos.Weights {
		fmt.Printf("  cờ %d: %d gwei mỗi epoch\n", f, 32*b*w/64)
	}
	att := 32 * b * 54 / 64
	fmt.Printf("chứng thực đầy đủ: %d gwei mỗi epoch, %.4f ETH mỗi năm (%.2f%%)\n", att, float64(att)*year/1e9, float64(att)*year/1e9/32*100)
	fmt.Printf("toàn bộ trọng số: %.2f%% mỗi năm; phát hành %.0f ETH mỗi năm\n", float64(b)*year/1e9*100, float64(b*T)*year/1e9)
	fmt.Printf("người đề xuất từ chứng thực, tối đa: %d gwei\n", T/32*b*54*8/(56*64)) // khối thật: 49901344
	fmt.Printf("số slot chờ trung bình để đề xuất với 32 ETH: %.0f (%.0f ngày)\n", float64(T)/32, float64(T)/32*12/86400)

	fmt.Println("== rò rỉ: số dư của validator vắng mặt, 32 ETH")
	bal, score := 32.0, 0.0
	eff := 32.0
	for e := 1; e <= 8192; e++ {
		score += 4
		bal -= eff*score/(4*(1<<24)) + float64(b)*eff*40/64/1e9
		eff = float64(pos.UpdateEffective(uint64(bal*1e9), uint64(eff)*E, 32*E) / E)
		switch e {
		case 225, 1000, 2000, 4000:
			fmt.Printf("sau %d epoch (%.1f ngày): %.3f ETH, xấp xỉ 32·exp(-e²/2^25) = %.3f\n", e, float64(e)*384/86400, bal, 32*math.Exp(-float64(e*e)/(1<<25)))
		}
		if eff <= 16 {
			fmt.Printf("bị loại sau %d epoch (%.1f ngày), số dư %.3f\n", e, float64(e)*384/86400, bal)
			break
		}
	}
	fmt.Println("== cắt giảm 32 ETH trên tổng", T)
	for _, s := range []uint64{32, 100_000, T / 100, T / 10, T / 3, T / 2} {
		fmt.Printf("cùng bị cắt %9d ETH (%.4f%%): phạt ngay %.6f, phạt tương quan %.6f ETH\n", s, 100*float64(s)/float64(T), 32.0/pos.SlashQuotient, float64(pos.SlashPenalty(32*E, s*E, T*E))/1e9)
	}
	fmt.Println("== ngưỡng trễ của số dư hiệu dụng")
	for _, x := range [][3]uint64{{31_800_000_000, 32, 32}, {31_749_999_999, 32, 32}, {33_000_000_000, 32, 2048}, {33_250_000_001, 32, 2048}} {
		fmt.Printf("số dư %d gwei, hiệu dụng %d, trần %d -> %d\n", x[0], x[1], x[2], pos.UpdateEffective(x[0], x[1]*E, x[2]*E)/E)
	}
}
