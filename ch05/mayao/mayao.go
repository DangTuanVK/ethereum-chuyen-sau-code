// Package mayao là máy ảo EVM thu nhỏ dùng để học: đủ các nhóm lệnh tính toán,
// bộ nhớ, lưu trữ và điều khiển, không có lệnh gọi, tạo hợp đồng và ghi sự kiện.
package mayao

import (
	"errors"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

type Word = uint256.Int

var (
	ErrHalt   = errors.New("dừng bất thường") // mất hết gas
	ErrRevert = errors.New("hoàn tác")        // giữ gas còn lại
)

// Frame là trạng thái máy của một khung thực thi.
type Frame struct {
	Code, Input []byte
	PC          uint64
	Gas         uint64
	Stack       []Word
	Mem         []byte
	Storage     map[Word]Word // giá trị hiện tại
	Original    map[Word]Word // giá trị đầu giao dịch
	Warm        map[Word]bool // slot đã truy cập
	Refund      int64
	Ret         []byte
	dests       map[uint64]bool
}

// op mô tả một lệnh: số phần tử lấy ra, số phần tử đưa vào, gas cố định, hàm thực hiện.
type op struct {
	in, out int
	gas     uint64
	run     func(f *Frame, a []Word) (push []Word, err error)
}

var table [256]*op

// Info trả về số phần tử lấy ra và đưa vào của một lệnh, ok = false nếu không hỗ trợ.
func Info(c byte) (in, out int, ok bool) {
	if table[c] == nil {
		return 0, 0, false
	}
	return table[c].in, table[c].out, true
}

// Run chạy khung tới khi dừng. Khi dừng bất thường, toàn bộ gas bị mất.
func Run(f *Frame) ([]byte, error) {
	f.dests = jumpDests(f.Code)
	before := clone(f.Storage)
	for {
		stop, err := f.step()
		if err != nil {
			f.Storage = before
			f.Refund = 0
			if err == ErrHalt {
				f.Gas, f.Ret = 0, nil
			}
			return f.Ret, err
		}
		if stop {
			return f.Ret, nil
		}
	}
}

// step thực hiện một lệnh: đọc, kiểm tra ngăn xếp, trừ gas, chạy, tăng pc.
func (f *Frame) step() (stop bool, err error) {
	var c byte // vượt cuối mã: STOP (0x00)
	if f.PC < uint64(len(f.Code)) {
		c = f.Code[f.PC]
	}
	if c == 0x00 {
		return true, nil
	}
	o := table[c]
	if o == nil || len(f.Stack) < o.in || len(f.Stack)-o.in+o.out > 1024 {
		return false, ErrHalt
	}
	if !f.charge(o.gas) {
		return false, ErrHalt
	}
	args := make([]Word, o.in) // args[0] là đỉnh ngăn xếp
	for i := range args {
		args[i] = f.Stack[len(f.Stack)-1-i]
	}
	f.Stack = f.Stack[:len(f.Stack)-o.in]
	push, err := o.run(f, args)
	if err != nil {
		return false, err
	}
	f.Stack = append(f.Stack, push...)
	f.PC++
	return c == 0xf3, nil
}

func (f *Frame) charge(g uint64) bool {
	if f.Gas < g {
		return false
	}
	f.Gas -= g
	return true
}

// expand mở rộng bộ nhớ để chứa đoạn [off, off+size) và trừ phần chênh lệch phí.
func (f *Frame) expand(off, size Word) (o, s uint64, ok bool) {
	if size.IsZero() {
		return 0, 0, true
	}
	if !off.IsUint64() || !size.IsUint64() || off.Uint64() > 1<<32 || size.Uint64() > 1<<32 {
		return 0, 0, false
	}
	o, s = off.Uint64(), size.Uint64()
	words := (o + s + 31) / 32
	old := uint64(len(f.Mem)) / 32
	if words > old {
		if !f.charge(memCost(words) - memCost(old)) {
			return 0, 0, false
		}
		f.Mem = append(f.Mem, make([]byte, (words-old)*32)...)
	}
	return o, s, true
}

func memCost(w uint64) uint64 { return 3*w + w*w/512 }

// jumpDests trả về các vị trí JUMPDEST không nằm trong dữ liệu của lệnh PUSH.
func jumpDests(code []byte) map[uint64]bool {
	d := map[uint64]bool{}
	for pc := 0; pc < len(code); pc++ {
		switch c := code[pc]; {
		case c == 0x5b:
			d[uint64(pc)] = true
		case c >= 0x60 && c <= 0x7f:
			pc += int(c) - 0x5f
		}
	}
	return d
}

func clone(m map[Word]Word) map[Word]Word {
	c := make(map[Word]Word, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// pure đăng ký lệnh chỉ phụ thuộc vào toán hạng.
func pure(code byte, in int, gas uint64, g func(a []Word) Word) {
	table[code] = &op{in, 1, gas, func(_ *Frame, a []Word) ([]Word, error) { return []Word{g(a)}, nil }}
}

func boolWord(b bool) (w Word) {
	if b {
		w.SetOne()
	}
	return
}

func init() {
	pure(0x01, 2, 3, func(a []Word) (z Word) { z.Add(&a[0], &a[1]); return })
	pure(0x02, 2, 5, func(a []Word) (z Word) { z.Mul(&a[0], &a[1]); return })
	pure(0x03, 2, 3, func(a []Word) (z Word) { z.Sub(&a[0], &a[1]); return })
	pure(0x04, 2, 5, func(a []Word) (z Word) { z.Div(&a[0], &a[1]); return })
	pure(0x05, 2, 5, func(a []Word) (z Word) { z.SDiv(&a[0], &a[1]); return })
	pure(0x06, 2, 5, func(a []Word) (z Word) { z.Mod(&a[0], &a[1]); return })
	pure(0x07, 2, 5, func(a []Word) (z Word) { z.SMod(&a[0], &a[1]); return })
	pure(0x08, 3, 8, func(a []Word) (z Word) { z.AddMod(&a[0], &a[1], &a[2]); return })
	pure(0x09, 3, 8, func(a []Word) (z Word) { z.MulMod(&a[0], &a[1], &a[2]); return })
	pure(0x0b, 2, 5, func(a []Word) (z Word) { z.ExtendSign(&a[1], &a[0]); return })
	pure(0x10, 2, 3, func(a []Word) Word { return boolWord(a[0].Lt(&a[1])) })
	pure(0x11, 2, 3, func(a []Word) Word { return boolWord(a[0].Gt(&a[1])) })
	pure(0x12, 2, 3, func(a []Word) Word { return boolWord(a[0].Slt(&a[1])) })
	pure(0x13, 2, 3, func(a []Word) Word { return boolWord(a[0].Sgt(&a[1])) })
	pure(0x14, 2, 3, func(a []Word) Word { return boolWord(a[0].Eq(&a[1])) })
	pure(0x15, 1, 3, func(a []Word) Word { return boolWord(a[0].IsZero()) })
	pure(0x16, 2, 3, func(a []Word) (z Word) { z.And(&a[0], &a[1]); return })
	pure(0x17, 2, 3, func(a []Word) (z Word) { z.Or(&a[0], &a[1]); return })
	pure(0x18, 2, 3, func(a []Word) (z Word) { z.Xor(&a[0], &a[1]); return })
	pure(0x19, 1, 3, func(a []Word) (z Word) { z.Not(&a[0]); return })
	pure(0x1a, 2, 3, func(a []Word) Word { a[1].Byte(&a[0]); return a[1] })
	pure(0x1b, 2, 3, func(a []Word) (z Word) {
		if a[0].LtUint64(256) {
			z.Lsh(&a[1], uint(a[0].Uint64()))
		}
		return
	})
	pure(0x1c, 2, 3, func(a []Word) (z Word) {
		if a[0].LtUint64(256) {
			z.Rsh(&a[1], uint(a[0].Uint64()))
		}
		return
	})
	pure(0x1d, 2, 3, func(a []Word) (z Word) { // SAR giữ bit dấu
		n := uint(255)
		if a[0].LtUint64(255) {
			n = uint(a[0].Uint64())
		}
		z.SRsh(&a[1], n)
		return
	})
	pure(0x1e, 1, 5, func(a []Word) (z Word) { z.SetUint64(uint64(256 - a[0].BitLen())); return })

	// EXP: 10 gas và 50 gas cho mỗi byte của số mũ.
	table[0x0a] = &op{2, 1, 10, func(f *Frame, a []Word) ([]Word, error) {
		if !f.charge(50 * uint64((a[1].BitLen()+7)/8)) {
			return nil, ErrHalt
		}
		var z Word
		z.Exp(&a[0], &a[1])
		return []Word{z}, nil
	}}
	// KECCAK256: 30 gas, 6 gas cho mỗi từ, cộng phí bộ nhớ.
	table[0x20] = &op{2, 1, 30, func(f *Frame, a []Word) ([]Word, error) {
		o, s, ok := f.expand(a[0], a[1])
		if !ok || !f.charge(6*((s+31)/32)) {
			return nil, ErrHalt
		}
		var z Word
		z.SetBytes(crypto.Keccak256(f.Mem[o : o+s]))
		return []Word{z}, nil
	}}
	table[0x35] = &op{1, 1, 3, func(f *Frame, a []Word) ([]Word, error) { // CALLDATALOAD
		var b [32]byte
		if a[0].IsUint64() && a[0].Uint64() < uint64(len(f.Input)) {
			copy(b[:], f.Input[a[0].Uint64():])
		}
		var z Word
		z.SetBytes(b[:])
		return []Word{z}, nil
	}}
	table[0x36] = &op{0, 1, 2, func(f *Frame, _ []Word) ([]Word, error) { return []Word{*uint256.NewInt(uint64(len(f.Input)))}, nil }}
	table[0x50] = &op{1, 0, 2, func(*Frame, []Word) ([]Word, error) { return nil, nil }}
	table[0x51] = &op{1, 1, 3, func(f *Frame, a []Word) ([]Word, error) { // MLOAD
		o, _, ok := f.expand(a[0], *uint256.NewInt(32))
		if !ok {
			return nil, ErrHalt
		}
		var z Word
		z.SetBytes(f.Mem[o : o+32])
		return []Word{z}, nil
	}}
	table[0x52] = &op{2, 0, 3, func(f *Frame, a []Word) ([]Word, error) { // MSTORE
		o, _, ok := f.expand(a[0], *uint256.NewInt(32))
		if !ok {
			return nil, ErrHalt
		}
		b := a[1].Bytes32()
		copy(f.Mem[o:], b[:])
		return nil, nil
	}}
	table[0x53] = &op{2, 0, 3, func(f *Frame, a []Word) ([]Word, error) { // MSTORE8
		o, _, ok := f.expand(a[0], *uint256.NewInt(1))
		if !ok {
			return nil, ErrHalt
		}
		f.Mem[o] = byte(a[1].Uint64())
		return nil, nil
	}}
	table[0x54] = &op{1, 1, 0, sload}
	table[0x55] = &op{2, 0, 0, sstore}
	table[0x56] = &op{1, 0, 8, func(f *Frame, a []Word) ([]Word, error) { return nil, f.jump(a[0]) }}
	table[0x57] = &op{2, 0, 10, func(f *Frame, a []Word) ([]Word, error) {
		if a[1].IsZero() {
			return nil, nil
		}
		return nil, f.jump(a[0])
	}}
	table[0x58] = &op{0, 1, 2, func(f *Frame, _ []Word) ([]Word, error) { return []Word{*uint256.NewInt(f.PC)}, nil }}
	table[0x59] = &op{0, 1, 2, func(f *Frame, _ []Word) ([]Word, error) { return []Word{*uint256.NewInt(uint64(len(f.Mem)))}, nil }}
	table[0x5a] = &op{0, 1, 2, func(f *Frame, _ []Word) ([]Word, error) { return []Word{*uint256.NewInt(f.Gas)}, nil }}
	table[0x5b] = &op{0, 0, 1, func(*Frame, []Word) ([]Word, error) { return nil, nil }}
	for n := 0; n <= 32; n++ { // PUSH0 tới PUSH32
		gas := uint64(3)
		if n == 0 {
			gas = 2
		}
		table[0x5f+n] = &op{0, 1, gas, func(f *Frame, _ []Word) ([]Word, error) {
			b := make([]byte, n)
			if f.PC+1 < uint64(len(f.Code)) {
				copy(b, f.Code[f.PC+1:]) // phần thiếu là 0
			}
			f.PC += uint64(n)
			var z Word
			z.SetBytes(b)
			return []Word{z}, nil
		}}
	}
	for n := 1; n <= 16; n++ { // DUPn lấy n phần tử, trả lại n+1 phần tử
		table[0x7f+n] = &op{n, n + 1, 3, func(_ *Frame, a []Word) ([]Word, error) {
			return append(reverse(a), a[n-1]), nil
		}}
		table[0x8f+n] = &op{n + 1, n + 1, 3, func(_ *Frame, a []Word) ([]Word, error) {
			a[0], a[n] = a[n], a[0]
			return reverse(a), nil
		}}
	}
	end := func(e error) func(*Frame, []Word) ([]Word, error) {
		return func(f *Frame, a []Word) ([]Word, error) {
			o, s, ok := f.expand(a[0], a[1])
			if !ok {
				return nil, ErrHalt
			}
			f.Ret = append([]byte{}, f.Mem[o:o+s]...)
			return nil, e
		}
	}
	table[0xf3] = &op{2, 0, 0, end(nil)}       // RETURN
	table[0xfd] = &op{2, 0, 0, end(ErrRevert)} // REVERT
}

// reverse trả về bản sao với đỉnh ngăn xếp nằm cuối.
func reverse(a []Word) []Word {
	r := make([]Word, len(a), len(a)+1)
	for i := range a {
		r[len(a)-1-i] = a[i]
	}
	return r
}

func (f *Frame) jump(dest Word) error {
	if !dest.IsUint64() || !f.dests[dest.Uint64()] {
		return ErrHalt
	}
	f.PC = dest.Uint64() - 1 // step sẽ cộng 1
	return nil
}

// touch đánh dấu slot đã truy cập và cho biết trước đó đã truy cập hay chưa.
func (f *Frame) touch(k Word) bool {
	was := f.Warm[k]
	f.Warm[k] = true
	return was
}

func sload(f *Frame, a []Word) ([]Word, error) {
	cost := uint64(2100)
	if f.touch(a[0]) {
		cost = 100
	}
	if !f.charge(cost) {
		return nil, ErrHalt
	}
	return []Word{f.Storage[a[0]]}, nil
}

func sstore(f *Frame, a []Word) ([]Word, error) {
	if f.Gas <= 2300 {
		return nil, ErrHalt
	}
	k, v := a[0], a[1]
	cur, orig := f.Storage[k], f.Original[k]
	cost := uint64(0)
	if !f.touch(k) {
		cost = 2100
	}
	switch {
	case cur == v || cur != orig: // không đổi, hoặc đã sửa trong giao dịch này
		cost += 100
	case orig.IsZero():
		cost += 20000
	default:
		cost += 2900
	}
	if cur != v {
		if !orig.IsZero() {
			if cur.IsZero() {
				f.Refund -= 4800
			} else if v.IsZero() {
				f.Refund += 4800
			}
		}
		if v == orig {
			if orig.IsZero() {
				f.Refund += 19900
			} else {
				f.Refund += 2800
			}
		}
	}
	if !f.charge(cost) {
		return nil, ErrHalt
	}
	f.Storage[k] = v
	return nil, nil
}
