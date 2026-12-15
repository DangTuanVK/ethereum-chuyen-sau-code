// Lịch nâng cấp trong cấu hình của Geth: thời điểm, tham số blob và định danh nhánh (EIP-2124).
package main

import (
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/forkid"
	"github.com/ethereum/go-ethereum/params"
)

func main() {
	fmt.Println("== thời điểm kích hoạt (giây Unix, UTC)")
	nets := []struct {
		name string
		c    *params.ChainConfig
		gen  uint64 // giờ khởi đầu chuỗi beacon
	}{{"mainnet", params.MainnetChainConfig, 1606824023}, {"sepolia", params.SepoliaChainConfig, 1655733600}, {"hoodi", params.HoodiChainConfig, 1742213400}}
	for _, n := range nets {
		for _, f := range []struct {
			name string
			t    *uint64
		}{{"Shanghai", n.c.ShanghaiTime}, {"Cancun", n.c.CancunTime}, {"Prague", n.c.PragueTime}, {"Osaka", n.c.OsakaTime}, {"BPO1", n.c.BPO1Time}, {"BPO2", n.c.BPO2Time}, {"Amsterdam", n.c.AmsterdamTime}, {"BPO3", n.c.BPO3Time}, {"Bogota", n.c.BogotaTime}} {
			if f.t == nil {
				fmt.Printf("  %-8s %-10s chưa đặt\n", n.name, f.name)
				continue
			}
			if *f.t == 0 {
				fmt.Printf("  %-8s %-10s từ khối gốc\n", n.name, f.name)
				continue
			}
			s := (*f.t - n.gen) / 12
			fmt.Printf("  %-8s %-10s %d  %s  epoch %d, slot đầu epoch: %v\n", n.name, f.name, *f.t,
				time.Unix(int64(*f.t), 0).UTC().Format("2006-01-02 15:04:05"), s/32, s%32 == 0 && (*f.t-n.gen)%12 == 0)
		}
	}

	fmt.Println("== quy tắc áp dụng cho một khối chỉ phụ thuộc số khối và thời gian trong header")
	c := *params.MainnetChainConfig
	at := uint64(1_800_000_000) // thời điểm giả định
	c.AmsterdamTime = &at
	for _, t := range []uint64{at - 12, at} {
		r := c.Rules(big.NewInt(27_000_000), true, t)
		fmt.Printf("  thời gian %d: Osaka %v, Amsterdam %v, nhánh mới nhất %v\n", t, r.IsOsaka, r.IsAmsterdam, c.LatestFork(t))
	}
	// Trước thời điểm nâng cấp hai nút chỉ khác trường next; sau đó khác cả hash.
	g := core.DefaultGenesisBlock().ToBlock() // khối gốc của mạng chính, hash d4e56740...
	for _, v := range []struct {
		name string
		c    *params.ChainConfig
	}{{"chưa cập nhật", params.MainnetChainConfig}, {"đã cập nhật  ", &c}} {
		for _, t := range []uint64{at - 12, at} {
			id := forkid.NewID(v.c, g, 27_000_000, t)
			fmt.Printf("  %s, thời gian %d: hash %x, next %d\n", v.name, t, id.Hash, id.Next)
		}
	}

	fmt.Println("== thứ tự nhánh được kiểm tra khi khởi động")
	bad := *params.MainnetChainConfig
	early := *bad.OsakaTime - 1
	bad.AmsterdamTime = &early
	fmt.Println("  Amsterdam trước Osaka:", bad.CheckConfigForkOrder())
	fmt.Println("  mainnet:", params.MainnetChainConfig.CheckConfigForkOrder())

	// Đổi lịch sau khi chuỗi đã đi qua thời điểm cũ.
	late := at + 1000
	moved := c
	moved.AmsterdamTime = &late
	fmt.Println("  dời Amsterdam khi đầu chuỗi đã qua:", c.CheckCompatible(&moved, 27_000_100, at+500))
	fmt.Println("  dời Amsterdam khi đầu chuỗi chưa tới:", c.CheckCompatible(&moved, 27_000_000, at-500))
}
