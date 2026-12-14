// Đo độ sâu, độ dài bằng chứng và số nút phải băm lại theo kích thước cây.
package main

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethdb/memorydb"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/trie/trienode"
	"github.com/ethereum/go-ethereum/triedb"
	"github.com/holiman/uint256"
)

func key(i uint64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], i)
	return crypto.Keccak256(b[:])
}

func account(nonce uint64) []byte {
	b, _ := rlp.EncodeToBytes(&types.StateAccount{Nonce: nonce, Balance: uint256.NewInt(1e18), Root: types.EmptyRootHash, CodeHash: types.EmptyCodeHash[:]})
	return b
}

// expect là số nút nhánh trung bình bị chạm khi sửa m khóa trong cây n khóa,
// cộng m lá.
func expect(n, m float64) float64 {
	sum := m
	for j := 0.0; j < 20; j++ {
		w := math.Pow(16, j)
		p := 1 / w // xác suất một khóa đi qua một nút cụ thể ở tầng j
		// nút là nhánh khi có ít nhất hai khóa đi qua
		lam := (n - 1) * p
		sum += w * (1 - math.Pow(1-p, m)) * (1 - math.Exp(-lam))
	}
	return sum
}

func main() {
	const m = 1000
	fmt.Println("      N  độ sâu TB  log16 N  bằng chứng TB  nút ghi lại  ước lượng  m*(độ sâu)")
	for _, n := range []uint64{1000, 10000, 100000, 1000000} {
		db := triedb.NewDatabase(rawdb.NewMemoryDatabase(), nil)
		t := trie.NewEmpty(db)
		for i := uint64(0); i < n; i++ {
			t.MustUpdate(key(i), account(0))
		}
		t.Hash()
		depth, size := 0, 0
		for i := uint64(0); i < m; i++ {
			p := memorydb.New()
			if err := t.Prove(key(i*(n/m)), p); err != nil {
				panic(err)
			}
			it := p.NewIterator(nil, nil)
			for it.Next() {
				depth++
				size += len(it.Value())
			}
		}
		root, set := t.Commit(false)
		if err := db.Update(root, types.EmptyRootHash, 0, trienode.NewWithNodeSet(set), nil); err != nil {
			panic(err)
		}
		t2, err := trie.New(trie.TrieID(root), db)
		if err != nil {
			panic(err)
		}
		for i := uint64(0); i < m; i++ {
			t2.MustUpdate(key(i*(n/m)), account(1))
		}
		_, set = t2.Commit(false)
		up, _ := set.Size()
		d := float64(depth) / m
		fmt.Printf("%7d  %9.2f  %7.2f  %13.0f  %11d  %9.0f  %10.0f\n", n, d, math.Log(float64(n))/math.Log(16), float64(size)/m, up, expect(float64(n), m), d*m)
	}
	_ = common.Hash{}
	// Trạng thái nhỏ: Alice, Bob và token.
	kv := trie.NewEmpty(triedb.NewDatabase(rawdb.NewMemoryDatabase(), nil))
	for _, a := range []struct {
		name, addr string
		nonce      uint64
		eth        uint64
	}{{"Alice", "0x9d8A62f656a8d1615C1294fd71e9CFb3E4855A4F", 0, 5}, {"Bob", "0x3535353535353535353535353535353535353535", 0, 2}, {"token", "0x72665d3e94Cb4f374b7728F1ab21A3115C4D50Eb", 1, 0}} {
		k := crypto.Keccak256(common.HexToAddress(a.addr).Bytes())
		v, _ := rlp.EncodeToBytes(&types.StateAccount{Nonce: a.nonce, Balance: new(uint256.Int).Mul(uint256.NewInt(a.eth), uint256.NewInt(1e18)), Root: types.EmptyRootHash, CodeHash: types.EmptyCodeHash[:]})
		kv.MustUpdate(k, v)
		fmt.Printf("%-6s khóa %x, giá trị %d byte, gốc %x\n", a.name, k, len(v), kv.Hash().Bytes()[:8])
	}
}
