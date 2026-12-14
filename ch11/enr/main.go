// Bản ghi nút: giải mã ví dụ trong đặc tả; với tham số "dns", tải danh sách nút công khai qua DNS.
package main

import (
	"fmt"
	"os"
	"sort"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/core/forkid"
	"github.com/ethereum/go-ethereum/p2p/dnsdisc"
	"github.com/ethereum/go-ethereum/p2p/enode"
	"github.com/ethereum/go-ethereum/p2p/enr"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
)

type ethEntry struct {
	ForkID forkid.ID
	Rest   []rlp.RawValue `rlp:"tail"`
}

func (ethEntry) ENRKey() string { return "eth" }

type snapEntry struct {
	Rest []rlp.RawValue `rlp:"tail"`
}

func (snapEntry) ENRKey() string { return "snap" }

func main() {
	n := enode.MustParse("enr:-IS4QHCYrYZbAKWCBRlAy5zzaDZXJBGkcnh4MHcBFZntXNFrdvJjX04jRzjzCBOonrkTfj499SZuOh8R33Ls8RRcy5wBgmlkgnY0gmlwhH8AAAGJc2VjcDI1NmsxoQPKY0yuDUmstAHYpMa2_oxVtw0RW_QAdpzBQA8yWM0xOIN1ZHCCdl8")
	b := mang.Must(rlp.EncodeToBytes(n.Record()))
	fmt.Println("ví dụ trong đặc tả:", len(b), "byte; id", n.ID(), "; ip", n.IPAddr(), "; udp", n.UDP(), "; seq", n.Seq())

	key := mang.AliceKey
	var r enr.Record
	r.Set(enr.IPv4{192, 0, 2, 7})
	r.Set(enr.TCP(30303))
	r.Set(enr.UDP(30303))
	r.SetSeq(1)
	mang.Must(0, enode.SignV4(&r, key))
	m := mang.Must(enode.New(enode.ValidSchemes, &r))
	fmt.Println("bản ghi tự tạo:", len(mang.Must(rlp.EncodeToBytes(&r))), "byte", m.String()[:40]+"...")
	fmt.Println("khoảng cách logarit giữa hai nút:", enode.LogDist(n.ID(), m.ID()))
	if len(os.Args) < 2 {
		return
	}

	url := params.KnownDNSNetwork(params.MainnetGenesisHash, "all")
	fmt.Println(url)
	c := dnsdisc.NewClient(dnsdisc.Config{RateLimit: 15, CacheLimit: 20000, Timeout: 10 * time.Second})
	t := time.Now()
	tree := mang.Must(c.SyncTree(url))
	nodes := tree.Nodes()
	fmt.Printf("%d nút, seq %d, tải trong %.0f giây\n", len(nodes), tree.Seq(), time.Since(t).Seconds())
	forks, dist, snap, v6, size := map[string]int{}, map[int]int{}, 0, 0, 0
	for _, x := range nodes {
		var e ethEntry
		if x.Load(&e) == nil {
			forks[fmt.Sprintf("%x/%d", e.ForkID.Hash, e.ForkID.Next)]++
		}
		if x.Load(&snapEntry{}) == nil {
			snap++
		}
		var ip6 enr.IPv6
		if x.Load(&ip6) == nil {
			v6++
		}
		size += len(mang.Must(rlp.EncodeToBytes(x.Record())))
		dist[enode.LogDist(n.ID(), x.ID())]++
	}
	type kv struct {
		k string
		v int
	}
	var l []kv
	for k, v := range forks {
		l = append(l, kv{k, v})
	}
	sort.Slice(l, func(i, j int) bool { return l[i].v > l[j].v })
	for _, x := range l[:min(6, len(l))] {
		fmt.Printf("  mã nhánh %s: %d nút\n", x.k, x.v)
	}
	fmt.Printf("có mục snap: %d; có IPv6: %d; kích thước trung bình %d byte\n", snap, v6, size/len(nodes))
	for d := 256; d > 246; d-- {
		fmt.Printf("  khoảng cách %d: %d nút (kỳ vọng %.1f)\n", d, dist[d], float64(len(nodes))/float64(int(1)<<(257-d)))
	}
}
