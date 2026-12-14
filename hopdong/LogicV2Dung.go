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

// LogicV2DungMetaData contains all meta data concerning the LogicV2Dung contract.
var LogicV2DungMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"total\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "LogicV2Dung",
	Bin: "0x6080604052348015600e575f5ffd5b5060d980601a5f395ff3fe6080604052348015600e575f5ffd5b5060043610603a575f3560e01c80632ddbd13a14603e5780635c975abb1460585780638da5cb5b14607a575b5f5ffd5b60455f5481565b6040519081526020015b60405180910390f35b600154606b90600160a01b900460ff1681565b6040519015158152602001604f565b600154608c906001600160a01b031681565b6040516001600160a01b039091168152602001604f56fea26469706673582212207dae57d0bad80c7ec4358050226988d3d3ce70a60970415f19e91f44e0d26fcd64736f6c63430009000033",
}

// LogicV2Dung is an auto generated Go binding around an Ethereum contract.
type LogicV2Dung struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *LogicV2Dung) GetABI() abi.ABI {
	return c.abi
}

// NewLogicV2Dung creates a new instance of LogicV2Dung.
func NewLogicV2Dung() *LogicV2Dung {
	parsed, err := LogicV2DungMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LogicV2Dung{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LogicV2Dung) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (logicV2Dung *LogicV2Dung) PackOwner() []byte {
	enc, err := logicV2Dung.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner() view returns(address)
func (logicV2Dung *LogicV2Dung) TryPackOwner() ([]byte, error) {
	return logicV2Dung.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (logicV2Dung *LogicV2Dung) UnpackOwner(data []byte) (common.Address, error) {
	out, err := logicV2Dung.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5c975abb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function paused() view returns(bool)
func (logicV2Dung *LogicV2Dung) PackPaused() []byte {
	enc, err := logicV2Dung.abi.Pack("paused")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5c975abb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function paused() view returns(bool)
func (logicV2Dung *LogicV2Dung) TryPackPaused() ([]byte, error) {
	return logicV2Dung.abi.Pack("paused")
}

// UnpackPaused is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (logicV2Dung *LogicV2Dung) UnpackPaused(data []byte) (bool, error) {
	out, err := logicV2Dung.abi.Unpack("paused", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function total() view returns(uint256)
func (logicV2Dung *LogicV2Dung) PackTotal() []byte {
	enc, err := logicV2Dung.abi.Pack("total")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function total() view returns(uint256)
func (logicV2Dung *LogicV2Dung) TryPackTotal() ([]byte, error) {
	return logicV2Dung.abi.Pack("total")
}

// UnpackTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2ddbd13a.
//
// Solidity: function total() view returns(uint256)
func (logicV2Dung *LogicV2Dung) UnpackTotal(data []byte) (*big.Int, error) {
	out, err := logicV2Dung.abi.Unpack("total", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
