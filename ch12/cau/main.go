// Kiểm lại ba luồng giữa lớp 1 và OP Mainnet bằng dữ liệu thật: nạp, lô giao dịch, rút.
// Dùng: go run ./ch12/cau [nap|lo|rut]
package main

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/andybalholm/brotli"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/ethdb/memorydb"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/ethereum/go-ethereum/trie"
)

// Hợp đồng và mốc của OP Mainnet.
var (
	portal   = common.HexToAddress("0xbEb5Fc579115071764c7423A4f12eDde41f106Ed")
	inbox    = common.HexToAddress("0xFF00000000000000000000000000000000000010")
	ctx      = context.Background()
	l1       = must(ethclient.Dial(env("RPC", "https://eth.drpc.org")))
	l2       = must(rpc.Dial(env("RPC2", "https://mainnet.optimism.io")))
	beacon   = env("BEACON", "https://ethereum-beacon-api.publicnode.com")
	l2Time0  = uint64(1686068903) // thời điểm của khối đầu tiên sau Bedrock
	l2Block0 = uint64(105235063)
)

const beaconGenesis = 1606824023

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func word(v uint64) []byte { return common.BigToHash(new(big.Int).SetUint64(v)).Bytes() }

func clock(t uint64) string { return time.Unix(int64(t), 0).UTC().Format("15:04:05") }

// l2Header là các trường cần dùng của khối lớp 2.
type l2Header struct {
	Number     hexutil.Uint64
	Hash       common.Hash
	ParentHash common.Hash
	StateRoot  common.Hash
	Timestamp  hexutil.Uint64
	// Từ Isthmus, trường này chứa gốc lưu trữ của hợp đồng L2ToL1MessagePasser.
	WithdrawalsRoot common.Hash
	Transactions    []common.Hash
}

func l2ByNumber(n uint64) (h l2Header) {
	must(0, l2.CallContext(ctx, &h, "eth_getBlockByNumber", hexutil.Uint64(n), false))
	return h
}

// depositTx là giao dịch loại 0x7e, chỉ do quy tắc suy dẫn tạo ra và không có chữ ký.
type depositTx struct {
	SourceHash common.Hash
	From       common.Address
	To         *common.Address `rlp:"nil"`
	Mint       *big.Int        `rlp:"nil"`
	Value      *big.Int
	Gas        uint64
	IsSystem   bool
	Data       []byte
}

// derive dựng giao dịch lớp 2 từ một sự kiện TransactionDeposited trên lớp 1.
func derive(ev types.Log) depositTx {
	id := crypto.Keccak256(ev.BlockHash[:], word(uint64(ev.Index)))
	n := new(big.Int).SetBytes(ev.Data[32:64]).Uint64()
	op := ev.Data[64 : 64+n] // mint(32) value(32) gas(8) isCreation(1) data
	d := depositTx{SourceHash: crypto.Keccak256Hash(word(0), id), From: common.BytesToAddress(ev.Topics[1][:]),
		Value: new(big.Int).SetBytes(op[32:64]), Gas: binary.BigEndian.Uint64(op[64:72]), Data: op[73:]}
	if m := new(big.Int).SetBytes(op[:32]); m.Sign() > 0 {
		d.Mint = m
	}
	if op[72] == 0 {
		to := common.BytesToAddress(ev.Topics[2][:])
		d.To = &to
	}
	return d
}

func (d depositTx) hash() common.Hash {
	return crypto.Keccak256Hash(append([]byte{0x7e}, must(rlp.EncodeToBytes(&d))...))
}

func nap(from uint64) {
	fmt.Println("== nạp: từ sự kiện trên lớp 1 tới giao dịch trên lớp 2")
	topic := crypto.Keccak256Hash([]byte("TransactionDeposited(address,address,uint256,bytes)"))
	logs := must(l1.FilterLogs(ctx, ethereum.FilterQuery{FromBlock: new(big.Int).SetUint64(from), ToBlock: new(big.Int).SetUint64(from + 99),
		Addresses: []common.Address{portal}, Topics: [][]common.Hash{{topic}}}))
	found := 0
	for _, ev := range logs {
		d := derive(ev)
		var r *struct {
			BlockNumber hexutil.Uint64
			Status      hexutil.Uint64
			Type        hexutil.Uint64
		}
		must(0, l2.CallContext(ctx, &r, "eth_getTransactionReceipt", d.hash()))
		if r == nil {
			fmt.Println("không tìm thấy", d.hash())
			continue
		}
		found++
		if found > 3 {
			continue
		}
		t1 := must(l1.HeaderByNumber(ctx, new(big.Int).SetUint64(ev.BlockNumber))).Time
		b := l2ByNumber(uint64(r.BlockNumber))
		pos := 0
		for i, h := range b.Transactions {
			if h == d.hash() {
				pos = i
			}
		}
		fmt.Printf("L1 khối %d (%s), nhật ký %d -> L2 giao dịch %v\n", ev.BlockNumber, clock(t1), ev.Index, d.hash())
		fmt.Printf("   loại 0x%x, trạng thái %d, khối L2 %d (%s), vị trí %d, chậm hơn khối L1 %d giây\n", uint64(r.Type), uint64(r.Status), uint64(b.Number), clock(uint64(b.Timestamp)), pos, uint64(b.Timestamp)-t1)
	}
	fmt.Printf("trong 100 khối L1: %d sự kiện, %d giao dịch suy dẫn có trên L2\n", len(logs), found)
}

// blobData giải mã cách đóng gói của OP Stack: 4 phần tử trường chứa 127 byte.
func blobData(b []byte) ([]byte, error) {
	if len(b) != 131072 || b[1] != 0 {
		return nil, errors.New("không phải blob phiên bản 0")
	}
	n := int(b[2])<<16 | int(b[3])<<8 | int(b[4])
	var out []byte
	for i := 0; i+128 <= len(b); i += 128 {
		var hi [4]byte
		var low [4][]byte
		for j := range hi {
			fe := b[i+32*j : i+32*j+32]
			hi[j], low[j] = fe[0], fe[1:]
		}
		out = append(out, low[0]...)
		out = append(out, hi[0]&0x3f|hi[1]&0x30<<2)
		out = append(out, low[1]...)
		out = append(out, hi[1]&0x0f|hi[3]&0x0f<<4)
		out = append(out, low[2]...)
		out = append(out, hi[2]&0x3f|hi[3]&0x30<<2)
		out = append(out, low[3]...)
	}
	return out[4 : 4+n], nil // bốn byte đầu là phiên bản và độ dài
}

type frame struct {
	num  uint16
	data []byte
	last bool
}

func lo(from uint64) {
	fmt.Println("== lô: từ blob tới các khối lớp 2")
	chainID := must(l1.ChainID(ctx))
	channels := map[string][]frame{}
	var order []string
	blobs, raw := 0, 0
	for n := from; n < from+60; n++ {
		b := must(l1.BlockByNumber(ctx, new(big.Int).SetUint64(n)))
		for _, tx := range b.Transactions() {
			if tx.To() == nil || *tx.To() != inbox || tx.Type() != types.BlobTxType {
				continue
			}
			who := must(types.Sender(types.LatestSignerForChainID(chainID), tx))
			slot := (b.Time() - beaconGenesis) / 12
			fmt.Printf("L1 khối %d, giao dịch %v, %d blob, người gửi %v\n", n, tx.Hash(), len(tx.BlobHashes()), who)
			var q []string
			for _, h := range tx.BlobHashes() {
				q = append(q, "versioned_hashes="+h.Hex())
			}
			r := must(http.Get(fmt.Sprintf("%s/eth/v1/beacon/blobs/%d?%s", beacon, slot, strings.Join(q, "&"))))
			var v struct{ Data []hexutil.Bytes }
			must(0, json.NewDecoder(r.Body).Decode(&v))
			r.Body.Close()
			for _, blob := range v.Data {
				d := must(blobData(blob))
				blobs, raw = blobs+1, raw+len(d)
				for p := d[1:]; len(p) > 0; { // byte đầu là phiên bản của định dạng suy dẫn
					id, num, k := string(p[:16]), binary.BigEndian.Uint16(p[16:18]), binary.BigEndian.Uint32(p[18:22])
					f := frame{num, p[22 : 22+k], p[22+k] == 1}
					if channels[id] == nil {
						order = append(order, id)
					}
					channels[id] = append(channels[id], f)
					p = p[23+k:]
				}
			}
		}
		for _, id := range order {
			fs := channels[id]
			if fs[0].num == 0 && fs[len(fs)-1].last && len(fs) == int(fs[len(fs)-1].num)+1 {
				fmt.Printf("%d blob, %d byte; kênh %x gồm %d khung, đầy đủ ở khối L1 %d\n", blobs, raw, id, len(fs), n)
				channel(fs, n)
				return
			}
		}
	}
	fmt.Println("không có kênh đầy đủ")
}

// channel nối các khung, giải nén và đọc phần đầu của từng lô dạng dải.
func channel(fs []frame, inclusion uint64) {
	var z []byte
	for _, f := range fs {
		z = append(z, f.data...)
	}
	var rd io.Reader
	algo := "brotli"
	if z[0] == 1 {
		rd = brotli.NewReader(bytes.NewReader(z[1:]))
	} else {
		algo = "zlib"
		rd = must(zlib.NewReader(bytes.NewReader(z)))
	}
	s := rlp.NewStream(bufio.NewReader(rd), 0)
	total, batches, blocks, txs := 0, 0, uint64(0), uint64(0)
	for {
		b, err := s.Bytes()
		if err != nil {
			break
		}
		total += len(b)
		batches++
		if b[0] != 1 {
			fmt.Println("lô đơn, bỏ qua")
			continue
		}
		p := bytes.NewReader(b[1:])
		rel, origin := must(binary.ReadUvarint(p)), must(binary.ReadUvarint(p))
		var parent, check [20]byte
		io.ReadFull(p, parent[:])
		io.ReadFull(p, check[:])
		count := must(binary.ReadUvarint(p))
		bits := make([]byte, (count+7)/8)
		io.ReadFull(p, bits)
		k := uint64(0)
		for i := uint64(0); i < count; i++ {
			k += must(binary.ReadUvarint(p))
		}
		first := l2Block0 + rel/2
		pre := l2ByNumber(first - 1)
		last := must(l1.HeaderByNumber(ctx, new(big.Int).SetUint64(origin)))
		last2 := l2ByNumber(first + count - 1)
		if batches <= 2 {
			fmt.Printf("lô dải %d: khối L2 %d..%d (%d khối), %d giao dịch người dùng, gốc L1 cuối %d\n", batches, first, first+count-1, count, k, origin)
			fmt.Printf("   khối cha khớp: %v; gốc L1 khớp: %v; khối L2 cuối %s, khối L1 chứa lô sau gốc %d khối\n",
				bytes.Equal(pre.Hash[:20], parent[:]), bytes.Equal(last.Hash().Bytes()[:20], check[:]), clock(uint64(last2.Timestamp)), inclusion-origin)
		}
		blocks, txs = blocks+count, txs+k
	}
	fmt.Printf("nén %s: %d byte -> %d byte; %d lô, %d khối L2, %d giao dịch, %.1f byte blob mỗi giao dịch\n", algo, total, len(z), batches, blocks, txs, float64(len(z))/float64(txs))
}

const portalABI = `[
{"type":"function","name":"proveWithdrawalTransaction","inputs":[
 {"name":"tx","type":"tuple","components":[{"name":"nonce","type":"uint256"},{"name":"sender","type":"address"},{"name":"target","type":"address"},{"name":"value","type":"uint256"},{"name":"gasLimit","type":"uint256"},{"name":"data","type":"bytes"}]},
 {"name":"index","type":"uint256"},
 {"name":"root","type":"tuple","components":[{"name":"version","type":"bytes32"},{"name":"stateRoot","type":"bytes32"},{"name":"messagePasserStorageRoot","type":"bytes32"},{"name":"latestBlockhash","type":"bytes32"}]},
 {"name":"proof","type":"bytes[]"}]},
{"type":"function","name":"disputeGameFactory","inputs":[],"outputs":[{"type":"address"}]},
{"type":"function","name":"proofMaturityDelaySeconds","inputs":[],"outputs":[{"type":"uint256"}]},
{"type":"function","name":"disputeGameFinalityDelaySeconds","inputs":[],"outputs":[{"type":"uint256"}]},
{"type":"function","name":"gameAtIndex","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint32"},{"type":"uint64"},{"type":"address"}]},
{"type":"function","name":"rootClaim","inputs":[],"outputs":[{"type":"bytes32"}]},
{"type":"function","name":"extraData","inputs":[],"outputs":[{"type":"bytes"}]},
{"type":"function","name":"l2BlockNumber","inputs":[],"outputs":[{"type":"uint256"}]},
{"type":"function","name":"maxClockDuration","inputs":[],"outputs":[{"type":"uint64"}]},
{"type":"function","name":"proofSubmitters","inputs":[{"type":"bytes32"},{"type":"uint256"}],"outputs":[{"type":"address"}]},
{"type":"function","name":"provenWithdrawals","inputs":[{"type":"bytes32"},{"type":"address"}],"outputs":[{"type":"address"},{"type":"uint64"}]}]`

var pa = must(abi.JSON(strings.NewReader(portalABI)))

func view(to common.Address, f string, args ...any) ([]any, error) {
	out, err := l1.CallContract(ctx, ethereum.CallMsg{To: &to, Data: must(pa.Pack(f, args...))}, nil)
	if err != nil {
		return nil, err
	}
	return pa.Unpack(f, out)
}

func rut(prove common.Hash) {
	fmt.Println("== rút: kiểm lại bằng chứng của một lệnh rút")
	tx, _, err := l1.TransactionByHash(ctx, prove)
	must(0, err)
	m := pa.Methods["proveWithdrawalTransaction"]
	if !bytes.Equal(tx.Data()[:4], m.ID) {
		log.Fatal("giao dịch không gọi thẳng proveWithdrawalTransaction")
	}
	var a struct {
		Tx struct {
			Nonce          *big.Int
			Sender, Target common.Address
			Value          *big.Int
			GasLimit       *big.Int
			Data           []byte
		}
		Index *big.Int
		Root  struct{ Version, StateRoot, MessagePasserStorageRoot, LatestBlockhash [32]byte }
		Proof [][]byte
	}
	must(0, m.Inputs.Copy(&a, must(m.Inputs.Unpack(tx.Data()[4:]))))
	six := abi.Arguments{}
	for _, t := range []string{"uint256", "address", "address", "uint256", "uint256", "bytes"} {
		six = append(six, abi.Argument{Type: must(abi.NewType(t, "", nil))})
	}
	w := crypto.Keccak256Hash(must(six.Pack(a.Tx.Nonce, a.Tx.Sender, a.Tx.Target, a.Tx.Value, a.Tx.GasLimit, a.Tx.Data)))
	r := must(l1.TransactionReceipt(ctx, prove))
	ok := false
	for _, l := range r.Logs {
		if l.Address == portal && len(l.Topics) > 1 && l.Topics[1] == w {
			ok = true
		}
	}
	fmt.Printf("hash lệnh rút %v, trùng sự kiện WithdrawalProven: %v\n", w, ok)
	// Bước 1: gốc đầu ra.
	out := crypto.Keccak256Hash(a.Root.Version[:], a.Root.StateRoot[:], a.Root.MessagePasserStorageRoot[:], a.Root.LatestBlockhash[:])
	fac := must(view(portal, "disputeGameFactory"))[0].(common.Address)
	game := must(view(fac, "gameAtIndex", a.Index))
	addr := game[2].(common.Address)
	claim := common.Hash(must(view(addr, "rootClaim"))[0].([32]byte))
	fmt.Printf("trò chơi số %v, loại %v, tạo lúc %s, rootClaim %v\n", a.Index, game[0], time.Unix(int64(game[1].(uint64)), 0).UTC().Format(time.DateTime), claim)
	var num uint64
	if v, err := view(addr, "l2BlockNumber"); err == nil {
		num = v[0].(*big.Int).Uint64()
	} else {
		// Siêu gốc: phiên bản(1), thời điểm(8), sau đó các cặp (mã chuỗi, gốc đầu ra).
		x := must(view(addr, "extraData"))[0].([]byte)
		t := binary.BigEndian.Uint64(x[1:9])
		num = l2Block0 + (t-l2Time0)/2
		fmt.Printf("siêu gốc của %d chuỗi tại thời điểm %s, tính lại trùng rootClaim: %v\n", (len(x)-9)/64, clock(t), crypto.Keccak256Hash(x) == claim)
		for i := 9; i < len(x); i += 64 {
			id := new(big.Int).SetBytes(x[i : i+32])
			fmt.Printf("   chuỗi %v: gốc đầu ra 0x%x...\n", id, x[i+32:i+40])
			if id.Uint64() == 10 {
				claim = common.BytesToHash(x[i+32 : i+64])
			}
		}
	}
	fmt.Println("gốc đầu ra tính lại từ bốn thành phần trùng với giá trị trong trò chơi:", claim == out)
	h := l2ByNumber(num)
	fmt.Printf("khối L2 %v: gốc trạng thái trùng %v, hash trùng %v, gốc lưu trữ của hợp đồng nhắn tin trùng %v\n", num,
		h.StateRoot == a.Root.StateRoot, h.Hash == a.Root.LatestBlockhash, h.WithdrawalsRoot == a.Root.MessagePasserStorageRoot)
	// Bước 3: bằng chứng Merkle Patricia cho slot keccak(hash lệnh rút || 0).
	db := memorydb.New()
	size := 0
	for _, n := range a.Proof {
		db.Put(crypto.Keccak256(n), n)
		size += len(n)
	}
	key := crypto.Keccak256(crypto.Keccak256(w[:], word(0)))
	v, err := trie.VerifyProof(a.Root.MessagePasserStorageRoot, key, db)
	fmt.Printf("bằng chứng %d nút, %d byte: giá trị 0x%x, lỗi %v; gas %d\n", len(a.Proof), size, v, err, r.GasUsed)
	key[31] ^= 1
	v, err = trie.VerifyProof(a.Root.MessagePasserStorageRoot, key, db)
	fmt.Printf("đổi một bit của khóa: giá trị 0x%x, có lỗi: %v\n", v, err != nil)
	fmt.Printf("chờ sau khi chứng minh: %v giây; chờ sau khi trò chơi kết thúc: %v giây\n", must(view(portal, "proofMaturityDelaySeconds"))[0], must(view(portal, "disputeGameFinalityDelaySeconds"))[0])
	if d, err := view(addr, "maxClockDuration"); err == nil {
		fmt.Printf("đồng hồ tối đa của mỗi bên trong trò chơi: %v giây\n", d[0])
	}
	// Thời gian chờ thật của các lệnh rút hoàn tất gần đây.
	topic := crypto.Keccak256Hash([]byte("WithdrawalFinalized(bytes32,bool)"))
	shown := 0
	for b := r.BlockNumber.Uint64(); shown < 4 && b > r.BlockNumber.Uint64()-5000; b -= 100 {
		for _, l := range must(l1.FilterLogs(ctx, ethereum.FilterQuery{FromBlock: new(big.Int).SetUint64(b - 99), ToBlock: new(big.Int).SetUint64(b), Addresses: []common.Address{portal}, Topics: [][]common.Hash{{topic}}})) {
			who := must(view(portal, "proofSubmitters", l.Topics[1], new(big.Int)))[0].(common.Address)
			t := must(view(portal, "provenWithdrawals", l.Topics[1], who))[1].(uint64)
			fmt.Printf("lệnh rút %.12s... hoàn tất ở khối L1 %d, %.2f ngày sau khi chứng minh\n", l.Topics[1].Hex(), l.BlockNumber, float64(must(l1.HeaderByNumber(ctx, new(big.Int).SetUint64(l.BlockNumber))).Time-t)/86400)
			shown++
		}
	}
}

func main() {
	what := "tất cả"
	if len(os.Args) > 1 {
		what = os.Args[1]
	}
	if what == "nap" || what == "tất cả" {
		nap(26630270)
	}
	if what == "lo" || what == "tất cả" {
		lo(26630315)
	}
	if what == "rut" || what == "tất cả" {
		rut(common.HexToHash("0x602a1b7890573d6cb8ddef323dd92521605c6c6810bee76aaf66eb94a80fa376"))
	}
}
