// Bộ mã hóa và giải mã RLP tối giản, đối chiếu với gói rlp của Geth.
package main

import (
	"bytes"
	"errors"
	"fmt"

	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

// Item là một chuỗi byte hoặc một danh sách Item.
type Item struct {
	Str    []byte
	List   []Item
	IsList bool
}

func S(b ...byte) Item  { return Item{Str: b} }
func L(xs ...Item) Item { return Item{List: xs, IsList: true} }

// bigEndian viết số nguyên dương không có byte 0 đứng đầu.
func bigEndian(x int) (b []byte) {
	for ; x > 0; x >>= 8 {
		b = append([]byte{byte(x)}, b...)
	}
	return b
}

// header tạo phần đầu cho nội dung dài size byte.
func header(base byte, size int) []byte {
	if size <= 55 {
		return []byte{base + byte(size)}
	}
	be := bigEndian(size)
	return append([]byte{base + 55 + byte(len(be))}, be...)
}

// Encode mã hóa một Item.
func Encode(it Item) []byte {
	if !it.IsList {
		if len(it.Str) == 1 && it.Str[0] < 0x80 {
			return it.Str
		}
		return append(header(0x80, len(it.Str)), it.Str...)
	}
	var body []byte
	for _, x := range it.List {
		body = append(body, Encode(x)...)
	}
	return append(header(0xc0, len(body)), body...)
}

var errBad = errors.New("RLP không hợp lệ")

// Decode đọc một Item ở đầu b và trả về phần còn lại.
func Decode(b []byte) (Item, []byte, error) {
	if len(b) == 0 {
		return Item{}, nil, errBad
	}
	t := b[0]
	if t < 0x80 {
		return S(t), b[1:], nil
	}
	base := byte(0x80)
	if t >= 0xc0 {
		base = 0xc0
	}
	size, b := int(t-base), b[1:]
	if size > 55 { // dạng dài: đọc độ dài của độ dài
		k := size - 55
		if len(b) < k || k > 4 || b[0] == 0 {
			return Item{}, nil, errBad
		}
		size = 0
		for _, c := range b[:k] {
			size = size<<8 | int(c)
		}
		if b = b[k:]; size <= 55 {
			return Item{}, nil, errBad
		}
	}
	if len(b) < size {
		return Item{}, nil, errBad
	}
	body, rest := b[:size], b[size:]
	if base == 0x80 {
		if size == 1 && body[0] < 0x80 {
			return Item{}, nil, errBad
		}
		return Item{Str: body}, rest, nil
	}
	out := L()
	for len(body) > 0 {
		x, r, err := Decode(body)
		if err != nil {
			return Item{}, nil, err
		}
		out.List, body = append(out.List, x), r
	}
	return out, rest, nil
}

func main() {
	demo := L(Item{Str: []byte("cat")}, L(), Item{Str: bigEndian(1024)}, S(15))
	enc := Encode(demo)
	ref, _ := gethrlp.EncodeToBytes([]any{"cat", []any{}, uint(1024), uint(15)})
	fmt.Printf("(\"cat\", (), 1024, 15) -> %x, khớp Geth: %v\n", enc, bytes.Equal(enc, ref))
	for _, n := range []int{0, 55, 56, 1024, 70000} {
		a := Encode(Item{Str: bytes.Repeat([]byte{0xaa}, n)})
		g, _ := gethrlp.EncodeToBytes(bytes.Repeat([]byte{0xaa}, n))
		fmt.Printf("chuỗi %5d byte: phần đầu %x, khớp Geth: %v\n", n, a[:len(a)-n], bytes.Equal(a, g))
	}
	dec, rest, err := Decode(enc)
	fmt.Printf("giải mã: %d phần tử, dư %d byte, lỗi %v, mã hóa lại khớp: %v\n", len(dec.List), len(rest), err, bytes.Equal(Encode(dec), enc))
	for _, bad := range [][]byte{{0x81, 0x05}, {0xb8, 0x03, 1, 2, 3}, {0x83, 1, 2}, {0xb8}} {
		_, _, err := Decode(bad)
		var v []byte
		fmt.Printf("%x: ta %v; Geth: %v\n", bad, err, gethrlp.DecodeBytes(bad, &v))
	}
}
