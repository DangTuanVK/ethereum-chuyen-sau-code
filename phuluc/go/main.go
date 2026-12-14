// Các cấu trúc Go dùng trong sách, gói trong một chương trình nhỏ (phụ lục về Go).
package main

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"sync"

	"github.com/holiman/uint256"
)

// TaiKhoan là một struct: các trường có tên và kiểu.
type TaiKhoan struct {
	Nonce  uint64
	SoDu   *uint256.Int
	MaHash [32]byte
}

// Rong là phương thức gắn với kiểu *TaiKhoan (bộ nhận là con trỏ).
func (t *TaiKhoan) Rong() bool {
	return t.Nonce == 0 && t.SoDu.IsZero() && t.MaHash == [32]byte{}
}

// TrangThai là một interface: mọi kiểu có hai phương thức này đều thỏa mãn.
type TrangThai interface {
	SoDu(addr string) *uint256.Int
	Chuyen(tu, den string, v *uint256.Int) error
}

var ErrKhongDu = errors.New("không đủ số dư")

// BoNho thỏa mãn TrangThai mà không cần khai báo.
type BoNho struct {
	mu sync.Mutex
	tk map[string]*TaiKhoan
}

func (b *BoNho) SoDu(addr string) *uint256.Int {
	if t, ok := b.tk[addr]; ok {
		return t.SoDu
	}
	return new(uint256.Int)
}

func (b *BoNho) Chuyen(tu, den string, v *uint256.Int) error {
	b.mu.Lock()
	defer b.mu.Unlock() // chạy khi hàm trả về, kể cả khi trả lỗi
	a := b.tk[tu]
	if a == nil || a.SoDu.Lt(v) {
		return fmt.Errorf("chuyển %v từ %s: %w", v, tu, ErrKhongDu)
	}
	if b.tk[den] == nil {
		b.tk[den] = &TaiKhoan{SoDu: new(uint256.Int)}
	}
	a.SoDu = new(uint256.Int).Sub(a.SoDu, v)
	b.tk[den].SoDu = new(uint256.Int).Add(b.tk[den].SoDu, v)
	a.Nonce++
	return nil
}

// Must là hàm tổng quát (generic), như mang.Must trong sách.
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	var s TrangThai = &BoNho{tk: map[string]*TaiKhoan{"alice": {SoDu: uint256.NewInt(100)}}}
	fmt.Println(s.Chuyen("alice", "bob", uint256.NewInt(30)))
	err := s.Chuyen("bob", "carol", uint256.NewInt(50))
	fmt.Println(err, errors.Is(err, ErrKhongDu))
	fmt.Println(s.SoDu("alice"), s.SoDu("bob"), s.SoDu("carol"))

	// Lát cắt và map; thứ tự duyệt map không cố định nên phải sắp xếp.
	tk := s.(*BoNho).tk
	var ten []string
	for k := range tk {
		ten = append(ten, k)
	}
	sort.Strings(ten)
	fmt.Println(ten, len(ten), cap(ten) >= len(ten), tk["alice"].Rong())

	// big.Int và uint256: phép toán ghi vào bộ nhận, không tạo giá trị mới.
	x := new(big.Int).Exp(big.NewInt(2), big.NewInt(256), nil)
	y := new(uint256.Int).Sub(new(uint256.Int), uint256.NewInt(1)) // 0 - 1 quay vòng
	fmt.Println(x.BitLen(), y.Hex()[:10], Must(uint256.FromHex("0x2a")))

	// Goroutine và kênh: ba việc chạy đồng thời, kết quả về qua kênh.
	kq := make(chan int, 3)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			kq <- i * i
		}()
	}
	wg.Wait()
	close(kq)
	tong := 0
	for v := range kq {
		tong += v
	}
	fmt.Println("tổng bình phương:", tong)
}
