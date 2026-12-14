// Bắt tay discv5 giữa hai nút thật trên địa chỉ nội bộ: gỡ mặt nạ tiêu đề của từng gói UDP.
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/p2p/discover"
	"github.com/ethereum/go-ethereum/p2p/enode"
)

var (
	mu    sync.Mutex
	ids   = map[uint16]enode.ID{} // cổng UDP -> định danh nút
	names = map[uint16]string{}
	t0    time.Time
)

// tap gỡ mặt nạ tiêu đề của mỗi gói gửi đi bằng 16 byte đầu của định danh bên nhận.
type tap struct {
	*net.UDPConn
	from string
}

func (t tap) WriteToUDPAddrPort(b []byte, a netip.AddrPort) (int, error) {
	mu.Lock()
	dest := ids[a.Port()]
	blk := mang.Must(aes.NewCipher(dest[:16]))
	head := make([]byte, 23)
	cipher.NewCTR(blk, b[:16]).XORKeyStream(head, b[16:39])
	flag, auth := head[8], int(binary.BigEndian.Uint16(head[21:23]))
	if string(head[:6]) != "discv5" {
		panic("tiêu đề không bắt đầu bằng discv5")
	}
	fmt.Printf("%5.2f ms  %s -> %s  %3d byte  flag %d  nonce %x  authdata %3d  bản tin %3d\n",
		float64(time.Since(t0).Microseconds())/1000, t.from, names[a.Port()], len(b), flag, head[9:13], auth, len(b)-39-auth)
	mu.Unlock()
	return t.UDPConn.WriteToUDPAddrPort(b, a)
}

func start(name string) *discover.UDPv5 {
	key := mang.Must(crypto.GenerateKey())
	ln := enode.NewLocalNode(mang.Must(enode.OpenDB("")), key)
	c := mang.Must(net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}))
	port := c.LocalAddr().(*net.UDPAddr).Port
	ln.SetStaticIP(net.IPv4(127, 0, 0, 1))
	ln.SetFallbackUDP(port)
	mu.Lock()
	ids[uint16(port)], names[uint16(port)] = ln.ID(), name
	mu.Unlock()
	return mang.Must(discover.ListenV5(tap{c, name}, ln, discover.Config{PrivateKey: key, RefreshInterval: time.Hour, PingInterval: time.Hour}))
}

func main() {
	A, B := start("A"), start("B")
	defer A.Close()
	defer B.Close()
	fmt.Printf("bản ghi ENR của A: %d byte, seq %d\n", len(A.Self().String()), A.Self().Seq())
	step := func(what string, f func() error) {
		time.Sleep(300 * time.Millisecond)
		fmt.Println("==", what)
		mu.Lock()
		t0 = time.Now()
		mu.Unlock()
		err := f()
		time.Sleep(200 * time.Millisecond)
		fmt.Println("   kết quả:", err)
	}
	step("A gửi PING tới B lần đầu", func() error { _, err := A.Ping(B.Self()); return err })
	step("A gửi PING lần hai", func() error { _, err := A.Ping(B.Self()); return err })
	step("B gửi PING tới A", func() error { _, err := B.Ping(A.Self()); return err })
	step("A hỏi bản ghi của B (FINDNODE khoảng cách 0)", func() error {
		n, err := A.RequestENR(B.Self())
		if err == nil {
			fmt.Printf("   bản ghi nhận được: seq %d, cổng UDP %d\n", n.Seq(), n.UDP())
		}
		return err
	})
}
