// Fork digest, tên chủ đề, định danh bản tin và mạng con chứng thực của mạng chính,
// đối chiếu với bản ghi ENR của một nút beacon công khai.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/p2p/enode"
	"github.com/ethereum/go-ethereum/p2p/enr"
	"github.com/golang/snappy"
)

const api = "https://ethereum-beacon-api.publicnode.com"

func get(path, accept string) []byte {
	req := mang.Must(http.NewRequest("GET", api+path, nil))
	req.Header.Set("Accept", accept)
	res := mang.Must(http.DefaultClient.Do(req))
	defer res.Body.Close()
	if res.StatusCode != 200 {
		panic(fmt.Sprint(path, ": ", res.Status))
	}
	return mang.Must(io.ReadAll(res.Body))
}

// forkDataRoot là hash_tree_root(ForkData): SHA-256 của hai lá 32 byte.
func forkDataRoot(version [4]byte, root common.Hash) [32]byte {
	var leaf [64]byte
	copy(leaf[:4], version[:])
	copy(leaf[32:], root[:])
	return sha256.Sum256(leaf[:])
}

// forkDigest theo compute_fork_digest của Fulu: từ Fulu, XOR với hash của tham số blob.
func forkDigest(version [4]byte, root common.Hash, blobEpoch, maxBlobs uint64, fulu bool) (d [4]byte) {
	base := forkDataRoot(version, root)
	copy(d[:], base[:4])
	if fulu {
		var b [16]byte
		binary.LittleEndian.PutUint64(b[:8], blobEpoch)
		binary.LittleEndian.PutUint64(b[8:], maxBlobs)
		h := sha256.Sum256(b[:])
		for i := range d {
			d[i] ^= h[i]
		}
	}
	return
}

func main() {
	var gen struct {
		Data struct {
			Root common.Hash `json:"genesis_validators_root"`
		}
	}
	mang.Must(0, json.Unmarshal(get("/eth/v1/beacon/genesis", "application/json"), &gen))
	root := gen.Data.Root
	fmt.Printf("genesis_validators_root = %x\n", root)

	forks := []struct {
		name             string
		version          byte
		epoch            uint64
		blobEpoch, blobs uint64
		fulu             bool
	}{
		{"Phase 0", 0, 0, 0, 0, false}, {"Altair", 1, 74240, 0, 0, false}, {"Bellatrix", 2, 144896, 0, 0, false},
		{"Capella", 3, 194048, 0, 0, false}, {"Deneb", 4, 269568, 0, 0, false}, {"Electra", 5, 364032, 0, 0, false},
		{"Fulu", 6, 411392, 364032, 9, true}, {"BPO1", 6, 412672, 412672, 15, true}, {"BPO2", 6, 419072, 419072, 21, true},
	}
	var cur [4]byte
	for _, f := range forks {
		cur = forkDigest([4]byte{f.version}, root, f.blobEpoch, f.blobs, f.fulu)
		fmt.Printf("%-10s epoch %6d  phiên bản %02x000000  fork digest %x\n", f.name, f.epoch, f.version, cur)
	}

	var id struct {
		Data struct {
			ENR      string `json:"enr"`
			Metadata struct {
				Attnets string `json:"attnets"`
			} `json:"metadata"`
		}
	}
	raw := get("/eth/v1/node/identity", "application/json")
	mang.Must(0, json.Unmarshal(raw, &id))
	n := mang.Must(enode.Parse(enode.ValidSchemes, id.Data.ENR))
	var eth2, attnets []byte
	mang.Must(0, n.Load(enr.WithEntry("eth2", &eth2)))
	mang.Must(0, n.Load(enr.WithEntry("attnets", &attnets)))
	fmt.Printf("ENR của nút công khai: seq %d, mục eth2 = %x\n", n.Seq(), eth2)
	fmt.Printf("  fork digest %x (khớp với giá trị tính: %v), next_fork_version %x, next_fork_epoch %d\n", eth2[:4], [4]byte(eth2[:4]) == cur, eth2[4:8], binary.LittleEndian.Uint64(eth2[8:]))
	fmt.Printf("  attnets = %x, mạng con dài hạn:", attnets)
	for i := 0; i < 64; i++ {
		if attnets[i/8]>>(i%8)&1 == 1 {
			fmt.Print(" ", i)
		}
	}
	fmt.Println()

	slot := "15859341"
	if len(os.Args) > 1 {
		slot = os.Args[1]
	}
	ssz := get("/eth/v2/beacon/blocks/"+slot, "application/octet-stream")
	topic := fmt.Sprintf("/eth2/%x/beacon_block/ssz_snappy", cur)
	h := sha256.New()
	h.Write([]byte{1, 0, 0, 0})
	binary.Write(h, binary.LittleEndian, uint64(len(topic)))
	h.Write([]byte(topic))
	h.Write(ssz)
	fmt.Printf("chủ đề: %s (%d byte)\n", topic, len(topic))
	fmt.Printf("khối ở slot %s: SSZ %d byte, sau nén Snappy %d byte\n", slot, len(ssz), len(snappy.Encode(nil, ssz)))
	fmt.Printf("  message-id = %s\n", hex.EncodeToString(h.Sum(nil)[:20]))

	// Mạng con của một chứng thực: (số ủy ban mỗi slot * vị trí slot trong epoch + chỉ số ủy ban) mod 64.
	for _, c := range []struct{ perSlot, slot, index uint64 }{{64, 15859341, 5}, {64, 15859342, 63}, {4, 13, 3}, {4, 29, 3}} {
		fmt.Printf("ủy ban mỗi slot %2d, slot %8d (vị trí %2d trong epoch), ủy ban %2d -> mạng con %d\n", c.perSlot, c.slot, c.slot%32, c.index, (c.perSlot*(c.slot%32)+c.index)%64)
	}
}
