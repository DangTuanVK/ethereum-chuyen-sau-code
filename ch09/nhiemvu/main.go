// Phần chỉ đọc của một chương trình validator: hỏi nút beacon về nhiệm vụ, lấy dữ liệu để ký
// đúng thời điểm, tính giá trị được ký, sau đó tìm phiếu thật của validator trong khối kế tiếp.
// Chương trình không giữ khóa và không gửi gì lên mạng.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

var node = "https://ethereum-beacon-api.publicnode.com"

// call gửi một yêu cầu Beacon API và giải mã trường data; in đường dẫn và thời điểm trong slot.
func call(method, path string, body, out any) {
	for try := 0; ; try++ {
		var rd io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, node+path, rd)
		req.Header.Set("Content-Type", "application/json")
		r, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
		if err == nil {
			b, _ := io.ReadAll(r.Body)
			r.Body.Close()
			if r.StatusCode == 200 {
				if err := json.Unmarshal(b, &struct{ Data any }{out}); err != nil {
					log.Fatal(path, err)
				}
				return
			}
			err = fmt.Errorf("%s %.100s", r.Status, b)
		}
		if try == 5 {
			log.Fatal(path, " ", err)
		}
		time.Sleep(time.Second)
	}
}

// skew là độ lệch giữa giờ của nút và giờ của máy này. Trường Date chỉ chính xác tới giây,
// nên hàm hỏi liên tiếp tới khi trường này đổi giá trị.
func skew() time.Duration {
	var prev time.Time
	for {
		r, err := http.Head(node + "/eth/v1/node/version")
		if err != nil {
			log.Fatal(err)
		}
		r.Body.Close()
		t, err := http.ParseTime(r.Header.Get("Date"))
		if err != nil {
			log.Fatal(err)
		}
		if !prev.IsZero() && t.After(prev) {
			return time.Until(t)
		}
		prev = t
		time.Sleep(50 * time.Millisecond)
	}
}

func num(s string) uint64 { v, _ := strconv.ParseUint(s, 10, 64); return v }

type checkpoint struct{ Epoch, Root string }

type attData struct {
	Slot, Index       string
	Beacon_block_root string
	Source, Target    checkpoint
}

func h(a, b []byte) []byte { s := sha256.Sum256(append(append([]byte{}, a...), b...)); return s[:] }

func u64(s string) []byte {
	b := make([]byte, 32)
	binary.LittleEndian.PutUint64(b, num(s))
	return b
}

// root là gốc SSZ của AttestationData: năm trường, đệm thành tám lá.
func (d attData) root() []byte {
	cp := func(c checkpoint) []byte { return h(u64(c.Epoch), common.FromHex(c.Root)) }
	z1 := h(make([]byte, 32), make([]byte, 32))
	left := h(h(u64(d.Slot), u64(d.Index)), h(common.FromHex(d.Beacon_block_root), cp(d.Source)))
	return h(left, h(h(cp(d.Target), make([]byte, 32)), z1))
}

func bit(b []byte, i int) bool { return b[i/8]>>(i%8)&1 == 1 }

func main() {
	if v := os.Getenv("BEACON"); v != "" {
		node = v
	}
	// Bước 1: cấu hình mạng và đồng hồ.
	var gen struct{ Genesis_time, Genesis_validators_root string }
	call("GET", "/eth/v1/beacon/genesis", nil, &gen)
	var spec map[string]any
	call("GET", "/eth/v1/config/spec", nil, &spec)
	lech := skew()
	fmt.Printf("giờ của nút lệch %.1f s so với máy này\n", lech.Seconds())
	start := time.Unix(int64(num(gen.Genesis_time)), 0).Add(-lech)
	at := func(slot uint64, ms int) time.Time {
		return start.Add(time.Duration(slot)*12*time.Second + time.Duration(ms)*time.Millisecond)
	}
	now := func() uint64 { return uint64(time.Since(start) / (12 * time.Second)) }
	stamp := func() string {
		s := now()
		return fmt.Sprintf("[slot %d +%.1f s]", s, time.Since(at(s, 0)).Seconds())
	}
	for _, k := range []string{"ATTESTATION_DUE_BPS", "AGGREGATE_DUE_BPS", "PROPOSER_REORG_CUTOFF_BPS", "SLOT_DURATION_MS", "FULU_FORK_VERSION"} {
		fmt.Printf("  %s = %v\n", k, spec[k])
	}

	// Bước 2: nhiệm vụ của 200 validator liên tiếp; chọn validator có nhiệm vụ sớm nhất.
	epoch := now() / 32
	var ids []string
	for i := 2367700; i < 2367900; i++ {
		ids = append(ids, strconv.Itoa(i))
	}
	type duty struct {
		Validator_index, Slot, Committee_index, Committee_length, Committees_at_slot, Validator_committee_index string
	}
	var duties []duty
	call("POST", fmt.Sprintf("/eth/v1/validator/duties/attester/%d", epoch), ids, &duties)
	var d *duty
	for i := range duties {
		if s := num(duties[i].Slot); s > now() && (d == nil || s < num(d.Slot)) {
			d = &duties[i]
		}
	}
	if d == nil {
		log.Fatal("không còn nhiệm vụ trong epoch này, chạy lại sau")
	}
	slot := num(d.Slot)
	fmt.Printf("%s epoch %d: validator %s chứng thực ở slot %d, ủy ban %s trong %s, vị trí %s trong %s\n",
		stamp(), epoch, d.Validator_index, slot, d.Committee_index, d.Committees_at_slot, d.Validator_committee_index, d.Committee_length)
	var props []struct{ Validator_index, Slot string }
	call("GET", fmt.Sprintf("/eth/v1/validator/duties/proposer/%d", epoch), nil, &props)
	for _, p := range props {
		if num(p.Slot) == slot {
			fmt.Printf("%s người đề xuất của slot này: validator %s\n", stamp(), p.Validator_index)
		}
	}

	// Bước 3: chờ tới hạn chứng thực (một phần ba slot), lấy dữ liệu và tính giá trị được ký.
	time.Sleep(time.Until(at(slot, 4000)))
	var data attData
	call("GET", fmt.Sprintf("/eth/v1/validator/attestation_data?slot=%d&committee_index=0", slot), nil, &data)
	version := make([]byte, 32)
	copy(version, common.FromHex(spec["FULU_FORK_VERSION"].(string)))
	fork := h(version, common.FromHex(gen.Genesis_validators_root))
	domain := append([]byte{1, 0, 0, 0}, fork[:28]...)
	fmt.Printf("%s dữ liệu: đầu chuỗi %.12s..., source epoch %s, target epoch %s %.12s...\n", stamp(), data.Beacon_block_root, data.Source.Epoch, data.Target.Epoch, data.Target.Root)
	fmt.Printf("  giá trị được ký: 0x%x\n", h(data.root(), domain))

	// Bước 4: tìm phiếu thật trong các khối sau đó.
	var coms []struct {
		Index      string
		Validators []string
	}
	call("GET", fmt.Sprintf("/eth/v1/beacon/states/head/committees?slot=%d", slot), nil, &coms)
	size := map[int]int{}
	for _, c := range coms {
		size[int(num(c.Index))] = len(c.Validators)
	}
	ci, pos := int(num(d.Committee_index)), int(num(d.Validator_committee_index))
	for s := slot + 1; s < slot+5; s++ {
		time.Sleep(time.Until(at(s, 6000)))
		var atts []struct {
			Aggregation_bits, Committee_bits string
			Data                             attData
		}
		call("GET", fmt.Sprintf("/eth/v2/beacon/blocks/%d/attestations", s), nil, &atts)
		for _, a := range atts {
			cb, ab := common.FromHex(a.Committee_bits), common.FromHex(a.Aggregation_bits)
			if num(a.Data.Slot) != slot || !bit(cb, ci) {
				continue
			}
			off := 0
			for i := 0; i < ci; i++ {
				if bit(cb, i) {
					off += size[i]
				}
			}
			if bit(ab, off+pos) {
				fmt.Printf("%s khối %d chứa phiếu ở bit %d + %d = %d; dữ liệu trùng: %v; khoảng cách đưa vào: %d slot\n",
					stamp(), s, off, pos, off+pos, a.Data == data, s-slot)
				reward(epoch-2, d.Validator_index)
				return
			}
		}
		fmt.Printf("%s khối %d không chứa phiếu\n", stamp(), s)
	}
}

// reward in phần thưởng chứng thực của một epoch đã kết thúc, so với mức lý tưởng.
func reward(epoch uint64, idx string) {
	type r struct{ Effective_balance, Validator_index, Head, Target, Source, Inactivity string }
	var v struct{ Ideal_rewards, Total_rewards []r }
	call("POST", fmt.Sprintf("/eth/v1/beacon/rewards/attestations/%d", epoch), []string{idx}, &v)
	t := v.Total_rewards[0]
	fmt.Printf("thưởng chứng thực ở epoch %d của validator %s (gwei): head %s, target %s, source %s, rò rỉ %s\n", epoch, idx, t.Head, t.Target, t.Source, t.Inactivity)
	best := v.Ideal_rewards[len(v.Ideal_rewards)-1]
	fmt.Printf("  mức lý tưởng với số dư %s gwei: head %s, target %s, source %s\n", best.Effective_balance, best.Head, best.Target, best.Source)
}
