// Mạng discv4 thật trên địa chỉ nội bộ: nhiều nút trong một chương trình, đếm gói tin UDP.
package main

import (
	"fmt"
	"net"
	"net/netip"
	"sort"
	"sync"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/p2p/discover"
	"github.com/ethereum/go-ethereum/p2p/enode"
)

// tap đếm gói tin theo loại; byte thứ 98 của gói là loại (sau hash 32 byte và chữ ký 65 byte).
type tap struct {
	*net.UDPConn
	mu  *sync.Mutex
	cnt map[byte]int
	sz  map[byte]int
}

func (t tap) WriteToUDPAddrPort(b []byte, a netip.AddrPort) (int, error) {
	t.mu.Lock()
	t.cnt[b[97]]++
	t.sz[b[97]] += len(b)
	t.mu.Unlock()
	return t.UDPConn.WriteToUDPAddrPort(b, a)
}

func main() {
	const N = 120
	var mu sync.Mutex
	cnt, sz := map[byte]int{}, map[byte]int{}
	var nodes []*discover.UDPv4
	var boot []*enode.Node
	for i := 0; i < N; i++ {
		key := mang.Must(crypto.GenerateKey())
		db := mang.Must(enode.OpenDB(""))
		ln := enode.NewLocalNode(db, key)
		c := mang.Must(net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}))
		ln.SetStaticIP(net.IPv4(127, 0, 0, 1))
		ln.SetFallbackUDP(c.LocalAddr().(*net.UDPAddr).Port)
		u := mang.Must(discover.ListenV4(tap{c, &mu, cnt, sz}, ln, discover.Config{PrivateKey: key, Bootnodes: boot, RefreshInterval: time.Hour, PingInterval: time.Second, NoFindnodeLivenessCheck: true}))
		defer u.Close()
		if i == 0 {
			boot = []*enode.Node{u.Self()} // mọi nút chỉ biết nút đầu tiên
		}
		nodes = append(nodes, u)
	}
	for _, s := range []int{2, 8, 20} { // mỗi nút tự tra cứu chính mình khi khởi động
		time.Sleep(time.Duration(s) * time.Second)
		var l []int
		for _, n := range nodes {
			k := 0
			for _, b := range n.TableBuckets() {
				k += len(b)
			}
			l = append(l, k)
		}
		sort.Ints(l)
		fmt.Printf("bảng định tuyến: ít nhất %d, trung vị %d, nhiều nhất %d mục\n", l[0], l[N/2], l[N-1])
	}
	mu.Lock()
	for k := range cnt {
		delete(cnt, k)
		delete(sz, k)
	}
	mu.Unlock()
	ok := 0
	const T = 40
	t0 := time.Now()
	for i := 0; i < T; i++ {
		target := nodes[(i*7+50)%N].Self()
		for _, x := range nodes[i].LookupPubkey(target.Pubkey()) {
			if x.ID() == target.ID() {
				ok++
			}
		}
	}
	d := time.Since(t0)
	mu.Lock()
	fmt.Printf("%d lần tra cứu: tìm thấy %d, trung bình %.0f ms\n", T, ok, float64(d.Milliseconds())/T)
	for _, x := range []struct {
		t byte
		n string
	}{{1, "Ping"}, {2, "Pong"}, {3, "FindNode"}, {4, "Neighbors"}, {5, "ENRRequest"}, {6, "ENRResponse"}} {
		if cnt[x.t] > 0 {
			fmt.Printf("  %-12s %5.1f gói mỗi tra cứu, %4d byte mỗi gói\n", x.n, float64(cnt[x.t])/T, sz[x.t]/cnt[x.t])
		}
	}
	mu.Unlock()
}
