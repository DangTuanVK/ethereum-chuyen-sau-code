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

// CuoiMetaData contains all meta data concerning the Cuoi contract.
var CuoiMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"path\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "Cuoi",
	Bin: "0x6080604052348015600e575f5ffd5b5061019f8061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610029575f3560e01c80633dc063561461002d575b5f5ffd5b61003561004b565b60405161004291906100c5565b60405180910390f35b6060610055610079565b6040516020016100659190610111565b604051602081830303815290604052905090565b6060610083610093565b6040516020016100659190610133565b60606100b5604080518082019091526003815262476f6360e81b602082015290565b604051602001610065919061014e565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b5f81518060208401855e5f93019283525090919050565b66021bab7b4901f160cd1b81525f61012c60078301846100fa565b9392505050565b660283430b4901f160cd1b81525f61012c60078301846100fa565b6602a3930b4901f160cd1b81525f61012c60078301846100fa56fea2646970667358221220c7d994893aaa32d292e3b734c13b475f716b192c6d7addea31d556c0b10ad8c964736f6c63430009000033",
}

// Cuoi is an auto generated Go binding around an Ethereum contract.
type Cuoi struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *Cuoi) GetABI() abi.ABI {
	return c.abi
}

// NewCuoi creates a new instance of Cuoi.
func NewCuoi() *Cuoi {
	parsed, err := CuoiMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &Cuoi{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *Cuoi) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackPath is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3dc06356.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function path() pure returns(string)
func (cuoi *Cuoi) PackPath() []byte {
	enc, err := cuoi.abi.Pack("path")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPath is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3dc06356.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function path() pure returns(string)
func (cuoi *Cuoi) TryPackPath() ([]byte, error) {
	return cuoi.abi.Pack("path")
}

// UnpackPath is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3dc06356.
//
// Solidity: function path() pure returns(string)
func (cuoi *Cuoi) UnpackPath(data []byte) (string, error) {
	out, err := cuoi.abi.Unpack("path", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}
