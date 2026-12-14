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

// LogicSoMetaData contains all meta data concerning the LogicSo contract.
var LogicSoMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"limit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"setLimit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"used\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "LogicSo",
	Bin: "0x6080604052348015600e575f5ffd5b5060bc80601a5f395ff3fe6080604052348015600e575f5ffd5b5060043610603a575f3560e01c806327ea6f2b14603e57806363898e2b14604f578063a4d66daf146069575b5f5ffd5b604d60493660046070565b5f55565b005b605760015481565b60405190815260200160405180910390f35b60575f5481565b5f60208284031215607f575f5ffd5b503591905056fea264697066735822122017945799fcce6613d66525c8898fc19b66d10ceb777353dfce4c7a6fd3f6f19664736f6c63430009000033",
}

// LogicSo is an auto generated Go binding around an Ethereum contract.
type LogicSo struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *LogicSo) GetABI() abi.ABI {
	return c.abi
}

// NewLogicSo creates a new instance of LogicSo.
func NewLogicSo() *LogicSo {
	parsed, err := LogicSoMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LogicSo{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LogicSo) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackLimit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4d66daf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function limit() view returns(uint256)
func (logicSo *LogicSo) PackLimit() []byte {
	enc, err := logicSo.abi.Pack("limit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLimit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa4d66daf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function limit() view returns(uint256)
func (logicSo *LogicSo) TryPackLimit() ([]byte, error) {
	return logicSo.abi.Pack("limit")
}

// UnpackLimit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa4d66daf.
//
// Solidity: function limit() view returns(uint256)
func (logicSo *LogicSo) UnpackLimit(data []byte) (*big.Int, error) {
	out, err := logicSo.abi.Unpack("limit", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetLimit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x27ea6f2b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setLimit(uint256 x) returns()
func (logicSo *LogicSo) PackSetLimit(x *big.Int) []byte {
	enc, err := logicSo.abi.Pack("setLimit", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetLimit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x27ea6f2b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setLimit(uint256 x) returns()
func (logicSo *LogicSo) TryPackSetLimit(x *big.Int) ([]byte, error) {
	return logicSo.abi.Pack("setLimit", x)
}

// PackUsed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63898e2b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function used() view returns(uint256)
func (logicSo *LogicSo) PackUsed() []byte {
	enc, err := logicSo.abi.Pack("used")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUsed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x63898e2b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function used() view returns(uint256)
func (logicSo *LogicSo) TryPackUsed() ([]byte, error) {
	return logicSo.abi.Pack("used")
}

// UnpackUsed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x63898e2b.
//
// Solidity: function used() view returns(uint256)
func (logicSo *LogicSo) UnpackUsed(data []byte) (*big.Int, error) {
	out, err := logicSo.abi.Unpack("used", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
