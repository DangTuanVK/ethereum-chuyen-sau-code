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

// VayNhanhMetaData contains all meta data concerning the VayNhanh contract.
var VayNhanhMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"loan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "VayNhanh",
	Bin: "0x6080604052610126806100115f395ff3fe608060405260043610601e575f3560e01c8063365a5306146028575f5ffd5b36602457005b5f5ffd5b3480156032575f5ffd5b506042603e36600460da565b6044565b005b5f479050336001600160a01b0316635e78bdd5836040518263ffffffff1660e01b81526004015f604051808303818588803b1580156080575f5ffd5b505af11580156091573d5f5f3e3d5ffd5b50505050508047101560d65760405162461bcd60e51b815260206004820152600a6024820152691b9bdd081c995c185a5960b21b604482015260640160405180910390fd5b5050565b5f6020828403121560e9575f5ffd5b503591905056fea2646970667358221220fce37d9f4608b6e8816e0e7b4c195a6308bf6fa55e33a26889962b697beaf13464736f6c63430009000033",
}

// VayNhanh is an auto generated Go binding around an Ethereum contract.
type VayNhanh struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *VayNhanh) GetABI() abi.ABI {
	return c.abi
}

// NewVayNhanh creates a new instance of VayNhanh.
func NewVayNhanh() *VayNhanh {
	parsed, err := VayNhanhMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &VayNhanh{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *VayNhanh) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackLoan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x365a5306.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function loan(uint256 v) returns()
func (vayNhanh *VayNhanh) PackLoan(v *big.Int) []byte {
	enc, err := vayNhanh.abi.Pack("loan", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLoan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x365a5306.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function loan(uint256 v) returns()
func (vayNhanh *VayNhanh) TryPackLoan(v *big.Int) ([]byte, error) {
	return vayNhanh.abi.Pack("loan", v)
}
