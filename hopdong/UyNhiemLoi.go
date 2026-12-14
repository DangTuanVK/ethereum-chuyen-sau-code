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

// UyNhiemLoiMetaData contains all meta data concerning the UyNhiemLoi contract.
var UyNhiemLoiMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"i\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[],\"name\":\"admin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"impl\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "UyNhiemLoi",
	Bin: "0x6080604052348015600e575f5ffd5b50604051610168380380610168833981016040819052602b916057565b5f80546001600160a01b039092166001600160a01b031992831617905560018054909116331790556082565b5f602082840312156066575f5ffd5b81516001600160a01b0381168114607b575f5ffd5b9392505050565b60da8061008e5f395ff3fe6080604052600436106025575f3560e01c80638abf607714604f578063f851a440146087575b5f80546001600160a01b031690369080375f5f365f845af43d5f5f3e808015604b573d5ff35b3d5ffd5b3480156059575f5ffd5b505f54606b906001600160a01b031681565b6040516001600160a01b03909116815260200160405180910390f35b3480156091575f5ffd5b50600154606b906001600160a01b03168156fea26469706673582212202a0494b5533d63a6f27d994e9f5f5f53eb6c839e0cc047d081153d874ccf730c64736f6c63430009000033",
}

// UyNhiemLoi is an auto generated Go binding around an Ethereum contract.
type UyNhiemLoi struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *UyNhiemLoi) GetABI() abi.ABI {
	return c.abi
}

// NewUyNhiemLoi creates a new instance of UyNhiemLoi.
func NewUyNhiemLoi() *UyNhiemLoi {
	parsed, err := UyNhiemLoiMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &UyNhiemLoi{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *UyNhiemLoi) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address i) returns()
func (uyNhiemLoi *UyNhiemLoi) PackConstructor(i common.Address) []byte {
	enc, err := uyNhiemLoi.abi.Pack("", i)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAdmin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf851a440.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function admin() view returns(address)
func (uyNhiemLoi *UyNhiemLoi) PackAdmin() []byte {
	enc, err := uyNhiemLoi.abi.Pack("admin")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAdmin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf851a440.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function admin() view returns(address)
func (uyNhiemLoi *UyNhiemLoi) TryPackAdmin() ([]byte, error) {
	return uyNhiemLoi.abi.Pack("admin")
}

// UnpackAdmin is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (uyNhiemLoi *UyNhiemLoi) UnpackAdmin(data []byte) (common.Address, error) {
	out, err := uyNhiemLoi.abi.Unpack("admin", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackImpl is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8abf6077.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function impl() view returns(address)
func (uyNhiemLoi *UyNhiemLoi) PackImpl() []byte {
	enc, err := uyNhiemLoi.abi.Pack("impl")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackImpl is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8abf6077.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function impl() view returns(address)
func (uyNhiemLoi *UyNhiemLoi) TryPackImpl() ([]byte, error) {
	return uyNhiemLoi.abi.Pack("impl")
}

// UnpackImpl is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8abf6077.
//
// Solidity: function impl() view returns(address)
func (uyNhiemLoi *UyNhiemLoi) UnpackImpl(data []byte) (common.Address, error) {
	out, err := uyNhiemLoi.abi.Unpack("impl", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}
