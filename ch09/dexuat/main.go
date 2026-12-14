// Chọn người đề xuất: xác suất theo số dư hiệu dụng và đối chiếu với mạng chính.
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"ethbook/ch09/pos"
)

func main() {
	moPhong()
	if len(os.Args) > 1 {
		that(os.Args[1], len(os.Args) > 2)
	}
}

// moPhong: 90% validator có 32 ETH và 10% có 320 ETH.
func moPhong() {
	for _, n := range []uint64{100, 10000} {
		eff := func(i uint64) uint64 {
			if i < n/10*9 {
				return 32 * pos.Increment
			}
			return 320 * pos.Increment
		}
		const N = 20000
		big, tries := 0, 0
		for k := uint64(0); k < N; k++ {
			c, t := pos.Proposer(n, pos.SlotSeed([]byte("mo phong"), k), eff)
			tries += t
			if c >= n/10*9 {
				big++
			}
		}
		fmt.Printf("mô phỏng %d slot, %d validator: nhóm 320 ETH đề xuất %.2f%% (tỷ lệ cọc %.2f%%), trung bình %.1f ứng viên (tính %.1f)\n", N, n, 100*float64(big)/N, 100*3200.0/6080, float64(tries)/N, 2048/60.8)
	}
}

func that(dir string, ask bool) {
	var u struct {
		Data []struct {
			Slot       string
			Validators []string
		}
	}
	read(dir+"/uyban.json", &u)
	var m struct{ Data struct{ Randao string } }
	read(dir+"/mix.json", &m)
	var d struct {
		Data []struct {
			Slot            string
			Validator_index string
		}
	}
	read(dir+"/duties.json", &d)
	mix, _ := hex.DecodeString(m.Data.Randao[2:])
	var act []uint64
	for _, c := range u.Data {
		for _, v := range c.Validators {
			act = append(act, num(v))
		}
	}
	sort.Slice(act, func(i, j int) bool { return act[i] < act[j] })
	n := uint64(len(act))
	epoch := num(u.Data[0].Slot) / 32
	seed := pos.Seed(0, epoch, mix) // DOMAIN_BEACON_PROPOSER
	for s := uint64(0); s < 8; s++ {
		ss := pos.SlotSeed(seed, epoch*32+s)
		file := fmt.Sprintf("%s/uv%d.json", dir, s)
		if ask { // in danh sách ứng viên để tải số dư
			var ids []string
			for i := uint64(0); i < 220; i++ {
				ids = append(ids, strconv.FormatUint(act[pos.Shuffled(i, n, ss, pos.Rounds)], 10))
			}
			fmt.Println(s, strings.Join(ids, ","))
			continue
		}
		var v struct {
			Data []struct {
				Index     string
				Validator struct{ Effective_balance string }
			}
		}
		read(file, &v)
		eff := map[uint64]uint64{}
		for _, x := range v.Data {
			eff[num(x.Index)] = num(x.Validator.Effective_balance)
		}
		c, t := pos.Proposer(n, ss, func(i uint64) uint64 { return eff[act[i]] })
		fmt.Printf("slot %d: tính được validator %d (%d ETH) sau %d ứng viên; nút trả về %s\n", epoch*32+s, act[c], eff[act[c]]/pos.Increment, t, d.Data[s].Validator_index)
	}
}

func read(f string, v any) {
	b, err := os.ReadFile(f)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		panic(err)
	}
}

func num(s string) uint64 { v, _ := strconv.ParseUint(s, 10, 64); return v }
