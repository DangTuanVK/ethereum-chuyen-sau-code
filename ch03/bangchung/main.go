// Kiểm chứng bằng chứng trạng thái eth_getProof của mạng chính.
// bangchung tai <URL> <token> <tài khoản> <file>: tải và lưu; bangchung kiem <file>: kiểm ngoại tuyến.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/ethdb/memorydb"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/trie"
)

type Proof struct {
	Address      common.Address
	Balance      *hexutil.Big
	Nonce        hexutil.Uint64
	CodeHash     common.Hash
	StorageHash  common.Hash
	AccountProof []hexutil.Bytes
	StorageProof []struct {
		Key   string
		Value *hexutil.Big
		Proof []hexutil.Bytes
	}
}

type Saved struct {
	Header        *types.Header
	Holder        common.Address
	Slot          uint64
	Token, Absent Proof
}

// slotOf tính vị trí của m[addr] khi mapping m nằm ở slot s.
func slotOf(addr common.Address, s uint64) common.Hash {
	return crypto.Keccak256Hash(common.LeftPadBytes(addr[:], 32), common.BigToHash(new(big.Int).SetUint64(s)).Bytes())
}

// verify đi từ gốc tới khóa; mỗi nút phải có hash đúng bằng tham chiếu của nút cha.
func verify(root common.Hash, key []byte, proof []hexutil.Bytes) []byte {
	db := memorydb.New()
	for _, n := range proof {
		db.Put(crypto.Keccak256(n), n)
	}
	v, err := trie.VerifyProof(root, crypto.Keccak256(key), db)
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func fetch(url, token, holder, file string) {
	ctx := context.Background()
	c, err := ethclient.Dial(url)
	if err != nil {
		log.Fatal(err)
	}
	s := Saved{Holder: common.HexToAddress(holder)}
	if s.Header, err = c.HeaderByNumber(ctx, nil); err != nil {
		log.Fatal(err)
	}
	tag := hexutil.EncodeBig(s.Header.Number)
	var bal hexutil.Bytes
	call := map[string]string{"to": token, "data": "0x70a08231" + common.BytesToHash(s.Holder[:]).Hex()[2:]}
	if err := c.Client().Call(&bal, "eth_call", call, tag); err != nil {
		log.Fatal(err)
	}
	found := false
	for ; s.Slot < 60; s.Slot++ {
		v, err := c.StorageAt(ctx, common.HexToAddress(token), slotOf(s.Holder, s.Slot), s.Header.Number)
		if err != nil {
			log.Fatal(err)
		}
		if found = new(big.Int).SetBytes(v).Sign() > 0 && new(big.Int).SetBytes(v).Cmp(new(big.Int).SetBytes(bal)) == 0; found {
			break
		}
	}
	fmt.Println("số dư", new(big.Int).SetBytes(bal), "slot của mapping", s.Slot, found)
	if err := c.Client().Call(&s.Token, "eth_getProof", token, []string{slotOf(s.Holder, s.Slot).Hex()}, tag); err != nil {
		log.Fatal(err)
	}
	if err := c.Client().Call(&s.Absent, "eth_getProof", common.BytesToAddress(crypto.Keccak256([]byte("không tồn tại"))), []string{}, tag); err != nil {
		log.Fatal(err)
	}
	out, _ := json.MarshalIndent(s, "", " ")
	if err := os.WriteFile(file, out, 0o644); err != nil {
		log.Fatal(err)
	}
}

func main() {
	if os.Args[1] == "tai" {
		fetch(os.Args[2], os.Args[3], os.Args[4], os.Args[5])
		return
	}
	raw, err := os.ReadFile(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	var s Saved
	if err := json.Unmarshal(raw, &s); err != nil {
		log.Fatal(err)
	}
	root, t := s.Header.Root, s.Token
	fmt.Printf("khối %d, state_root %x\n", s.Header.Number, root)
	blob := verify(root, t.Address[:], t.AccountProof)
	var acc types.StateAccount
	if err := rlp.DecodeBytes(blob, &acc); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("tài khoản %s\n  khóa %x\n  nonce %d, số dư %v wei\n  storageRoot %x\n  codeHash %x\n", t.Address, crypto.Keccak256(t.Address[:]), acc.Nonce, acc.Balance, acc.Root, acc.CodeHash)
	sp := t.StorageProof[0]
	slot := slotOf(s.Holder, s.Slot)
	var val []byte
	if err := rlp.DecodeBytes(verify(acc.Root, slot[:], sp.Proof), &val); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("slot %x\n  khóa %x\n  giá trị %v\n", slot, crypto.Keccak256(slot[:]), new(big.Int).SetBytes(val))
	print := func(name string, p []hexutil.Bytes) {
		total := 0
		fmt.Printf("%s: %d nút, độ dài", name, len(p))
		for _, n := range p {
			total += len(n)
			fmt.Printf(" %d", len(n))
		}
		fmt.Printf(", tổng %d byte\n", total)
	}
	print("bằng chứng tài khoản", t.AccountProof)
	print("bằng chứng ô nhớ", sp.Proof)
	print("bằng chứng không tồn tại", s.Absent.AccountProof)
	fmt.Printf("tài khoản vắng mặt %s: giá trị %x\n", s.Absent.Address, verify(root, s.Absent.Address[:], s.Absent.AccountProof))
	last := s.Absent.AccountProof[len(s.Absent.AccountProof)-1]
	k, _, _ := rlp.SplitList(last)
	n, _ := rlp.CountValues(k)
	fmt.Printf("  khóa %x, nút cuối có %d phần tử\n", crypto.Keccak256(s.Absent.Address[:]), n)
	t.AccountProof[3][40] ^= 1
	db := memorydb.New()
	for _, n := range t.AccountProof {
		db.Put(crypto.Keccak256(n), n)
	}
	_, err = trie.VerifyProof(root, crypto.Keccak256(t.Address[:]), db)
	fmt.Println("đổi một bit của nút thứ tư:", err)
}
