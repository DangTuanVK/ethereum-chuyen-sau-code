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

// TokenTraFalseMetaData contains all meta data concerning the TokenTraFalse contract.
var TokenTraFalseMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "TokenTraFalse",
	Bin: "0x6080604052348015600e575f5ffd5b5060b980601a5f395ff3fe6080604052348015600e575f5ffd5b50600436106026575f3560e01c8063a9059cbb14602a575b5f5ffd5b603c60353660046050565b5f92915050565b604051901515815260200160405180910390f35b5f5f604083850312156060575f5ffd5b82356001600160a01b03811681146075575f5ffd5b94602093909301359350505056fea2646970667358221220b6943be7c82818fc74341e45638799118581f0b4f26d7e01b5c75b8704ac10ce64736f6c63430009000033",
}

// TokenTraFalse is an auto generated Go binding around an Ethereum contract.
type TokenTraFalse struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TokenTraFalse) GetABI() abi.ABI {
	return c.abi
}

// NewTokenTraFalse creates a new instance of TokenTraFalse.
func NewTokenTraFalse() *TokenTraFalse {
	parsed, err := TokenTraFalseMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TokenTraFalse{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TokenTraFalse) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transfer(address , uint256 ) pure returns(bool)
func (tokenTraFalse *TokenTraFalse) PackTransfer(arg0 common.Address, arg1 *big.Int) []byte {
	enc, err := tokenTraFalse.abi.Pack("transfer", arg0, arg1)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transfer(address , uint256 ) pure returns(bool)
func (tokenTraFalse *TokenTraFalse) TryPackTransfer(arg0 common.Address, arg1 *big.Int) ([]byte, error) {
	return tokenTraFalse.abi.Pack("transfer", arg0, arg1)
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address , uint256 ) pure returns(bool)
func (tokenTraFalse *TokenTraFalse) UnpackTransfer(data []byte) (bool, error) {
	out, err := tokenTraFalse.abi.Unpack("transfer", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}
