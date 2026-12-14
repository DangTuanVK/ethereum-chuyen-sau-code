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

// GoiNhieuCall is an auto generated low-level Go binding around an user-defined struct.
type GoiNhieuCall struct {
	To    common.Address
	Value *big.Int
	Data  []byte
}

// GoiNhieuMetaData contains all meta data concerning the GoiNhieu contract.
var GoiNhieuMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"NotSelf\",\"type\":\"error\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"internalType\":\"structGoiNhieu.Call[]\",\"name\":\"calls\",\"type\":\"tuple[]\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "GoiNhieu",
	Bin: "0x6080604052348015600e575f5ffd5b506102ce8061001c5f395ff3fe608060405260043610610020575f3560e01c80633f707e6b1461002b575f5ffd5b3661002757005b5f5ffd5b61003e61003936600461016f565b610040565b005b333014610060576040516314e1dbf760e11b815260040160405180910390fd5b5f5b8181101561016a575f5f84848481811061007e5761007e6101e0565b905060200281019061009091906101f4565b61009e906020810190610212565b6001600160a01b03168585858181106100b9576100b96101e0565b90506020028101906100cb91906101f4565b602001358686868181106100e1576100e16101e0565b90506020028101906100f391906101f4565b61010190604081019061023f565b60405161010f929190610289565b5f6040518083038185875af1925050503d805f8114610149576040519150601f19603f3d011682016040523d82523d5f602084013e61014e565b606091505b50915091508161016057805160208201fd5b5050600101610062565b505050565b5f5f60208385031215610180575f5ffd5b823567ffffffffffffffff811115610196575f5ffd5b8301601f810185136101a6575f5ffd5b803567ffffffffffffffff8111156101bc575f5ffd5b8560208260051b84010111156101d0575f5ffd5b6020919091019590945092505050565b634e487b7160e01b5f52603260045260245ffd5b5f8235605e19833603018112610208575f5ffd5b9190910192915050565b5f60208284031215610222575f5ffd5b81356001600160a01b0381168114610238575f5ffd5b9392505050565b5f5f8335601e19843603018112610254575f5ffd5b83018035915067ffffffffffffffff82111561026e575f5ffd5b602001915036819003821315610282575f5ffd5b9250929050565b818382375f910190815291905056fea2646970667358221220279bb57cff8cb672b4d7391d051b27d49ef02d4007ef1a825b9e968e85e0d96464736f6c63430009000033",
}

// GoiNhieu is an auto generated Go binding around an Ethereum contract.
type GoiNhieu struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *GoiNhieu) GetABI() abi.ABI {
	return c.abi
}

// NewGoiNhieu creates a new instance of GoiNhieu.
func NewGoiNhieu() *GoiNhieu {
	parsed, err := GoiNhieuMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &GoiNhieu{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *GoiNhieu) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f707e6b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute((address,uint256,bytes)[] calls) payable returns()
func (goiNhieu *GoiNhieu) PackExecute(calls []GoiNhieuCall) []byte {
	enc, err := goiNhieu.abi.Pack("execute", calls)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3f707e6b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function execute((address,uint256,bytes)[] calls) payable returns()
func (goiNhieu *GoiNhieu) TryPackExecute(calls []GoiNhieuCall) ([]byte, error) {
	return goiNhieu.abi.Pack("execute", calls)
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (goiNhieu *GoiNhieu) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], goiNhieu.abi.Errors["NotSelf"].ID.Bytes()[:4]) {
		return goiNhieu.UnpackNotSelfError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// GoiNhieuNotSelf represents a NotSelf error raised by the GoiNhieu contract.
type GoiNhieuNotSelf struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotSelf()
func GoiNhieuNotSelfErrorID() common.Hash {
	return common.HexToHash("0x29c3b7ee14a7adaa7fba7b043229509fe963f719303620e91e88c61c6b12de34")
}

// UnpackNotSelfError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotSelf()
func (goiNhieu *GoiNhieu) UnpackNotSelfError(raw []byte) (*GoiNhieuNotSelf, error) {
	out := new(GoiNhieuNotSelf)
	if err := goiNhieu.abi.UnpackIntoInterface(out, "NotSelf", raw); err != nil {
		return nil, err
	}
	return out, nil
}
