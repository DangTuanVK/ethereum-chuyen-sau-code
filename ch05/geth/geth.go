// Package geth chạy bytecode trên máy ảo của Geth với quy tắc Osaka.
package geth

import (
	"math/big"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/core/vm/runtime"
	"github.com/ethereum/go-ethereum/params"
)

// OsakaTime nằm sau khi Osaka có hiệu lực trên mạng chính.
const OsakaTime = 1797136115

var Contract = common.BytesToAddress([]byte("contract"))

// Config trả về cấu hình Osaka với một trạng thái rỗng trong bộ nhớ.
func Config(gas uint64, hooks *tracing.Hooks) *runtime.Config {
	st := mang.Must(state.New(types.EmptyRootHash, state.NewDatabaseForTesting()))
	return &runtime.Config{ChainConfig: params.MainnetChainConfig, BlockNumber: big.NewInt(26618941), Time: OsakaTime, GasLimit: gas, State: st, Origin: mang.Alice, EVMConfig: vm.Config{Tracer: hooks}}
}
