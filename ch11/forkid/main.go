// Mã nhận dạng nhánh (EIP-2124) của mạng chính qua các bản nâng cấp.
package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"

	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/forkid"
	"github.com/ethereum/go-ethereum/params"
)

func main() {
	g := core.DefaultGenesisBlock().ToBlock()
	c := params.MainnetChainConfig
	forks := []struct {
		name  string
		block uint64
		time  uint64
	}{{"Frontier", 0, 0}, {"Homestead", 1150000, 0}, {"DAO", 1920000, 0}, {"London", 12965000, 0}, {"Gray Glacier", 15050000, 0}, {"Shanghai", 17034870, *c.ShanghaiTime}, {"Cancun", 19426587, *c.CancunTime}, {"Prague", 22431084, *c.PragueTime}, {"Osaka", 23935694, *c.OsakaTime}, {"BPO1", 23975778, *c.BPO1Time}, {"BPO2", 24180000, *c.BPO2Time}}
	for _, f := range forks {
		id := forkid.NewID(c, g, f.block, f.time)
		fmt.Printf("%-13s khối %8d thời điểm %10d: hash %x, kế tiếp %d\n", f.name, f.block, f.time, id.Hash, id.Next)
	}
	h := crc32.ChecksumIEEE(g.Hash().Bytes())
	fmt.Printf("tự tính: CRC32(khối gốc) = %08x", h)
	for _, n := range []uint64{1150000, 1920000} {
		h = crc32.Update(h, crc32.IEEETable, binary.BigEndian.AppendUint64(nil, n))
		fmt.Printf(", thêm %d -> %08x", n, h)
	}
	fmt.Println()
	// Quy tắc kiểm tra: nút địa phương đang ở sau BPO2.
	local := forkid.NewStaticFilter(c, g)
	_ = local
	head := uint64(26618941)
	filter := forkid.NewFilter(chain{c, head, 1797136115})
	for _, t := range []struct {
		what string
		id   forkid.ID
	}{
		{"cùng trạng thái", forkid.NewID(c, g, head, 1797136115)},
		{"nút đang đồng bộ, dừng ở Cancun", forkid.NewID(c, g, 20000000, *c.CancunTime)},
		{"nút không nâng cấp từ Prague", forkid.ID{Hash: forkid.NewID(c, g, 22431084, *c.PragueTime).Hash, Next: 0}},
		{"mạng Sepolia", forkid.NewID(params.SepoliaChainConfig, core.DefaultSepoliaGenesisBlock().ToBlock(), 9000000, 1797136115)},
	} {
		fmt.Printf("%-34s %x/%d: %v\n", t.what, t.id.Hash, t.id.Next, filter(t.id))
	}
}
