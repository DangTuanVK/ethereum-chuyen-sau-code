// Số liệu cho mục bài toán có lời giải của chương 3.
package main

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"math/big"
	"reflect"
	"slices"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/ethdb/memorydb"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
	"github.com/ethereum/go-ethereum/triedb"
)

func build(kv map[string][]byte) *trie.Trie {
	t := trie.NewEmpty(triedb.NewDatabase(rawdb.NewMemoryDatabase(), nil))
	for k, v := range kv {
		t.MustUpdate([]byte(k), v)
	}
	t.Hash()
	return t
}

func dump(t *trie.Trie, key []byte) {
	p := memorydb.New()
	if err := t.Prove(key, p); err != nil {
		panic(err)
	}
	h := t.Hash().Bytes()
	var walk func(h []byte)
	walk = func(h []byte) {
		v, err := p.Get(h)
		if err != nil {
			return
		}
		fmt.Printf("  %x... %3d byte: %x\n", h[:4], len(v), v)
		for i := 0; i+32 <= len(v); i++ {
			if ok, _ := p.Has(v[i : i+32]); ok {
				walk(v[i : i+32])
			}
		}
	}
	walk(h)
}

func main() {
	fmt.Println("== 1. xóa khóa do")
	t := build(map[string][]byte{"horse": []byte("stallion"), "doge": []byte("coin"), "dog": []byte("puppy")})
	fmt.Printf("gốc %x\n", t.Hash())
	dump(t, []byte("doge"))

	fmt.Println("== 2. cây lưu trữ của token")
	n := mang.New()
	tk := hopdong.NewToken()
	_, r := n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(2e10), Gas: 2e6, Data: append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1000))...)})
	token := r.ContractAddress
	n.Send(mang.AliceKey, &types.DynamicFeeTx{ChainID: n.ChainID, Nonce: 1, GasTipCap: big.NewInt(1e9), GasFeeCap: big.NewInt(2e10), Gas: 1e5, To: &token, Data: tk.PackTransfer(mang.Bob, big.NewInt(70))})
	pos := func(a common.Address, s int64) common.Hash {
		return crypto.Keccak256Hash(common.LeftPadBytes(a[:], 32), common.BigToHash(big.NewInt(s)).Bytes())
	}
	st := map[string][]byte{}
	for _, e := range []struct {
		name string
		slot common.Hash
		val  int64
	}{{"totalSupply", common.Hash{}, 1000}, {"balanceOf[Alice]", pos(mang.Alice, 1), 930}, {"balanceOf[Bob]", pos(mang.Bob, 1), 70}} {
		v := mang.Must(rlp.EncodeToBytes(big.NewInt(e.val)))
		k := crypto.Keccak256(e.slot[:])
		st[string(k)] = v
		live := new(big.Int).SetBytes(mang.Must(n.StorageAt(context.Background(), token, e.slot, nil)))
		fmt.Printf("%-17s slot %x... khóa %x... giá trị %x (trên chuỗi %v)\n", e.name, e.slot[:4], k[:4], v, live)
	}
	ts := build(st)
	fmt.Printf("storageRoot tự tính %x\n", ts.Hash())
	dump(ts, crypto.Keccak256(make([]byte, 32)))
	var res struct{ StorageHash common.Hash }
	ec := reflect.ValueOf(n.Client).FieldByName("Client").Interface().(*ethclient.Client)
	if err := ec.Client().Call(&res, "eth_getProof", token, []string{}, "latest"); err != nil {
		panic(err)
	}
	fmt.Printf("storageRoot của nút %x khớp %v\n", res.StorageHash, res.StorageHash == ts.Hash())

	fmt.Println("== 3. bằng chứng đoạn khóa")
	kv := map[string][]byte{}
	for i := byte(0); i < 12; i++ {
		kv[string(crypto.Keccak256([]byte{i}))] = []byte{'v', i + 1}
	}
	tr := build(kv)
	keys := slices.Sorted(maps.Keys(kv))
	for i, k := range keys {
		fmt.Printf("%2d %x... = %x\n", i, k[:3], kv[k])
	}
	ks, vs := [][]byte{}, [][]byte{}
	for _, k := range keys[3:9] {
		ks, vs = append(ks, []byte(k)), append(vs, kv[k])
	}
	proof := memorydb.New()
	tr.Prove(ks[0], proof)
	tr.Prove(ks[5], proof)
	size := 0
	it := proof.NewIterator(nil, nil)
	cnt := 0
	for it.Next() {
		size += len(it.Value())
		cnt++
	}
	more, err := trie.VerifyRangeProof(tr.Hash(), ks[0], ks, vs, proof)
	fmt.Printf("đoạn 3..8: còn khóa phía sau %v, lỗi %v; %d nút, %d byte\n", more, err, cnt, size)
	_, err = trie.VerifyRangeProof(tr.Hash(), ks[0], slices.Delete(slices.Clone(ks), 2, 3), slices.Delete(slices.Clone(vs), 2, 3), proof)
	fmt.Println("bỏ khóa 5:", err)
	bad := slices.Clone(vs)
	bad[1] = []byte("x")
	_, err = trie.VerifyRangeProof(tr.Hash(), ks[0], ks, bad, proof)
	fmt.Println("sửa giá trị khóa 4:", err)
	_ = bytes.Equal
}
