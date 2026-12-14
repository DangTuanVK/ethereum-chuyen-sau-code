// Package nhanh tạo cấu hình và khối gốc giống nhau, chỉ khác quy tắc Osaka hay Amsterdam.
package nhanh

import (
	"maps"
	"math/big"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
)

// Config trả về cấu hình có mọi nâng cấp tới Osaka, thêm Amsterdam nếu được yêu cầu.
func Config(amsterdam bool) *params.ChainConfig {
	c := *params.MergedTestChainConfig
	c.AmsterdamTime, c.BogotaTime = nil, nil
	if amsterdam {
		c.AmsterdamTime = new(uint64)
	}
	return &c
}

// Genesis có Alice, Bob và sáu hợp đồng hệ thống.
func Genesis(amsterdam bool, gasLimit uint64, extra types.GenesisAlloc) *core.Genesis {
	eth100 := new(big.Int).Mul(big.NewInt(100), big.NewInt(params.Ether))
	alloc := types.GenesisAlloc{
		mang.Alice:                       {Balance: eth100},
		mang.Bob:                         {Balance: eth100},
		params.BeaconRootsAddress:        {Nonce: 1, Code: params.BeaconRootsCode, Balance: common.Big0},
		params.HistoryStorageAddress:     {Nonce: 1, Code: params.HistoryStorageCode, Balance: common.Big0},
		params.WithdrawalQueueAddress:    {Nonce: 1, Code: params.WithdrawalQueueCode, Balance: common.Big0},
		params.ConsolidationQueueAddress: {Nonce: 1, Code: params.ConsolidationQueueCode, Balance: common.Big0},
		params.BuilderDepositAddress:     {Nonce: 1, Code: params.BuilderDepositCode, Balance: common.Big0},
		params.BuilderExitAddress:        {Nonce: 1, Code: params.BuilderExitCode, Balance: common.Big0},
	}
	maps.Copy(alloc, extra)
	return &core.Genesis{Config: Config(amsterdam), Alloc: alloc, GasLimit: gasLimit}
}
