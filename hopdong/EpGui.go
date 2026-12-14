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

// EpGuiMetaData contains all meta data concerning the EpGui contract.
var EpGuiMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"to\",\"type\":\"address\"}],\"stateMutability\":\"payable\",\"type\":\"constructor\"}]",
	ID:  "EpGui",
	Bin: "0x608060405260405160563803806056833981016040819052601e91602a565b806001600160a01b0316ff5b5f602082840312156039575f5ffd5b81516001600160a01b0381168114604e575f5ffd5b939250505056fe",
}

// EpGui is an auto generated Go binding around an Ethereum contract.
type EpGui struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *EpGui) GetABI() abi.ABI {
	return c.abi
}

// NewEpGui creates a new instance of EpGui.
func NewEpGui() *EpGui {
	parsed, err := EpGuiMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &EpGui{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *EpGui) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address to) payable returns()
func (epGui *EpGui) PackConstructor(to common.Address) []byte {
	enc, err := epGui.abi.Pack("", to)
	if err != nil {
		panic(err)
	}
	return enc
}
