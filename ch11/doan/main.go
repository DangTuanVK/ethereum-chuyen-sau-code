// Bằng chứng cho một đoạn tài khoản liên tiếp, như giao thức snap dùng.
package main

import (
	"bytes"
	"fmt"
	"math/big"
	"sort"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethdb/memorydb"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
	"github.com/holiman/uint256"
)

func main() {
	const N = 20000
	t := trie.NewEmpty(triedb.NewDatabase(rawdb.NewMemoryDatabase(), nil))
	type kv struct{ k, v []byte }
	var all []kv
	for i := int64(0); i < N; i++ {
		k := crypto.Keccak256(common.BigToAddress(big.NewInt(i + 1)).Bytes())
		acc := types.StateAccount{Nonce: uint64(i % 7), Balance: uint256.NewInt(uint64(i) * 1e15), Root: types.EmptyRootHash, CodeHash: types.EmptyCodeHash.Bytes()}
		v := mang.Must(rlp.EncodeToBytes(&acc))
		mang.Must(0, t.Update(k, v))
		all = append(all, kv{k, v})
	}
	root := t.Hash()
	sort.Slice(all, func(i, j int) bool { return bytes.Compare(all[i].k, all[j].k) < 0 })
	fmt.Println(N, "tài khoản, gốc", root.Hex()[:12])
	for _, n := range []int{1, 100, 1000, 10000} {
		s := 5000
		proof := memorydb.New()
		mang.Must(0, t.Prove(all[s].k, proof))
		mang.Must(0, t.Prove(all[s+n-1].k, proof))
		ps := 0
		it := proof.NewIterator(nil, nil)
		for it.Next() {
			ps += len(it.Value())
		}
		var ks, vs [][]byte
		data := 0
		for _, x := range all[s : s+n] {
			ks, vs = append(ks, x.k), append(vs, x.v)
			data += len(x.k) + len(x.v)
		}
		more, err := trie.VerifyRangeProof(root, all[s].k, ks, vs, proof)
		sz := 0
		for i := s; i < s+n && i < s+100; i++ {
			one := memorydb.New()
			mang.Must(0, t.Prove(all[i].k, one))
			it := one.NewIterator(nil, nil)
			for it.Next() {
				sz += len(it.Value())
			}
		}
		fmt.Printf("đoạn %5d tài khoản: dữ liệu %7d byte, bằng chứng %4d byte (%d nút), hợp lệ: %v, còn tài khoản phía sau: %v; bằng chứng riêng từng tài khoản khoảng %d byte\n", n, data, ps, proof.Len(), err == nil, more, sz/min(n, 100)*n)
		if n == 100 {
			k2, v2 := append(append([][]byte{}, ks[:50]...), ks[51:]...), append(append([][]byte{}, vs[:50]...), vs[51:]...)
			_, err := trie.VerifyRangeProof(root, all[s].k, k2, v2, proof)
			fmt.Println("  bỏ bớt một tài khoản ở giữa:", err != nil)
			vs[10] = vs[11]
			_, err = trie.VerifyRangeProof(root, all[s].k, ks, vs, proof)
			fmt.Println("  sửa một giá trị:", err != nil)
		}
	}
}
