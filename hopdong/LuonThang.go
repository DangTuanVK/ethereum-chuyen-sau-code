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

// LuonThangMetaData contains all meta data concerning the LuonThang contract.
var LuonThangMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractXoSo\",\"name\":\"x\",\"type\":\"address\"}],\"name\":\"play\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "LuonThang",
	Bin: "0x6080604052348015600e575f5ffd5b506101e38061001c5f395ff3fe608060405260043610610020575f3560e01c8063e492814f1461002b575f5ffd5b3661002757005b5f5ffd5b61003e61003936600461013c565b610040565b005b600a61004d600143610169565b61005891904061018e565b156100975760405162461bcd60e51b815260040161008e906020808252600490820152631dd85a5d60e21b604082015260600190565b60405180910390fd5b806001600160a01b03166393e84cd9346040518263ffffffff1660e01b81526004015f604051808303818588803b1580156100d0575f5ffd5b505af11580156100e2573d5f5f3e3d5ffd5b50506040515f93503392504791508381818185875af1925050503d805f8114610126576040519150601f19603f3d011682016040523d82523d5f602084013e61012b565b606091505b5050905080610138575f5ffd5b5050565b5f6020828403121561014c575f5ffd5b81356001600160a01b0381168114610162575f5ffd5b9392505050565b8181038181111561018857634e487b7160e01b5f52601160045260245ffd5b92915050565b5f826101a857634e487b7160e01b5f52601260045260245ffd5b50069056fea26469706673582212209811ec3b1481dee9a51271871494b333d083b6bf563e86ce1859d27085250b2064736f6c63430009000033",
}

// LuonThang is an auto generated Go binding around an Ethereum contract.
type LuonThang struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *LuonThang) GetABI() abi.ABI {
	return c.abi
}

// NewLuonThang creates a new instance of LuonThang.
func NewLuonThang() *LuonThang {
	parsed, err := LuonThangMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &LuonThang{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *LuonThang) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackPlay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe492814f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function play(address x) payable returns()
func (luonThang *LuonThang) PackPlay(x common.Address) []byte {
	enc, err := luonThang.abi.Pack("play", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPlay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe492814f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function play(address x) payable returns()
func (luonThang *LuonThang) TryPackPlay(x common.Address) ([]byte, error) {
	return luonThang.abi.Pack("play", x)
}
