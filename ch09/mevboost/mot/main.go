// Theo dõi cuộc đấu giá của một slot qua các relay, và kiểm tra chữ ký đăng ký của người đề xuất.
// Dùng: go run ./ch09/mevboost/mot [slot]
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
	blst "github.com/supranational/blst/bindings/go"
)

const genesis = 1606824023

var relays = []string{"relay.ultrasound.money", "titanrelay.xyz", "boost-relay.flashbots.net", "agnostic-relay.net", "aestus.live"}

type trace struct {
	Hash     string `json:"block_hash"`
	Builder  string `json:"builder_pubkey"`
	Proposer string `json:"proposer_pubkey"`
	Value    string `json:"value"`
	Ms       int64  `json:"timestamp_ms,string"`
	NumTx    string `json:"num_tx"`
	Parent   string `json:"parent_hash"`
	relay    string
}

func get(url string, v any) error {
	r, err := (&http.Client{Timeout: 60 * time.Second}).Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 {
		return fmt.Errorf("%s %.80s", r.Status, b)
	}
	return json.Unmarshal(b, v)
}

func eth(s string) float64 {
	v, _ := new(big.Int).SetString(s, 10)
	f, _ := new(big.Rat).SetFrac(v, big.NewInt(1e18)).Float64()
	return f
}

func sum(a, b []byte) []byte { s := sha256.Sum256(append(append([]byte{}, a...), b...)); return s[:] }

// registrationRoot là gốc SSZ của ValidatorRegistrationV1: bốn trường, cây Merkle bốn lá.
func registrationRoot(fee common.Address, gas, ts uint64, pub []byte) []byte {
	chunk := func(b []byte) []byte { c := make([]byte, 32); copy(c, b); return c }
	num := func(v uint64) []byte { return chunk(binary.LittleEndian.AppendUint64(nil, v)) }
	return sum(sum(chunk(fee[:]), num(gas)), sum(num(ts), sum(pub[:32], chunk(pub[32:]))))
}

func main() {
	slot := uint64(15870785)
	if len(os.Args) > 1 {
		slot, _ = strconv.ParseUint(os.Args[1], 10, 64)
	}
	start := int64(genesis+12*slot) * 1000
	var all []trace
	builders, hashes := map[string]bool{}, map[string]bool{}
	var won trace
	for _, r := range relays {
		var ts []trace
		if err := get(fmt.Sprintf("https://%s/relay/v1/data/bidtraces/builder_blocks_received?slot=%d", r, slot), &ts); err != nil {
			log.Println(r, err)
			continue
		}
		var d []trace
		get(fmt.Sprintf("https://%s/relay/v1/data/bidtraces/proposer_payload_delivered?slot=%d", r, slot), &d)
		fmt.Printf("%-28s %5d lần trả giá, đã giao khối: %v\n", r, len(ts), len(d) > 0)
		if len(d) > 0 {
			won = d[0]
		}
		for _, t := range ts {
			t.relay = r
			all = append(all, t)
			builders[t.Builder], hashes[t.Hash] = true, true
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Ms < all[j].Ms })
	fmt.Printf("slot %d: %d bản ghi, %d khối khác nhau, %d khóa bên dựng khối\n", slot, len(all), len(hashes), len(builders))
	fmt.Printf("giá thắng %.6f ETH, khối %s\n", eth(won.Value), won.Hash)
	for _, t := range all {
		if t.Hash == won.Hash {
			fmt.Printf("khối thắng tới relay lúc %+d ms so với đầu slot, %s giao dịch\n", t.Ms-start, t.NumTx)
			break
		}
	}
	// Giá mới của một bên dựng khối thay giá cũ của bên đó tại cùng relay, kể cả khi thấp hơn.
	fmt.Println("(giây so với đầu slot, giá cao nhất còn hiệu lực, giá cao nhất từng nhận):")
	live := map[string]float64{}
	best, i, other := 0.0, 0, 0
	for ms := int64(-12000); ms <= 3000; ms += 500 {
		for i < len(all) && all[i].Ms-start <= ms {
			if t := all[i]; t.Parent == won.Parent {
				live[t.relay+t.Builder] = eth(t.Value)
				best = max(best, eth(t.Value))
			} else {
				other++
			}
			i++
		}
		now := 0.0
		for _, v := range live {
			now = max(now, v)
		}
		fmt.Printf("(%.1f,%.6f,%.6f) ", float64(ms)/1000, now, best)
	}
	fmt.Println("\nbản ghi trên khối cha khác:", other, "; còn lại sau 3 giây:", len(all)-i)

	// Đăng ký của người đề xuất: ký bằng khóa BLS trên miền riêng của Builder API.
	var reg struct {
		Message struct {
			FeeRecipient common.Address `json:"fee_recipient"`
			GasLimit     uint64         `json:"gas_limit,string"`
			Timestamp    uint64         `json:"timestamp,string"`
			Pubkey       string         `json:"pubkey"`
		} `json:"message"`
		Signature string `json:"signature"`
	}
	for _, r := range relays {
		if err := get("https://"+r+"/relay/v1/data/validator_registration?pubkey="+won.Proposer, &reg); err == nil {
			fmt.Println("đăng ký đọc từ", r)
			break
		}
	}
	pub := common.FromHex(reg.Message.Pubkey)
	if len(pub) != 48 {
		log.Fatal("không có đăng ký")
	}
	fmt.Printf("đăng ký: fee_recipient %v, gas_limit %d, timestamp %d (%s)\n", reg.Message.FeeRecipient, reg.Message.GasLimit, reg.Message.Timestamp, time.Unix(int64(reg.Message.Timestamp), 0).UTC().Format(time.DateOnly))
	// Miền 0x00000001 với phiên bản nhánh gốc và gốc validator bằng 0.
	fork := sum(make([]byte, 32), make([]byte, 32))
	domain := append([]byte{0, 0, 0, 1}, fork[:28]...)
	check := func(gas uint64) bool {
		root := sum(registrationRoot(reg.Message.FeeRecipient, gas, reg.Message.Timestamp, pub), domain)
		sig := new(blst.P2Affine).Uncompress(common.FromHex(reg.Signature))
		return sig.Verify(true, new(blst.P1Affine).Uncompress(pub), true, root, []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_"))
	}
	fmt.Println("chữ ký đăng ký hợp lệ:", check(reg.Message.GasLimit), "; đổi gas_limit thêm 1:", check(reg.Message.GasLimit+1))
}
