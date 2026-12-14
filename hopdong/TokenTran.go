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

// TokenTranMetaData contains all meta data concerning the TokenTran contract.
var TokenTranMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"to\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"batchTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "TokenTran",
	Bin: "0x6080604052348015600e575f5ffd5b50335f9081526020819052604090206103e890556101fe8061002f5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c806370a082311461003857806383f12fec14610069575b5f5ffd5b610057610046366004610112565b5f6020819052908152604090205481565b60405190815260200160405180910390f35b61007c61007736600461013f565b61007e565b005b335f908152602081905260409020548282029081111561009c575f5ffd5b335f908152602081905260408120805483900390555b8381101561010b57825f5f8787858181106100cf576100cf6101b4565b90506020020160208101906100e49190610112565b6001600160a01b0316815260208101919091526040015f20805490910190556001016100b2565b5050505050565b5f60208284031215610122575f5ffd5b81356001600160a01b0381168114610138575f5ffd5b9392505050565b5f5f5f60408486031215610151575f5ffd5b833567ffffffffffffffff811115610167575f5ffd5b8401601f81018613610177575f5ffd5b803567ffffffffffffffff81111561018d575f5ffd5b8660208260051b84010111156101a1575f5ffd5b6020918201979096509401359392505050565b634e487b7160e01b5f52603260045260245ffdfea264697066735822122035b6e18f63b581d1687ad8db353bdac47ff4b747d9567c8253960db5d315dcb464736f6c63430009000033",
}

// TokenTran is an auto generated Go binding around an Ethereum contract.
type TokenTran struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TokenTran) GetABI() abi.ABI {
	return c.abi
}

// NewTokenTran creates a new instance of TokenTran.
func NewTokenTran() *TokenTran {
	parsed, err := TokenTranMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TokenTran{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TokenTran) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (tokenTran *TokenTran) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := tokenTran.abi.Pack("balanceOf", arg0)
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
func (tokenTran *TokenTran) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return tokenTran.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (tokenTran *TokenTran) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := tokenTran.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBatchTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x83f12fec.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function batchTransfer(address[] to, uint256 v) returns()
func (tokenTran *TokenTran) PackBatchTransfer(to []common.Address, v *big.Int) []byte {
	enc, err := tokenTran.abi.Pack("batchTransfer", to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBatchTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x83f12fec.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function batchTransfer(address[] to, uint256 v) returns()
func (tokenTran *TokenTran) TryPackBatchTransfer(to []common.Address, v *big.Int) ([]byte, error) {
	return tokenTran.abi.Pack("batchTransfer", to, v)
}
