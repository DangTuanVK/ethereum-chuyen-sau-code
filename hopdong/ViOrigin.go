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

// ViOriginMetaData contains all meta data concerning the ViOrigin contract.
var ViOriginMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"pay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "ViOrigin",
	Bin: "0x60806040525f80546001600160a01b03191633179055348015601f575f5ffd5b506101a58061002d5f395ff3fe60806040526004361061002b575f3560e01c80638da5cb5b14610036578063c407687614610070575f5ffd5b3661003257005b5f5ffd5b348015610041575f5ffd5b505f54610054906001600160a01b031681565b6040516001600160a01b03909116815260200160405180910390f35b34801561007b575f5ffd5b5061008f61008a36600461013a565b610091565b005b5f546001600160a01b031632146100da5760405162461bcd60e51b81526020600482015260096024820152683737ba1037bbb732b960b91b604482015260640160405180910390fd5b5f826001600160a01b0316826040515f6040518083038185875af1925050503d805f8114610123576040519150601f19603f3d011682016040523d82523d5f602084013e610128565b606091505b5050905080610135575f5ffd5b505050565b5f5f6040838503121561014b575f5ffd5b82356001600160a01b0381168114610161575f5ffd5b94602093909301359350505056fea26469706673582212201ec26a01fb97b9e90abc97c21867148b0f4b30cab4575e0ebefe83bfdd35326f64736f6c63430009000033",
}

// ViOrigin is an auto generated Go binding around an Ethereum contract.
type ViOrigin struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ViOrigin) GetABI() abi.ABI {
	return c.abi
}

// NewViOrigin creates a new instance of ViOrigin.
func NewViOrigin() *ViOrigin {
	parsed, err := ViOriginMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ViOrigin{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ViOrigin) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (viOrigin *ViOrigin) PackOwner() []byte {
	enc, err := viOrigin.abi.Pack("owner")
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
func (viOrigin *ViOrigin) TryPackOwner() ([]byte, error) {
	return viOrigin.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (viOrigin *ViOrigin) UnpackOwner(data []byte) (common.Address, error) {
	out, err := viOrigin.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackPay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4076876.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pay(address to, uint256 v) returns()
func (viOrigin *ViOrigin) PackPay(to common.Address, v *big.Int) []byte {
	enc, err := viOrigin.abi.Pack("pay", to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc4076876.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function pay(address to, uint256 v) returns()
func (viOrigin *ViOrigin) TryPackPay(to common.Address, v *big.Int) ([]byte, error) {
	return viOrigin.abi.Pack("pay", to, v)
}
