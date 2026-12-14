// Package nut khởi động nút Geth cục bộ và đóng vai lớp đồng thuận qua Engine API.
package nut

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/beacon/engine"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/node"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rpc"
)

var ctx = context.Background()

type Node struct {
	name   string
	Eng    *rpc.Client
	Pub    *rpc.Client
	Eth    *ethclient.Client
	cmd    *exec.Cmd
	Stderr string
}

func Start(dir, name string, i int, extra ...string) *Node {
	d := filepath.Join(dir, name)
	mang.Must(0, os.MkdirAll(d, 0o700))
	if out, err := exec.Command("geth", "--datadir", d, "init", filepath.Join(dir, "genesis.json")).CombinedOutput(); err != nil {
		panic(string(out))
	}
	jwt := filepath.Join(dir, "jwt")
	log := mang.Must(os.Create(filepath.Join(dir, name+".log")))
	args := append([]string{"--datadir", d, "--ipcdisable", "--nodiscover", "--nat", "none", "--port", fmt.Sprint(31303 + i),
		"--authrpc.port", fmt.Sprint(18551 + i), "--authrpc.jwtsecret", jwt, "--http", "--http.port", fmt.Sprint(18545 + i),
		"--http.api", "eth,net,admin,debug", "--netrestrict", "127.0.0.0/8", "--networkid", "1337", "--verbosity", "3"}, extra...)
	cmd := exec.Command("geth", args...)
	cmd.Stderr = log
	mang.Must(0, cmd.Start())
	secret := [32]byte(common.FromHex(string(mang.Must(os.ReadFile(jwt)))))
	n := &Node{name: name, cmd: cmd, Stderr: log.Name()}
	for k := 0; ; k++ {
		time.Sleep(200 * time.Millisecond)
		n.Eng = mang.Must(rpc.DialOptions(ctx, fmt.Sprintf("http://127.0.0.1:%d", 18551+i), rpc.WithHTTPAuth(node.NewJWTAuth(secret))))
		n.Pub = mang.Must(rpc.Dial(fmt.Sprintf("http://127.0.0.1:%d", 18545+i)))
		var v string
		if n.Eng.CallContext(ctx, &v, "eth_chainId") == nil && n.Pub.CallContext(ctx, &v, "eth_chainId") == nil {
			break
		}
		if k > 100 {
			panic("geth không khởi động")
		}
	}
	n.Eth = ethclient.NewClient(n.Pub)
	return n
}

func (n *Node) Fcu(head, safe, fin common.Hash, a *engine.PayloadAttributes) engine.ForkChoiceResponse {
	var r engine.ForkChoiceResponse
	mang.Must(0, n.Eng.CallContext(ctx, &r, "engine_forkchoiceUpdatedV3", engine.ForkchoiceStateV1{HeadBlockHash: head, SafeBlockHash: safe, FinalizedBlockHash: fin}, a))
	return r
}

func (n *Node) NewPayload(p *engine.ExecutableData, root common.Hash) engine.PayloadStatusV1 {
	var r engine.PayloadStatusV1
	mang.Must(0, n.Eng.CallContext(ctx, &r, "engine_newPayloadV4", p, []common.Hash{}, root, []hexutil.Bytes{}))
	return r
}

// build tạo một khối trên head: forkchoiceUpdated kèm thuộc tính, chờ, getPayload.
func (n *Node) Build(head common.Hash, t uint64, root common.Hash) *engine.ExecutableData {
	r := n.Fcu(head, common.Hash{}, common.Hash{}, &engine.PayloadAttributes{Timestamp: t, Random: common.Hash{byte(t)}, SuggestedFeeRecipient: mang.Carol, Withdrawals: []*types.Withdrawal{}, BeaconRoot: &root})
	if r.PayloadID == nil {
		panic(fmt.Sprint("không có payloadId: ", r.PayloadStatus))
	}
	time.Sleep(60 * time.Millisecond)
	var e engine.ExecutionPayloadEnvelope
	mang.Must(0, n.Eng.CallContext(ctx, &e, "engine_getPayloadV5", r.PayloadID))
	return e.ExecutionPayload
}

// Init tạo thư mục tạm có khối gốc theo quy tắc Osaka và khóa JWT.
func Init() (dir string, conf params.ChainConfig, g *core.Genesis) {
	dir = mang.Must(os.MkdirTemp("", "nut"))
	g = core.DeveloperGenesisBlock(30_000_000, &mang.Alice)
	conf = *g.Config
	conf.AmsterdamTime, conf.BogotaTime = nil, nil
	g.Config = &conf
	g.Timestamp = 1_700_000_000
	mang.Must(0, os.WriteFile(filepath.Join(dir, "genesis.json"), mang.Must(json.Marshal(g)), 0o600))
	mang.Must(0, os.WriteFile(filepath.Join(dir, "jwt"), []byte(strings.Repeat("42", 32)), 0o600))
	return dir, conf, g
}

// Kill dừng tiến trình geth do Start tạo ra.
func (n *Node) Kill() { n.cmd.Process.Kill(); n.cmd.Wait() }

var _ = big.NewInt
