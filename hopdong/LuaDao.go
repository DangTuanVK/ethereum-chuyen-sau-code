// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package hopdong

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// LuaDaoMetaData contains all meta data concerning the LuaDao contract.
var LuaDaoMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractViOrigin\",\"name\":\"vi\",\"type\":\"address\"}],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "LuaDao",
	Bin: "0x6080604052348015600e575f5ffd5b506101018061001c5f395ff3fe608060405260043610601e575f3560e01c80631e83409a146028575f5ffd5b36602457005b5f5ffd5b3480156032575f5ffd5b506042603e36600460a0565b6044565b005b604051636203b43b60e11b81523060048201526001600160a01b038216803160248301529063c4076876906044015f604051808303815f87803b1580156088575f5ffd5b505af11580156099573d5f5f3e3d5ffd5b5050505050565b5f6020828403121560af575f5ffd5b81356001600160a01b038116811460c4575f5ffd5b939250505056fea264697066735822122015ef99ab59d8b74d71648738175c3615b557905783d626be51c38cbb5b9b922664736f6c63430009000033",
}

// LuaDao is an auto generated Go binding around an Ethereum contract.
type LuaDao struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *LuaDao) GetABI() abi.ABI {
	return c.abi
}

// NewLuaDao creates a new instance of LuaDao.
func NewLuaDao() *LuaDao {
	parsed, err := LuaDaoMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LuaDao{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LuaDao) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e83409a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim(address vi) returns()
func (luaDao *LuaDao) PackClaim(vi common.Address) []byte {
	enc, err := luaDao.abi.Pack("claim", vi)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1e83409a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claim(address vi) returns()
func (luaDao *LuaDao) TryPackClaim(vi common.Address) ([]byte, error) {
	return luaDao.abi.Pack("claim", vi)
}
