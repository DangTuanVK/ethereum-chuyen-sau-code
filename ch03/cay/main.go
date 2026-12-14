// Cây Merkle Patricia tối giản, đối chiếu với gói trie của Geth.
package main

import (
	"bytes"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"

	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

// Node là *Leaf, *Ext hoặc *Branch; nil là cây rỗng.
type Node interface{}

type Leaf struct{ Path, Val []byte }
type Ext struct {
	Path []byte
	Next Node
}
type Branch struct {
	Child [16]Node
	Val   []byte
}

// nibbles tách mỗi byte thành hai nửa 4 bit.
func nibbles(key []byte) []byte {
	out := make([]byte, 0, 2*len(key))
	for _, b := range key {
		out = append(out, b>>4, b&15)
	}
	return out
}

// hexPrefix nén đường đi và gắn cờ lá, cờ lẻ.
func hexPrefix(p []byte, leaf bool) []byte {
	flag := byte(0)
	if leaf {
		flag = 2
	}
	if len(p)%2 == 1 {
		p = append([]byte{flag | 1}, p...)
	} else {
		p = append([]byte{flag, 0}, p...)
	}
	out := make([]byte, len(p)/2)
	for i := range out {
		out[i] = p[2*i]<<4 | p[2*i+1]
	}
	return out
}

func common(a, b []byte) int {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return i
}

// Insert đặt giá trị v tại đường đi p và trả về nút thay thế n.
func Insert(n Node, p, v []byte) Node {
	switch n := n.(type) {
	case nil:
		return &Leaf{p, v}
	case *Leaf:
		k := common(p, n.Path)
		if k == len(p) && k == len(n.Path) {
			return &Leaf{p, v}
		}
		b := &Branch{}
		b.put(n.Path[k:], n.Val)
		b.put(p[k:], v)
		return extend(p[:k], b)
	case *Ext:
		k := common(p, n.Path)
		if k == len(n.Path) {
			return &Ext{n.Path, Insert(n.Next, p[k:], v)}
		}
		b := &Branch{}
		b.Child[n.Path[k]] = extend(n.Path[k+1:], n.Next)
		b.put(p[k:], v)
		return extend(p[:k], b)
	case *Branch:
		c := *n
		c.put(p, v)
		return &c
	}
	panic("nút lạ")
}

// put chèn vào nút nhánh theo nửa byte đầu của p.
func (b *Branch) put(p, v []byte) {
	if len(p) == 0 {
		b.Val = v
		return
	}
	b.Child[p[0]] = Insert(b.Child[p[0]], p[1:], v)
}

// extend thêm nút mở rộng khi đường đi không rỗng.
func extend(p []byte, n Node) Node {
	if len(p) == 0 {
		return n
	}
	return &Ext{p, n}
}

// encode trả về mã hóa RLP của nút.
func encode(n Node) []byte {
	var item any
	switch n := n.(type) {
	case nil:
		item = []byte{}
	case *Leaf:
		item = []any{hexPrefix(n.Path, true), n.Val}
	case *Ext:
		item = []any{hexPrefix(n.Path, false), ref(n.Next)}
	case *Branch:
		var l []any
		for _, c := range n.Child {
			l = append(l, ref(c))
		}
		item = append(l, n.Val)
	}
	out, err := rlp.EncodeToBytes(item)
	if err != nil {
		panic(err)
	}
	return out
}

// ref là phần mà nút cha lưu: cả nút nếu ngắn hơn 32 byte, nếu không là hash.
func ref(n Node) any {
	e := encode(n)
	if len(e) < 32 {
		return rlp.RawValue(e)
	}
	return crypto.Keccak256(e)
}

func Root(n Node) []byte { return crypto.Keccak256(encode(n)) }

func show(n Node, indent string) {
	e := encode(n)
	how := "nhúng"
	if len(e) >= 32 {
		how = fmt.Sprintf("%x", crypto.Keccak256(e)[:4])
	}
	switch n := n.(type) {
	case *Leaf:
		fmt.Printf("lá %x = %q, HP %x, %d byte, %s\n", n.Path, n.Val, hexPrefix(n.Path, true), len(e), how)
	case *Ext:
		fmt.Printf("mở rộng %x, HP %x, %d byte, %s\n%s  └ ", n.Path, hexPrefix(n.Path, false), len(e), how, indent)
		show(n.Next, indent+"    ")
	case *Branch:
		fmt.Printf("nhánh giá trị=%q, %d byte, %s\n", n.Val, len(e), how)
		for i, c := range n.Child {
			if c != nil {
				fmt.Printf("%s  [%x] ", indent, i)
				show(c, indent+"    ")
			}
		}
	}
}

func gethRoot(kv map[string]string) []byte {
	t := trie.NewEmpty(triedb.NewDatabase(rawdb.NewMemoryDatabase(), nil))
	for k, v := range kv {
		t.MustUpdate([]byte(k), []byte(v))
	}
	return t.Hash().Bytes()
}

func main() {
	fmt.Printf("gốc của cây rỗng: %x\n", Root(nil))
	var t Node
	kv := map[string]string{}
	for _, p := range [][2]string{{"do", "verb"}, {"horse", "stallion"}, {"doge", "coin"}, {"dog", "puppy"}} {
		t = Insert(t, nibbles([]byte(p[0])), []byte(p[1]))
		kv[p[0]] = p[1]
		fmt.Printf("\nsau khi chèn %q (%x):\n", p[0], nibbles([]byte(p[0])))
		show(t, "")
		fmt.Printf("gốc %x, khớp Geth: %v\n", Root(t), bytes.Equal(Root(t), gethRoot(kv)))
	}
	// Thứ tự chèn không ảnh hưởng tới gốc; thử 1000 cây ngẫu nhiên.
	r, ok := rand.New(rand.NewSource(1)), true
	for i := 0; i < 1000; i++ {
		kv := map[string]string{}
		for j := r.Intn(40) + 1; j > 0; j-- {
			k := make([]byte, 3)
			k[0], k[1], k[2] = byte(r.Intn(3)), byte(r.Intn(256)), byte(r.Intn(3))
			kv[string(k)] = strings.Repeat("v", r.Intn(40)+1)
		}
		keys := slices.Collect(maps.Keys(kv))
		var a, b Node
		for j := range keys {
			a = Insert(a, nibbles([]byte(keys[j])), []byte(kv[keys[j]]))
			k := keys[len(keys)-1-j]
			b = Insert(b, nibbles([]byte(k)), []byte(kv[k]))
		}
		ok = ok && bytes.Equal(Root(a), Root(b)) && bytes.Equal(Root(a), gethRoot(kv))
	}
	fmt.Println("\n1000 cây ngẫu nhiên, hai thứ tự chèn, khớp Geth:", ok)
}
