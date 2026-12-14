// Kiểm tra chữ ký gộp của ủy ban đồng bộ trong một khối thật, như một nút nhẹ.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"

	blst "github.com/supranational/blst/bindings/go"
)

func sum(a, b []byte) []byte { s := sha256.Sum256(append(append([]byte{}, a...), b...)); return s[:] }

func unhex(s string) []byte { b, _ := hex.DecodeString(s); return b }

func read(f string, v any) {
	b, err := os.ReadFile(f)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		panic(err)
	}
}

func main() {
	dir := os.Args[1]
	var blk struct {
		Data struct {
			Message struct {
				Slot, Parent_root string
				Body              struct {
					Sync_aggregate struct{ Sync_committee_bits, Sync_committee_signature string }
				}
			}
		}
	}
	read(dir+"/h.json", &blk)
	var sc struct{ Data struct{ Validators []string } }
	read(dir+"/sc.json", &sc)
	pk := map[string]string{}
	for i := 0; i < 3; i++ {
		var v struct {
			Data []struct {
				Index     string
				Validator struct{ Pubkey string }
			}
		}
		read(fmt.Sprintf("%s/sv%d.json", dir, i), &v)
		for _, x := range v.Data {
			pk[x.Index] = x.Validator.Pubkey
		}
	}
	m := blk.Data.Message
	bits := unhex(m.Body.Sync_aggregate.Sync_committee_bits[2:])
	var signed, all []*blst.P1Affine
	for i, v := range sc.Data.Validators {
		p := new(blst.P1Affine).Uncompress(unhex(pk[v][2:]))
		all = append(all, p)
		if bits[i/8]>>(i%8)&1 == 1 {
			signed = append(signed, p)
		}
	}
	version := make([]byte, 32)
	version[0] = 6
	fork := sum(version, unhex("4b363db94e286120d76eb905340fdd4e54bfe9f06bf33ff6cf5ad27f511bfe95"))
	domain := append([]byte{7, 0, 0, 0}, fork[:28]...)
	root := sum(unhex(m.Parent_root[2:]), domain)
	sig := new(blst.P2Affine).Uncompress(unhex(m.Body.Sync_aggregate.Sync_committee_signature[2:]))
	dst := []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_")
	t := time.Now()
	ok := sig.FastAggregateVerify(true, signed, root, dst)
	d := time.Since(t)
	fmt.Printf("slot %s: %d/512 thành viên ký gốc của khối trước %s...\n", m.Slot, len(signed), m.Parent_root[:18])
	fmt.Printf("chữ ký gộp hợp lệ: %v (%.1f ms)\n", ok, float64(d.Microseconds())/1000)
	fmt.Println("dùng khóa của cả 512 thành viên:", sig.FastAggregateVerify(true, all, root, dst))
}
