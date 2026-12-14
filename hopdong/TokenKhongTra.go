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

// TokenKhongTraMetaData contains all meta data concerning the TokenKhongTra contract.
var TokenKhongTraMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "TokenKhongTra",
	Bin: "0x6080604052348015600e575f5ffd5b5060a480601a5f395ff3fe6080604052348015600e575f5ffd5b50600436106026575f3560e01c8063a9059cbb14602a575b5f5ffd5b60396035366004603b565b5050565b005b5f5f60408385031215604b575f5ffd5b82356001600160a01b03811681146060575f5ffd5b94602093909301359350505056fea264697066735822122067a7202c932256001499eed3736f2716d40c4b6b9defd91459eaa89f8cf1626a64736f6c63430009000033",
}

// TokenKhongTra is an auto generated Go binding around an Ethereum contract.
type TokenKhongTra struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TokenKhongTra) GetABI() abi.ABI {
	return c.abi
}

// NewTokenKhongTra creates a new instance of TokenKhongTra.
func NewTokenKhongTra() *TokenKhongTra {
	parsed, err := TokenKhongTraMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TokenKhongTra{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TokenKhongTra) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transfer(address , uint256 ) returns()
func (tokenKhongTra *TokenKhongTra) PackTransfer(arg0 common.Address, arg1 *big.Int) []byte {
	enc, err := tokenKhongTra.abi.Pack("transfer", arg0, arg1)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transfer(address , uint256 ) returns()
func (tokenKhongTra *TokenKhongTra) TryPackTransfer(arg0 common.Address, arg1 *big.Int) ([]byte, error) {
	return tokenKhongTra.abi.Pack("transfer", arg0, arg1)
}
