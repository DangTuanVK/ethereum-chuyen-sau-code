// Bắt tay RLPx giữa hai nút trong cùng chương trình: đếm byte trên đường truyền và đo thời gian.
package main

import (
	"bytes"
	"fmt"
	"net"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/p2p/rlpx"
)

// tap ghi lại kích thước từng lần ghi.
type tap struct {
	net.Conn
	name  string
	sizes *[]string
}

func (t tap) Write(b []byte) (int, error) {
	*t.sizes = append(*t.sizes, fmt.Sprintf("%s: %d byte", t.name, len(b)))
	return t.Conn.Write(b)
}

func main() {
	l := mang.Must(net.Listen("tcp", "127.0.0.1:0"))
	var log []string
	ka, kb := mang.Must(crypto.GenerateKey()), mang.Must(crypto.GenerateKey())
	done := make(chan *rlpx.Conn)
	go func() {
		c := mang.Must(l.Accept())
		r := rlpx.NewConn(tap{c, "B gửi ack", &log}, nil)
		pub := mang.Must(r.Handshake(kb))
		fmt.Println("B xác định được khóa của A:", pub.Equal(&ka.PublicKey))
		done <- r
	}()
	c := mang.Must(net.Dial("tcp", l.Addr().String()))
	t := time.Now()
	a := rlpx.NewConn(tap{c, "A gửi auth", &log}, &kb.PublicKey)
	mang.Must(a.Handshake(ka))
	d := time.Since(t)
	b := <-done
	for _, s := range log {
		fmt.Println(" ", s)
	}
	fmt.Printf("thời gian bắt tay: %.2f ms\n", float64(d.Microseconds())/1000)
	log = nil
	a.SetSnappy(true)
	b.SetSnappy(true)
	for _, m := range [][]byte{[]byte("0123456789abcdef"), bytes.Repeat([]byte{0}, 100000)} {
		go a.Write(0x11, m)
		code, data, n, err := b.Read()
		if err != nil || !bytes.Equal(data, m) {
			panic(err)
		}
		fmt.Printf("bản tin mã %#x, %d byte, sau nén %d byte\n", code, len(m), n)
	}
	time.Sleep(10 * time.Millisecond)
	fmt.Println(" ", log)
}
