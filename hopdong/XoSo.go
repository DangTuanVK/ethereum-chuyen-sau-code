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

// XoSoMetaData contains all meta data concerning the XoSo contract.
var XoSoMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"play\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
	ID:  "XoSo",
	Bin: "0x6080604052610124806100115f395ff3fe608060405260043610601b575f3560e01c806393e84cd914601f575b5f5ffd5b60256027565b005b34670de0b6b3a7640000146039575f5ffd5b600a604460014360ac565b604d91904060d0565b5f0360aa576040515f903390677ce66c50e2840000908381818185875af1925050503d805f81146097576040519150601f19603f3d011682016040523d82523d5f602084013e609c565b606091505b505090508060a8575f5ffd5b505b565b8181038181111560ca57634e487b7160e01b5f52601160045260245ffd5b92915050565b5f8260e957634e487b7160e01b5f52601260045260245ffd5b50069056fea26469706673582212202545771f90e15c524569d072a937daca77d07a5d5f074e06d98f6babebfad7de64736f6c63430009000033",
}

// XoSo is an auto generated Go binding around an Ethereum contract.
type XoSo struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *XoSo) GetABI() abi.ABI {
	return c.abi
}

// NewXoSo creates a new instance of XoSo.
func NewXoSo() *XoSo {
	parsed, err := XoSoMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &XoSo{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *XoSo) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackPlay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x93e84cd9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function play() payable returns()
func (xoSo *XoSo) PackPlay() []byte {
	enc, err := xoSo.abi.Pack("play")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPlay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x93e84cd9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function play() payable returns()
func (xoSo *XoSo) TryPackPlay() ([]byte, error) {
	return xoSo.abi.Pack("play")
}
