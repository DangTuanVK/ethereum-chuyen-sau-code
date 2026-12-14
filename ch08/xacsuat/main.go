// Số bước cần để kiểm thử ngẫu nhiên tìm ra lỗi tràn số, theo cách chọn giá trị.
package main

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"

	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
)

var one = big.NewInt(1)

func bien(r *rand.Rand) *big.Int {
	switch r.Intn(6) {
	case 0:
		return new(big.Int)
	case 1:
		return new(big.Int).Lsh(one, uint(255-r.Intn(2)))
	case 2:
		return new(big.Int).Sub(new(big.Int).Lsh(one, 256), one)
	}
	return big.NewInt(r.Int63n(401))
}

// luythua chọn một lũy thừa của 2 bất kỳ.
func luythua(r *rand.Rand) *big.Int { return new(big.Int).Lsh(one, uint(r.Intn(256))) }

func deu(r *rand.Rand) *big.Int { return new(big.Int).Rand(r, new(big.Int).Lsh(one, 256)) }

func nho(r *rand.Rand) *big.Int { return big.NewInt(r.Int63n(401)) }

// tim trả về số bước tới vi phạm đầu tiên, hoặc 0 nếu không gặp trong max bước.
func tim(seed int64, max int, gen func(*rand.Rand) *big.Int) int {
	r := rand.New(rand.NewSource(seed))
	e, tk := thu.New(), hopdong.NewTokenTran()
	people := []common.Address{mang.Alice, mang.Bob, mang.Carol}
	t := e.Deploy("TokenTran", mang.Alice, new(big.Int), hopdong.TokenTranMetaData.Bin, nil)
	for i := 1; i <= max; i++ {
		var to []common.Address
		for k := 1 + r.Intn(3); k > 0; k-- {
			to = append(to, people[r.Intn(3)])
		}
		e.Call(people[r.Intn(3)], t, new(big.Int), tk.PackBatchTransfer(to, gen(r)))
		s := new(big.Int)
		for _, p := range people {
			s.Add(s, new(big.Int).SetBytes(e.Must(p, t, new(big.Int), tk.PackBalanceOf(p))))
		}
		if s.Cmp(big.NewInt(1000)) != 0 {
			return i
		}
	}
	return 0
}

func main() {
	for _, g := range []struct {
		name string
		f    func(*rand.Rand) *big.Int
		n    int
		max  int
	}{{"giá trị biên", bien, 2000, 5000}, {"lũy thừa của 2", luythua, 500, 20000}, {"đều trên 256 bit", deu, 20, 5000}, {"nhỏ, 0 tới 400", nho, 20, 5000}} {
		sum, found, in60 := 0, 0, 0
		for k := 0; k < g.n; k++ {
			if i := tim(int64(k+1), g.max, g.f); i > 0 {
				found++
				sum += i
				if i <= 60 {
					in60++
				}
			}
		}
		mean := math.NaN()
		if found > 0 {
			mean = float64(sum) / float64(found)
		}
		fmt.Printf("%-18s tìm thấy %d/%d lần (tối đa %d bước), trung bình %.1f bước, trong 60 bước đầu: %.1f%%\n", g.name, found, g.n, g.max, mean, 100*float64(in60)/float64(g.n))
	}
}
