// Cơ sở dữ liệu của Geth trên đĩa: ghi 2000 khối qua BlockChain vào Pebble, chờ kho đóng băng
// nhận các khối đã chốt, sau đó xem các tệp và tự đọc một header từ tệp của kho đóng băng.
package main

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/consensus/beacon"
	"github.com/ethereum/go-ethereum/consensus/ethash"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethdb/pebble"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/triedb/pathdb"
	"github.com/golang/snappy"
)

const (
	N         = 2000 // số khối
	finalized = 1800 // khối được đánh dấu đã chốt
)

func main() {
	g := core.DeveloperGenesisBlock(60_000_000, nil)
	conf := *g.Config
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	g.Config = &conf
	g.Alloc[mang.Alice] = types.Account{Balance: new(big.Int).Mul(big.NewInt(1e6), big.NewInt(params.Ether))}
	tk := hopdong.NewToken()
	creation := append(common.FromHex(hopdong.TokenMetaData.Bin), tk.PackConstructor(big.NewInt(1e12))...)
	token := crypto.CreateAddress(mang.Alice, 0)
	signer := types.LatestSignerForChainID(conf.ChainID)
	nonce := uint64(0)
	tx := func(b *core.BlockGen, in *types.DynamicFeeTx) {
		in.ChainID, in.GasTipCap, in.GasFeeCap, in.Nonce = conf.ChainID, big.NewInt(2e9), big.NewInt(10e9), nonce
		nonce++
		b.AddTx(mang.Must(types.SignNewTx(mang.AliceKey, signer, in)))
	}
	engine := beacon.New(ethash.NewFaker())
	t0 := time.Now()
	_, blocks, _ := core.GenerateChainWithGenesis(g, engine, N, func(i int, b *core.BlockGen) {
		b.SetCoinbase(common.HexToAddress("0xfee0"))
		b.SetParentBeaconRoot(common.HexToHash("0xbeac"))
		if i == 0 {
			tx(b, &types.DynamicFeeTx{Gas: 1_000_000, Data: creation})
			return
		}
		for k := 0; k < 2; k++ { // hai lệnh chuyển ETH tới địa chỉ mới
			to := common.BigToAddress(big.NewInt(int64(1_000_000 + 2*i + k)))
			tx(b, &types.DynamicFeeTx{Gas: 21_000, To: &to, Value: big.NewInt(1e15)})
		}
		to := common.BigToAddress(big.NewInt(int64(5_000_000 + i))) // một lệnh chuyển token tới địa chỉ mới
		tx(b, &types.DynamicFeeTx{Gas: 100_000, To: &token, Data: tk.PackTransfer(to, big.NewInt(1))})
	})
	fmt.Printf("dựng %d khối, %d giao dịch: %.1f s\n", N, nonce, time.Since(t0).Seconds())

	dir := mang.Must(os.MkdirTemp("", "khodl"))
	defer os.RemoveAll(dir)
	chaindata := filepath.Join(dir, "chaindata")
	kv := mang.Must(pebble.New(chaindata, 64, 64, "", false))
	db := mang.Must(rawdb.Open(kv, rawdb.OpenOptions{Ancient: filepath.Join(chaindata, "ancient")}))
	// Lược đồ lưu trạng thái theo đường đi và các giới hạn lịch sử theo mặc định của một nút Geth mới.
	cfg := core.DefaultConfig().WithStateScheme(rawdb.PathScheme)
	cfg.StateHistory, cfg.TrienodeHistory = pathdb.Defaults.StateHistory, pathdb.Defaults.TrienodeHistory
	bc := mang.Must(core.NewBlockChain(db, g, engine, cfg))
	t0 = time.Now()
	mang.Must(bc.InsertChain(blocks))
	fmt.Printf("ghi qua BlockChain.InsertChain: %.1f s, đầu chuỗi %d\n", time.Since(t0).Seconds(), bc.CurrentBlock().Number)

	bc.SetFinalized(blocks[finalized-1].Header())
	t0 = time.Now()
	for {
		if n := mang.Must(db.Ancients()); n > finalized {
			fmt.Printf("kho đóng băng có %d khối (0 tới %d) sau %.0f s kể từ khi đánh dấu khối %d đã chốt\n", n, n-1, time.Since(t0).Seconds(), finalized)
			break
		}
		if time.Since(t0) > 150*time.Second {
			panic("kho đóng băng không nhận khối")
		}
		time.Sleep(time.Second)
	}
	// Khối đã đóng băng không còn trong kho khóa-giá trị; khối mới hơn vẫn còn.
	has := func(n uint64) bool {
		ok, _ := kv.Has(append(append([]byte("h"), binary.BigEndian.AppendUint64(nil, n)...), blocks[n-1].Hash().Bytes()...))
		return ok
	}
	fmt.Printf("header khối 1000 trong kho khóa-giá trị: %v; header khối 1900: %v; đọc qua rawdb cả hai: %v\n", has(1000), has(1900),
		rawdb.ReadHeader(db, blocks[999].Hash(), 1000) != nil && rawdb.ReadHeader(db, blocks[1899].Hash(), 1900) != nil)

	bc.Stop() // ghi bộ đệm trạng thái và nhật ký các lớp xuống kho khóa-giá trị
	fmt.Println("\n== Thống kê của rawdb.InspectDatabase (lệnh geth db inspect), sau khi dừng BlockChain")
	mang.Must(0, rawdb.InspectDatabase(db, nil, nil))
	fmt.Println("\n== Pebble trước khi nén")
	printLevels(mang.Must(kv.Stat()))
	mang.Must(0, kv.Compact(nil, nil))
	fmt.Println("== Pebble sau khi nén toàn bộ (Compact)")
	printLevels(mang.Must(kv.Stat()))
	mang.Must(0, db.Close())

	fmt.Println("\n== Tệp trên đĩa")
	groups := map[string][2]int64{}
	filepath.Walk(chaindata, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		rel := mang.Must(filepath.Rel(chaindata, p))
		key := rel
		if !strings.HasPrefix(rel, "ancient") {
			switch {
			case strings.HasSuffix(rel, ".sst"):
				key = "*.sst"
			case strings.HasSuffix(rel, ".log"):
				key = "*.log (WAL)"
			case strings.HasPrefix(rel, "MANIFEST"):
				key = "MANIFEST-*"
			case strings.HasPrefix(rel, "OPTIONS"):
				key = "OPTIONS-*"
			}
		} else if !strings.HasPrefix(rel, "ancient/chain/") {
			key = filepath.Dir(rel) + "/*"
		}
		v := groups[key]
		groups[key] = [2]int64{v[0] + 1, v[1] + fi.Size()}
		return nil
	})
	var keys []string
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%-36s %3d tệp %10d byte\n", k, groups[k][0], groups[k][1])
	}

	// Tự đọc header của khối n từ hai tệp của bảng headers, không qua Geth.
	const n = 1234
	chain := filepath.Join(chaindata, "ancient", "chain")
	idx := mang.Must(os.ReadFile(filepath.Join(chain, "headers.cidx")))
	entry := func(i int) (file uint16, off uint32) {
		b := idx[6*i : 6*i+6]
		return binary.BigEndian.Uint16(b[:2]), binary.BigEndian.Uint32(b[2:])
	}
	f0, start := entry(n)
	f1, end := entry(n + 1)
	if f0 != f1 {
		start = 0
	}
	data := mang.Must(os.ReadFile(filepath.Join(chain, fmt.Sprintf("headers.%04d.cdat", f1))))
	raw := mang.Must(snappy.Decode(nil, data[start:end]))
	var h types.Header
	mang.Must(0, rlp.DecodeBytes(raw, &h))
	fmt.Printf("\n== Đọc tay header khối %d\n", n)
	fmt.Printf("headers.cidx: %d byte = %d mục 6 byte; mục %d = (tệp %d, %d), mục %d = (tệp %d, %d)\n", len(idx), len(idx)/6, n, f0, start, n+1, f1, end)
	fmt.Printf("headers.%04d.cdat[%d:%d]: %d byte nén, %d byte RLP; số khối %d, hash khớp: %v\n", f1, start, end, end-start, len(raw), h.Number, h.Hash() == blocks[n-1].Hash())
	hs := mang.Must(os.ReadFile(filepath.Join(chain, "hashes.0000.rdat")))
	fmt.Printf("hashes.0000.rdat[%d:%d] (không nén, 32 byte mỗi khối) khớp hash: %v\n", 32*n, 32*n+32, common.BytesToHash(hs[32*n:32*n+32]) == blocks[n-1].Hash())
}

// printLevels in phần bảng theo tầng và hai dòng về WAL, memtable trong số liệu của Pebble.
func printLevels(stat string) {
	for _, l := range strings.Split(stat, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "level") || strings.HasPrefix(t, "total") || strings.HasPrefix(t, "WAL") || strings.HasPrefix(t, "MemTables") ||
			(len(t) > 1 && t[0] >= '0' && t[0] <= '6' && strings.Contains(t, "|")) {
			if len(l) > 100 {
				l = l[:100]
			}
			fmt.Println(l)
		}
	}
}
