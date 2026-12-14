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

// QuyLoiMetaData contains all meta data concerning the QuyLoi contract.
var QuyLoiMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"SendFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"total\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "QuyLoi",
	Bin: "0x6080604052348015600e575f5ffd5b506102078061001c5f395ff3fe60806040526004361061003e575f3560e01c80632ddbd13a146100425780633ccfd60b1461006957806370a082311461007f578063d0e30db0146100aa575b5f5ffd5b34801561004d575f5ffd5b5061005760015481565b60405190815260200160405180910390f35b348015610074575f5ffd5b5061007d6100b2565b005b34801561008a575f5ffd5b5061005761009936600461017f565b5f6020819052908152604090205481565b61007d610142565b335f8181526020819052604080822054905190929083908381818185875af1925050503d805f81146100ff576040519150601f19603f3d011682016040523d82523d5f602084013e610104565b606091505b5050905080610126576040516381063e5160e01b815260040160405180910390fd5b50335f9081526020819052604081205560018054919091039055565b335f90815260208190526040812080543492906101609084906101ac565b925050819055503460015f82825461017891906101ac565b9091555050565b5f6020828403121561018f575f5ffd5b81356001600160a01b03811681146101a5575f5ffd5b9392505050565b808201808211156101cb57634e487b7160e01b5f52601160045260245ffd5b9291505056fea264697066735822122009721cb2b19f23d57e0066483cd96c85941a117a2680c3468c1678d7a4b0a2d264736f6c63430009000033",
}

// QuyLoi is an auto generated Go binding around an Ethereum contract.
type QuyLoi struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *QuyLoi) GetABI() abi.ABI {
	return c.abi
}

// NewQuyLoi creates a new instance of QuyLoi.
func NewQuyLoi() *QuyLoi {
	parsed, err := QuyLoiMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &QuyLoi{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *QuyLoi) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyLoi *QuyLoi) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := quyLoi.abi.Pack("balanceOf", arg0)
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
func (quyLoi *QuyLoi) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return quyLoi.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyLoi *QuyLoi) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := quyLoi.abi.Unpack("balanceOf", data)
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
func (quyLoi *QuyLoi) PackDeposit() []byte {
	enc, err := quyLoi.abi.Pack("deposit")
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
func (quyLoi *QuyLoi) TryPackDeposit() ([]byte, error) {
	return quyLoi.abi.Pack("deposit")
}

// PackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function total() view returns(uint256)
func (quyLoi *QuyLoi) PackTotal() []byte {
	enc, err := quyLoi.abi.Pack("total")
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
func (quyLoi *QuyLoi) TryPackTotal() ([]byte, error) {
	return quyLoi.abi.Pack("total")
}

// UnpackTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2ddbd13a.
//
// Solidity: function total() view returns(uint256)
func (quyLoi *QuyLoi) UnpackTotal(data []byte) (*big.Int, error) {
	out, err := quyLoi.abi.Unpack("total", data)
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
func (quyLoi *QuyLoi) PackWithdraw() []byte {
	enc, err := quyLoi.abi.Pack("withdraw")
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
func (quyLoi *QuyLoi) TryPackWithdraw() ([]byte, error) {
	return quyLoi.abi.Pack("withdraw")
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (quyLoi *QuyLoi) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], quyLoi.abi.Errors["SendFailed"].ID.Bytes()[:4]) {
		return quyLoi.UnpackSendFailedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// QuyLoiSendFailed represents a SendFailed error raised by the QuyLoi contract.
type QuyLoiSendFailed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SendFailed()
func QuyLoiSendFailedErrorID() common.Hash {
	return common.HexToHash("0x81063e51806c3994c498b39c9d9f4124c2e61b7cd154bc84f959aea44d44ce4f")
}

// UnpackSendFailedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SendFailed()
func (quyLoi *QuyLoi) UnpackSendFailedError(raw []byte) (*QuyLoiSendFailed, error) {
	out := new(QuyLoiSendFailed)
	if err := quyLoi.abi.UnpackIntoInterface(out, "SendFailed", raw); err != nil {
		return nil, err
	}
	return out, nil
}
