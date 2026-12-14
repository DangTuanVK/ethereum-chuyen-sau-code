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

// QuyDocMetaData contains all meta data concerning the QuyDoc contract.
var QuyDocMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"price\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"shares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"s\",\"type\":\"uint256\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "QuyDoc",
	Bin: "0x6080604052348015600e575f5ffd5b506103ca8061001c5f395ff3fe608060405260043610610054575f3560e01c80632e1a7d4d146100585780633a98ef3914610079578063a035b1fe146100a0578063a9059cbb146100b4578063ce7c2ac2146100d3578063d0e30db0146100fe575b5f5ffd5b348015610063575f5ffd5b506100776100723660046102a4565b610106565b005b348015610084575f5ffd5b5061008e60015481565b60405190815260200160405180910390f35b3480156100ab575f5ffd5b5061008e6101d2565b3480156100bf575f5ffd5b506100776100ce3660046102d6565b6101f8565b3480156100de575f5ffd5b5061008e6100ed3660046102fe565b5f6020819052908152604090205481565b610077610259565b60ff5f5c1615610114575f5ffd5b60015f805c60ff19168217905d506001545f9033906101334785610332565b61013d919061034f565b6040515f81818185875af1925050503d805f8114610176576040519150601f19603f3d011682016040523d82523d5f602084013e61017b565b606091505b5050905080610188575f5ffd5b335f90815260208190526040812080548492906101a690849061036e565b925050819055508160015f8282546101be919061036e565b909155505f905060ff19815c16815d505050565b6001545f906101e947670de0b6b3a7640000610332565b6101f3919061034f565b905090565b60ff5f5c1615610206575f5ffd5b335f908152602081905260408120805483929061022490849061036e565b90915550506001600160a01b0382165f9081526020819052604081208054839290610250908490610381565b90915550505050565b60ff5f5c1615610267575f5ffd5b335f9081526020819052604081208054349290610285908490610381565b925050819055503460015f82825461029d9190610381565b9091555050565b5f602082840312156102b4575f5ffd5b5035919050565b80356001600160a01b03811681146102d1575f5ffd5b919050565b5f5f604083850312156102e7575f5ffd5b6102f0836102bb565b946020939093013593505050565b5f6020828403121561030e575f5ffd5b610317826102bb565b9392505050565b634e487b7160e01b5f52601160045260245ffd5b80820281158282048414176103495761034961031e565b92915050565b5f8261036957634e487b7160e01b5f52601260045260245ffd5b500490565b818103818111156103495761034961031e565b808201808211156103495761034961031e56fea26469706673582212201e6ca21f0557b03a5abdf1433edddf3ef38acc5623f7b951a8d1d66b22f68abe64736f6c63430009000033",
}

// QuyDoc is an auto generated Go binding around an Ethereum contract.
type QuyDoc struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *QuyDoc) GetABI() abi.ABI {
	return c.abi
}

// NewQuyDoc creates a new instance of QuyDoc.
func NewQuyDoc() *QuyDoc {
	parsed, err := QuyDocMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &QuyDoc{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *QuyDoc) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns()
func (quyDoc *QuyDoc) PackDeposit() []byte {
	enc, err := quyDoc.abi.Pack("deposit")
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
func (quyDoc *QuyDoc) TryPackDeposit() ([]byte, error) {
	return quyDoc.abi.Pack("deposit")
}

// PackPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa035b1fe.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function price() view returns(uint256)
func (quyDoc *QuyDoc) PackPrice() []byte {
	enc, err := quyDoc.abi.Pack("price")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa035b1fe.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function price() view returns(uint256)
func (quyDoc *QuyDoc) TryPackPrice() ([]byte, error) {
	return quyDoc.abi.Pack("price")
}

// UnpackPrice is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa035b1fe.
//
// Solidity: function price() view returns(uint256)
func (quyDoc *QuyDoc) UnpackPrice(data []byte) (*big.Int, error) {
	out, err := quyDoc.abi.Unpack("price", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xce7c2ac2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function shares(address ) view returns(uint256)
func (quyDoc *QuyDoc) PackShares(arg0 common.Address) []byte {
	enc, err := quyDoc.abi.Pack("shares", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xce7c2ac2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function shares(address ) view returns(uint256)
func (quyDoc *QuyDoc) TryPackShares(arg0 common.Address) ([]byte, error) {
	return quyDoc.abi.Pack("shares", arg0)
}

// UnpackShares is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xce7c2ac2.
//
// Solidity: function shares(address ) view returns(uint256)
func (quyDoc *QuyDoc) UnpackShares(data []byte) (*big.Int, error) {
	out, err := quyDoc.abi.Unpack("shares", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a98ef39.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalShares() view returns(uint256)
func (quyDoc *QuyDoc) PackTotalShares() []byte {
	enc, err := quyDoc.abi.Pack("totalShares")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a98ef39.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalShares() view returns(uint256)
func (quyDoc *QuyDoc) TryPackTotalShares() ([]byte, error) {
	return quyDoc.abi.Pack("totalShares")
}

// UnpackTotalShares is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3a98ef39.
//
// Solidity: function totalShares() view returns(uint256)
func (quyDoc *QuyDoc) UnpackTotalShares(data []byte) (*big.Int, error) {
	out, err := quyDoc.abi.Unpack("totalShares", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transfer(address to, uint256 v) returns()
func (quyDoc *QuyDoc) PackTransfer(to common.Address, v *big.Int) []byte {
	enc, err := quyDoc.abi.Pack("transfer", to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transfer(address to, uint256 v) returns()
func (quyDoc *QuyDoc) TryPackTransfer(to common.Address, v *big.Int) ([]byte, error) {
	return quyDoc.abi.Pack("transfer", to, v)
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2e1a7d4d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw(uint256 s) returns()
func (quyDoc *QuyDoc) PackWithdraw(s *big.Int) []byte {
	enc, err := quyDoc.abi.Pack("withdraw", s)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2e1a7d4d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdraw(uint256 s) returns()
func (quyDoc *QuyDoc) TryPackWithdraw(s *big.Int) ([]byte, error) {
	return quyDoc.abi.Pack("withdraw", s)
}
