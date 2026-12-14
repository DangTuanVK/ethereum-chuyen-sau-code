// Bộ mã hóa ABI thu nhỏ viết theo định nghĩa đệ quy, đối chiếu với accounts/abi của Geth.
package main

import (
	"bytes"
	"fmt"
	"math/big"
	"math/rand"
	"reflect"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Value là một giá trị ABI: hoặc một từ 32 byte, hoặc chuỗi byte, hoặc danh sách.
type Value struct {
	Word  []byte  // kiểu tĩnh cơ bản, đã đệm thành 32 byte
	Bytes []byte  // bytes hoặc string
	List  []Value // mảng hoặc bộ
	Kind  Kind
}

type Kind int

const (
	Elementary Kind = iota
	Blob            // bytes, string
	Tuple           // bộ, mảng có độ dài cố định
	Array           // mảng động: có độ dài ở đầu
)

func word(n int) []byte { return common.LeftPadBytes(big.NewInt(int64(n)).Bytes(), 32) }

// dynamic cho biết kiểu của giá trị là động hay tĩnh.
func (v Value) dynamic() bool {
	switch v.Kind {
	case Blob, Array:
		return true
	case Tuple:
		for _, x := range v.List {
			if x.dynamic() {
				return true
			}
		}
	}
	return false
}

// Encode cài đặt hàm enc của đặc tả ABI.
func Encode(v Value) []byte {
	switch v.Kind {
	case Elementary:
		return v.Word
	case Blob:
		n := (len(v.Bytes) + 31) / 32 * 32
		return append(word(len(v.Bytes)), common.RightPadBytes(v.Bytes, n)...)
	case Array:
		return append(word(len(v.List)), encodeTuple(v.List)...)
	default:
		return encodeTuple(v.List)
	}
}

// encodeTuple ghép phần đầu và phần đuôi của các thành phần.
func encodeTuple(list []Value) []byte {
	enc := make([][]byte, len(list))
	headLen := 0
	for i, x := range list {
		enc[i] = Encode(x)
		if x.dynamic() {
			headLen += 32
		} else {
			headLen += len(enc[i])
		}
	}
	var head, tail []byte
	for i, x := range list {
		if x.dynamic() {
			head = append(head, word(headLen+len(tail))...)
			tail = append(tail, enc[i]...)
		} else {
			head = append(head, enc[i]...)
		}
	}
	return append(head, tail...)
}

// random sinh một kiểu ABI ngẫu nhiên cùng một giá trị, ở dạng của Geth và dạng của chương trình này.
func random(r *rand.Rand, depth int) (name string, mk func() (reflect.Value, Value)) {
	k := r.Intn(8)
	if depth == 0 && k >= 6 {
		k = r.Intn(6)
	}
	switch k {
	case 0:
		return "uint256", func() (reflect.Value, Value) {
			b := make([]byte, r.Intn(33))
			r.Read(b)
			return reflect.ValueOf(new(big.Int).SetBytes(b)), Value{Word: common.LeftPadBytes(b, 32)}
		}
	case 1:
		return "address", func() (reflect.Value, Value) {
			var a common.Address
			r.Read(a[:])
			return reflect.ValueOf(a), Value{Word: common.LeftPadBytes(a[:], 32)}
		}
	case 2:
		return "bool", func() (reflect.Value, Value) {
			b := r.Intn(2)
			return reflect.ValueOf(b == 1), Value{Word: word(b)}
		}
	case 3:
		return "int64", func() (reflect.Value, Value) {
			x := int64(r.Uint64())
			w := bytes.Repeat([]byte{byte(x >> 63)}, 32)
			for i := 0; i < 8; i++ {
				w[31-i] = byte(x >> (8 * i))
			}
			return reflect.ValueOf(x), Value{Word: w}
		}
	case 4:
		return "bytes4", func() (reflect.Value, Value) {
			var b [4]byte
			r.Read(b[:])
			return reflect.ValueOf(b), Value{Word: common.RightPadBytes(b[:], 32)}
		}
	case 5:
		return "bytes", func() (reflect.Value, Value) {
			b := make([]byte, r.Intn(80))
			r.Read(b)
			return reflect.ValueOf(b), Value{Kind: Blob, Bytes: b}
		}
	default: // mảng động hoặc mảng cố định của một kiểu khác
		en, em := random(r, depth-1)
		fixed := 1 + r.Intn(3)
		name := en + "[]"
		if k == 7 {
			name = fmt.Sprintf("%s[%d]", en, fixed)
		}
		gt := mang.Must(abi.NewType(name, "", nil)).GetType()
		return name, func() (reflect.Value, Value) {
			n := fixed
			out := Value{Kind: Tuple}
			var g reflect.Value
			if k == 6 {
				n = r.Intn(4)
				out.Kind = Array
				g = reflect.MakeSlice(gt, n, n)
			} else {
				g = reflect.New(gt).Elem()
			}
			for i := 0; i < n; i++ {
				gv, v := em()
				g.Index(i).Set(gv)
				out.List = append(out.List, v)
			}
			return g, out
		}
	}
}

func main() {
	// Ví dụ của tài liệu: sam("dave", true, [1,2,3]).
	v := Value{Kind: Tuple, List: []Value{
		{Kind: Blob, Bytes: []byte("dave")},
		{Word: word(1)},
		{Kind: Array, List: []Value{{Word: word(1)}, {Word: word(2)}, {Word: word(3)}}},
	}}
	data := append(crypto.Keccak256([]byte("sam(bytes,bool,uint256[])"))[:4], Encode(v)...)
	fmt.Printf("sam: %d byte, chọn hàm %x\n", len(data), data[:4])
	for i := 4; i < len(data); i += 32 {
		fmt.Printf("  %03x %x\n", i-4, data[i:i+32])
	}

	r := rand.New(rand.NewSource(7))
	kinds := map[string]bool{}
	total, dyn := 0, 0
	const N = 50000
	for i := 0; i < N; i++ {
		var args abi.Arguments
		var gs []any
		tup := Value{Kind: Tuple}
		for k := 1 + r.Intn(5); k > 0; k-- {
			name, mk := random(r, 3)
			g, v := mk()
			kinds[name] = true
			args = append(args, abi.Argument{Type: mang.Must(abi.NewType(name, "", nil))})
			gs = append(gs, g.Interface())
			tup.List = append(tup.List, v)
		}
		want := mang.Must(args.Pack(gs...))
		got := Encode(tup)
		if !bytes.Equal(want, got) {
			fmt.Printf("KHÁC ở %d %v\n%x\n%x\n", i, args, want, got)
			return
		}
		// Giải mã lại bằng Geth.
		if back := mang.Must(args.Unpack(got)); len(back) != len(gs) {
			panic("giải mã")
		}
		total += len(got)
		if tup.dynamic() {
			dyn++
		}
	}
	fmt.Printf("%d danh sách tham số ngẫu nhiên, %d kiểu khác nhau, %d có kiểu động, %d byte: khớp với accounts/abi\n", N, len(kinds), dyn, total)
}
