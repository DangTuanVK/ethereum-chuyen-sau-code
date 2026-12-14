// Mô hình thu nhỏ của quy tắc suy dẫn chuỗi lớp 2 theo OP Stack: lô của bên xếp thứ tự,
// giao dịch nạp cưỡng bức, và cửa sổ xếp thứ tự.
package main

import "fmt"

const (
	L1Time = 12 // giây mỗi khối lớp 1
	L2Time = 2  // giây mỗi khối lớp 2
	W      = 10 // cửa sổ xếp thứ tự, tính bằng khối lớp 1 (mạng chính: 3600)
	Drift  = 1800
)

// Batch là một khối lớp 2 do bên xếp thứ tự đề nghị.
type Batch struct {
	Epoch  int // khối lớp 1 dùng làm gốc
	Time   int
	Parent int // số thứ tự khối lớp 2 cha
	Txs    []string
}

// L1 là nội dung liên quan tới rollup trong một khối lớp 1.
type L1 struct {
	Deposits []string
	Batches  []Batch
}

// Block là một khối lớp 2 đã suy dẫn.
type Block struct {
	Epoch, Time int
	Txs         []string
	By          int  // khối lớp 1 khiến khối này được xác định
	Forced      bool // sinh tự động do hết cửa sổ
}

// check trả về lý do loại một lô, hoặc chuỗi rỗng.
func check(b Batch, head Block, num, m int) string {
	switch {
	case b.Time != head.Time+L2Time:
		return "sai thời điểm"
	case b.Parent != num:
		return "sai khối cha"
	case b.Epoch+W < m:
		return "quá cửa sổ"
	case b.Epoch != head.Epoch && b.Epoch != head.Epoch+1:
		return "bỏ qua một gốc"
	case b.Epoch*L1Time > b.Time:
		return "sớm hơn khối gốc"
	case b.Time > b.Epoch*L1Time+Drift && len(b.Txs) > 0:
		return "lệch quá giới hạn"
	}
	return ""
}

// Derive tính chuỗi lớp 2 chỉ từ các khối lớp 1.
func Derive(l1 []L1, log bool) []Block {
	chain := []Block{{}}
	push := func(e, t int, txs []string, m int, forced bool) {
		if e > chain[len(chain)-1].Epoch { // khối đầu của một gốc phải chứa mọi lệnh nạp của gốc đó
			txs = append(append([]string{}, l1[e].Deposits...), txs...)
		}
		chain = append(chain, Block{e, t, txs, m, forced})
	}
	for m, b1 := range l1 {
		for _, b := range b1.Batches {
			head := chain[len(chain)-1]
			if why := check(b, head, len(chain)-1, m); why != "" {
				if log {
					fmt.Printf("  L1 %d: loại lô (gốc %d, thời điểm %d): %s\n", m, b.Epoch, b.Time, why)
				}
				break // các lô sau trong cùng kênh cũng bị bỏ
			}
			push(b.Epoch, b.Time, b.Txs, m, false)
		}
		// Hết cửa sổ: sinh khối rỗng cho gốc đã quá hạn.
		for {
			head := chain[len(chain)-1]
			if head.Epoch+W <= m && head.Time+L2Time < (head.Epoch+1)*L1Time {
				push(head.Epoch, head.Time+L2Time, nil, m, true)
			} else if head.Epoch+1+W <= m {
				push(head.Epoch+1, head.Time+L2Time, nil, m, true)
			} else {
				break
			}
		}
	}
	return chain
}

// honest tạo lô trung thực cho các khối lớp 2 có gốc là khối lớp 1 thứ e.
func honest(e, num int, txs []string) (out []Batch) {
	for i := 0; i < L1Time/L2Time; i++ {
		b := Batch{Epoch: e, Time: e*L1Time + i*L2Time, Parent: num + i}
		if i == 0 {
			b.Txs = txs
		}
		out = append(out, b)
	}
	return out
}

func show(chain []Block) {
	fmt.Printf("  %d khối L2; các khối có giao dịch:\n", len(chain)-1)
	for i, b := range chain {
		if len(b.Txs) > 0 {
			fmt.Printf("    khối %d, thời điểm %d, gốc L1 %d, xác định ở L1 %d (trễ %d s), tự sinh %v: %v\n", i, b.Time, b.Epoch, b.By, b.By*L1Time-b.Time, b.Forced, b.Txs)
		}
	}
}

func main() {
	per := L1Time / L2Time
	// Khối L2 0 có gốc 0, thời điểm 0; các khối 1..5 cũng có gốc 0.
	start := func(l1 []L1) { l1[1].Batches = honest(0, -1, nil)[1:] }
	fmt.Println("== bên xếp thứ tự bình thường, nhưng không nhận giao dịch của Alice")
	l1 := make([]L1, 8)
	start(l1)
	for e := 1; e < 7; e++ {
		l1[e+1].Batches = honest(e, e*per-1, []string{fmt.Sprintf("Bob%d", e)})
	}
	l1[3].Deposits = []string{"Alice gửi qua L1"}
	show(Derive(l1, true))

	fmt.Println("== lô nhảy từ gốc 2 sang gốc 4 để tránh lệnh nạp ở gốc 3")
	l1[4].Batches, l1[5].Batches, l1[6].Batches, l1[7].Batches = nil, honest(4, 3*per-1, []string{"Bob4"}), nil, nil
	l1[5].Batches[0].Time = 3 * L1Time
	show(Derive(l1, true))

	fmt.Println("== bên xếp thứ tự dừng sau gốc 2; Alice nạp ở khối L1 số 3 và số 5")
	l1 = make([]L1, 20)
	start(l1)
	for e := 1; e < 3; e++ {
		l1[e+1].Batches = honest(e, e*per-1, []string{fmt.Sprintf("Bob%d", e)})
	}
	l1[3].Deposits, l1[5].Deposits = []string{"Alice rút 3 ETH"}, []string{"Alice rút 1 ETH"}
	l1[14].Batches = honest(3, 3*per-1, []string{"Bob3, nộp muộn"})
	c := Derive(l1, true)
	show(c)
	n := 0
	for _, b := range c {
		if b.Forced {
			n++
		}
	}
	fmt.Println("  số khối tự sinh:", n, "; khối cuối: thời điểm", c[len(c)-1].Time, "gốc", c[len(c)-1].Epoch)
	fmt.Printf("với W = 3600 khối, lệnh nạp được xác định chậm nhất sau %.0f giờ\n", 3600*12/3600.0)
}
