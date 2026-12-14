package main

import (
	"math/big"

	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
)

type chain struct {
	c    *params.ChainConfig
	n, t uint64
}

func (x chain) Config() *params.ChainConfig { return x.c }
func (x chain) Genesis() *types.Block       { return core.DefaultGenesisBlock().ToBlock() }
func (x chain) CurrentHeader() *types.Header {
	return &types.Header{Number: new(big.Int).SetUint64(x.n), Time: x.t}
}
