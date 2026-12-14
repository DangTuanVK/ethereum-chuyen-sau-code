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

// LogicV1MetaData contains all meta data concerning the LogicV1 contract.
var LogicV1MetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"add\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"o\",\"type\":\"address\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"total\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "LogicV1",
	Bin: "0x6080604052348015600e575f5ffd5b506101908061001c5f395ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c80631003e2d21461004e57806319ab453c146100635780632ddbd13a146100935780638da5cb5b146100ae575b5f5ffd5b61006161005c3660046100f1565b6100d9565b005b610061610071366004610108565b600180546001600160a01b0319166001600160a01b0392909216919091179055565b61009b5f5481565b6040519081526020015b60405180910390f35b6001546100c1906001600160a01b031681565b6040516001600160a01b0390911681526020016100a5565b805f5f8282546100e99190610135565b909155505050565b5f60208284031215610101575f5ffd5b5035919050565b5f60208284031215610118575f5ffd5b81356001600160a01b038116811461012e575f5ffd5b9392505050565b8082018082111561015457634e487b7160e01b5f52601160045260245ffd5b9291505056fea264697066735822122079de612750d280bdcc6c4c84b17a46860c6af18e9abe25a8ffdaa842dc62d39364736f6c63430009000033",
}

// LogicV1 is an auto generated Go binding around an Ethereum contract.
type LogicV1 struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *LogicV1) GetABI() abi.ABI {
	return c.abi
}

// NewLogicV1 creates a new instance of LogicV1.
func NewLogicV1() *LogicV1 {
	parsed, err := LogicV1MetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LogicV1{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LogicV1) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAdd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1003e2d2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function add(uint256 x) returns()
func (logicV1 *LogicV1) PackAdd(x *big.Int) []byte {
	enc, err := logicV1.abi.Pack("add", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAdd is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1003e2d2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function add(uint256 x) returns()
func (logicV1 *LogicV1) TryPackAdd(x *big.Int) ([]byte, error) {
	return logicV1.abi.Pack("add", x)
}

// PackInit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19ab453c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function init(address o) returns()
func (logicV1 *LogicV1) PackInit(o common.Address) []byte {
	enc, err := logicV1.abi.Pack("init", o)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19ab453c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function init(address o) returns()
func (logicV1 *LogicV1) TryPackInit(o common.Address) ([]byte, error) {
	return logicV1.abi.Pack("init", o)
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (logicV1 *LogicV1) PackOwner() []byte {
	enc, err := logicV1.abi.Pack("owner")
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
func (logicV1 *LogicV1) TryPackOwner() ([]byte, error) {
	return logicV1.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (logicV1 *LogicV1) UnpackOwner(data []byte) (common.Address, error) {
	out, err := logicV1.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function total() view returns(uint256)
func (logicV1 *LogicV1) PackTotal() []byte {
	enc, err := logicV1.abi.Pack("total")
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
func (logicV1 *LogicV1) TryPackTotal() ([]byte, error) {
	return logicV1.abi.Pack("total")
}

// UnpackTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2ddbd13a.
//
// Solidity: function total() view returns(uint256)
func (logicV1 *LogicV1) UnpackTotal(data []byte) (*big.Int, error) {
	out, err := logicV1.abi.Unpack("total", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
