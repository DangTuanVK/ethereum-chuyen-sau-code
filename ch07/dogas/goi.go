package main

import (
	"ethbook/ch05/geth"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
)

func callMsg(to common.Address, data []byte) ethereum.CallMsg {
	return ethereum.CallMsg{From: mang.Alice, To: &to, Data: data, Gas: 1e6}
}

// frame chạy mã với dữ liệu gọi trên máy ảo của Geth và trả về gas của khung, chưa trừ phần hoàn.
func frame(code, data []byte, slots map[common.Hash]common.Hash) (used uint64) {
	cfg := geth.Config(5e6, &tracing.Hooks{OnExit: func(_ int, _ []byte, g uint64, _ error, _ bool) { used = g }})
	to := common.HexToAddress("0xaaaa")
	cfg.State.SetCode(to, code, tracing.CodeChangeUnspecified)
	for k, v := range slots {
		cfg.State.SetState(to, k, v)
	}
	cfg.State.Finalise(cfg.ChainConfig.Rules(cfg.BlockNumber, true, cfg.Time))
	_, _, err := runtime.Call(to, data, cfg)
	mang.Must(0, err)
	for i := byte(0); i < 8; i++ {
		k := common.BytesToHash([]byte{i})
		slots[k] = cfg.State.GetState(to, k)
	}
	return used
}
