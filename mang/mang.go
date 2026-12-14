// Package mang dựng mạng thử trong bộ nhớ theo quy tắc Osaka cho các ví dụ.
package mang

import (
	"context"
	"crypto/ecdsa"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/eth/ethconfig"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/ethereum/go-ethereum/node"
	"github.com/ethereum/go-ethereum/params"
)

// Must dừng chương trình khi có lỗi.
func Must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

// Khóa mẫu công khai, không dùng để giữ tài sản thật.
var (
	AliceKey = Must(crypto.HexToECDSA("4646464646464646464646464646464646464646464646464646464646464646"))
	BobKey   = Must(crypto.HexToECDSA("4747474747474747474747474747474747474747474747474747474747474747"))
	Alice    = crypto.PubkeyToAddress(AliceKey.PublicKey)
	Bob      = crypto.PubkeyToAddress(BobKey.PublicKey)
	Carol    = common.HexToAddress("0x3535353535353535353535353535353535353535")
)

// Net là một mạng thử một nút.
type Net struct {
	*simulated.Backend
	simulated.Client
	ChainID *big.Int
}

// New tạo mạng có Alice và Bob, mỗi người 100 ETH, áp dụng đúng quy tắc Osaka.
func New() *Net { return NewWith(nil) }

// NewWith tạo mạng như New, kèm các tài khoản có sẵn trong khối gốc.
func NewWith(extra types.GenesisAlloc) *Net {
	eth100 := new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether))
	alloc := types.GenesisAlloc{Alice: {Balance: eth100}, Bob: {Balance: eth100}}
	for a, acc := range extra {
		alloc[a] = acc
	}
	b := simulated.NewBackend(alloc, func(_ *node.Config, c *ethconfig.Config) {
		g := *c.Genesis
		conf := *g.Config
		conf.AmsterdamTime, conf.BogotaTime = nil, nil
		g.Config = &conf
		c.Genesis = &g
	})
	n := &Net{Backend: b, Client: b.Client()}
	n.ChainID = Must(n.Client.ChainID(context.Background()))
	return n
}

// Send ký một giao dịch, gửi đi, tạo khối và trả về biên nhận.
func (n *Net) Send(key *ecdsa.PrivateKey, inner types.TxData) (*types.Transaction, *types.Receipt) {
	ctx := context.Background()
	tx := Must(types.SignNewTx(key, types.LatestSignerForChainID(n.ChainID), inner))
	if err := n.SendTransaction(ctx, tx); err != nil {
		log.Fatal(err)
	}
	n.Commit()
	return tx, Must(n.TransactionReceipt(ctx, tx.Hash()))
}

var _ = core.ErrNonceTooLow
