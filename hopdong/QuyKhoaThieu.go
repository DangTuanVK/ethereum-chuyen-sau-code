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

// QuyKhoaThieuMetaData contains all meta data concerning the QuyKhoaThieu contract.
var QuyKhoaThieuMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"Reentrancy\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SendFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"move\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"total\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "QuyKhoaThieu",
	Bin: "0x6080604052348015600e575f5ffd5b506103128061001c5f395ff3fe608060405260043610610049575f3560e01c80632ddbd13a1461004d5780633ccfd60b1461007457806370a082311461008a578063987ff31c146100b5578063d0e30db0146100d4575b5f5ffd5b348015610058575f5ffd5b5061006260015481565b60405190815260200160405180910390f35b34801561007f575f5ffd5b506100886100dc565b005b348015610095575f5ffd5b506100626100a4366004610254565b5f6020819052908152604090205481565b3480156100c0575f5ffd5b506100886100cf366004610274565b6101a9565b6100886101fc565b60ff5f5c16156100ff5760405163558a1e0360e11b815260040160405180910390fd5b60015f805c60ff19168217905d50335f8181526020819052604080822054905190929083908381818185875af1925050503d805f811461015a576040519150601f19603f3d011682016040523d82523d5f602084013e61015f565b606091505b5050905080610181576040516381063e5160e01b815260040160405180910390fd5b50335f908152602081905260408120819055600180549290920390915560ff19815c16815d50565b335f90815260208190526040812080548392906101c79084906102b0565b90915550506001600160a01b0382165f90815260208190526040812080548392906101f39084906102c9565b90915550505050565b335f908152602081905260408120805434929061021a9084906102c9565b925050819055503460015f82825461023291906102c9565b9091555050565b80356001600160a01b038116811461024f575f5ffd5b919050565b5f60208284031215610264575f5ffd5b61026d82610239565b9392505050565b5f5f60408385031215610285575f5ffd5b61028e83610239565b946020939093013593505050565b634e487b7160e01b5f52601160045260245ffd5b818103818111156102c3576102c361029c565b92915050565b808201808211156102c3576102c361029c56fea2646970667358221220caff2f67d714d428e3450843347ed1e542d53b056623a8c813fb3a17f671e23764736f6c63430009000033",
}

// QuyKhoaThieu is an auto generated Go binding around an Ethereum contract.
type QuyKhoaThieu struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *QuyKhoaThieu) GetABI() abi.ABI {
	return c.abi
}

// NewQuyKhoaThieu creates a new instance of QuyKhoaThieu.
func NewQuyKhoaThieu() *QuyKhoaThieu {
	parsed, err := QuyKhoaThieuMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &QuyKhoaThieu{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *QuyKhoaThieu) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyKhoaThieu *QuyKhoaThieu) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := quyKhoaThieu.abi.Pack("balanceOf", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyKhoaThieu *QuyKhoaThieu) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return quyKhoaThieu.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyKhoaThieu *QuyKhoaThieu) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := quyKhoaThieu.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns()
func (quyKhoaThieu *QuyKhoaThieu) PackDeposit() []byte {
	enc, err := quyKhoaThieu.abi.Pack("deposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit() payable returns()
func (quyKhoaThieu *QuyKhoaThieu) TryPackDeposit() ([]byte, error) {
	return quyKhoaThieu.abi.Pack("deposit")
}

// PackMove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x987ff31c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function move(address to, uint256 v) returns()
func (quyKhoaThieu *QuyKhoaThieu) PackMove(to common.Address, v *big.Int) []byte {
	enc, err := quyKhoaThieu.abi.Pack("move", to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x987ff31c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function move(address to, uint256 v) returns()
func (quyKhoaThieu *QuyKhoaThieu) TryPackMove(to common.Address, v *big.Int) ([]byte, error) {
	return quyKhoaThieu.abi.Pack("move", to, v)
}

// PackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function total() view returns(uint256)
func (quyKhoaThieu *QuyKhoaThieu) PackTotal() []byte {
	enc, err := quyKhoaThieu.abi.Pack("total")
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
func (quyKhoaThieu *QuyKhoaThieu) TryPackTotal() ([]byte, error) {
	return quyKhoaThieu.abi.Pack("total")
}

// UnpackTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2ddbd13a.
//
// Solidity: function total() view returns(uint256)
func (quyKhoaThieu *QuyKhoaThieu) UnpackTotal(data []byte) (*big.Int, error) {
	out, err := quyKhoaThieu.abi.Unpack("total", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw() returns()
func (quyKhoaThieu *QuyKhoaThieu) PackWithdraw() []byte {
	enc, err := quyKhoaThieu.abi.Pack("withdraw")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdraw() returns()
func (quyKhoaThieu *QuyKhoaThieu) TryPackWithdraw() ([]byte, error) {
	return quyKhoaThieu.abi.Pack("withdraw")
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (quyKhoaThieu *QuyKhoaThieu) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], quyKhoaThieu.abi.Errors["Reentrancy"].ID.Bytes()[:4]) {
		return quyKhoaThieu.UnpackReentrancyError(raw[4:])
	}
	if bytes.Equal(raw[:4], quyKhoaThieu.abi.Errors["SendFailed"].ID.Bytes()[:4]) {
		return quyKhoaThieu.UnpackSendFailedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// QuyKhoaThieuReentrancy represents a Reentrancy error raised by the QuyKhoaThieu contract.
type QuyKhoaThieuReentrancy struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error Reentrancy()
func QuyKhoaThieuReentrancyErrorID() common.Hash {
	return common.HexToHash("0xab143c06c9772d69bbbc9f2fe74acd02f810e93b099f3d1dac8448ac9ae35991")
}

// UnpackReentrancyError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error Reentrancy()
func (quyKhoaThieu *QuyKhoaThieu) UnpackReentrancyError(raw []byte) (*QuyKhoaThieuReentrancy, error) {
	out := new(QuyKhoaThieuReentrancy)
	if err := quyKhoaThieu.abi.UnpackIntoInterface(out, "Reentrancy", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// QuyKhoaThieuSendFailed represents a SendFailed error raised by the QuyKhoaThieu contract.
type QuyKhoaThieuSendFailed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SendFailed()
func QuyKhoaThieuSendFailedErrorID() common.Hash {
	return common.HexToHash("0x81063e51806c3994c498b39c9d9f4124c2e61b7cd154bc84f959aea44d44ce4f")
}

// UnpackSendFailedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SendFailed()
func (quyKhoaThieu *QuyKhoaThieu) UnpackSendFailedError(raw []byte) (*QuyKhoaThieuSendFailed, error) {
	out := new(QuyKhoaThieuSendFailed)
	if err := quyKhoaThieu.abi.UnpackIntoInterface(out, "SendFailed", raw); err != nil {
		return nil, err
	}
	return out, nil
}
