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

// ChoVayMetaData contains all meta data concerning the ChoVay contract.
var ChoVayMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractITok\",\"name\":\"t\",\"type\":\"address\"},{\"internalType\":\"contractISan\",\"name\":\"s\",\"type\":\"address\"}],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"borrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"collateral\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"debt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"a\",\"type\":\"address\"}],\"name\":\"limit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "ChoVay",
	Bin: "0x60c06040526040516104fa3803806104fa833981016040819052602091604c565b6001600160a01b039182166080521660a052607f565b6001600160a01b03811681146049575f5ffd5b50565b5f5f60408385031215605c575f5ffd5b82516065816036565b60208401519092506074816036565b809150509250929050565b60805160a05161045a6100a05f395f61027601525f610129015261045a5ff3fe608060405234801561000f575f5ffd5b5060043610610055575f3560e01c80639b6c56ec14610059578063a5fdc5de1461008a578063b6b55f25146100a9578063c5ebeaec146100be578063d8797262146100d1575b5f5ffd5b61007861006736600461033c565b60016020525f908152604090205481565b60405190815260200160405180910390f35b61007861009836600461033c565b5f6020819052908152604090205481565b6100bc6100b7366004610369565b6100e4565b005b6100bc6100cc366004610369565b6101a6565b6100786100df36600461033c565b610271565b335f9081526020819052604081208054839290610102908490610394565b90915550506040516323b872dd60e01b8152336004820152306024820152604481018290527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906323b872dd906064016020604051808303815f875af1158015610177573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061019b91906103ad565b6101a3575f5ffd5b50565b335f90815260016020526040812080548392906101c4908490610394565b909155506101d3905033610271565b335f90815260016020526040902054111561021c5760405162461bcd60e51b81526020600482015260056024820152641b1a5b5a5d60da1b604482015260640160405180910390fd5b6040515f90339083908381818185875af1925050503d805f811461025b576040519150601f19603f3d011682016040523d82523d5f602084013e610260565b606091505b505090508061026d575f5ffd5b5050565b5f5f5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166375172a8b6040518163ffffffff1660e01b81526004016040805180830381865afa1580156102cf573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102f391906103cc565b6001600160a01b0386165f90815260208190526040902054919350915060029082906103209085906103ee565b61032a9190610405565b6103349190610405565b949350505050565b5f6020828403121561034c575f5ffd5b81356001600160a01b0381168114610362575f5ffd5b9392505050565b5f60208284031215610379575f5ffd5b5035919050565b634e487b7160e01b5f52601160045260245ffd5b808201808211156103a7576103a7610380565b92915050565b5f602082840312156103bd575f5ffd5b81518015158114610362575f5ffd5b5f5f604083850312156103dd575f5ffd5b505080516020909101519092909150565b80820281158282048414176103a7576103a7610380565b5f8261041f57634e487b7160e01b5f52601260045260245ffd5b50049056fea264697066735822122063259bc2663b4b36de5b5bd560930a82b53ca9c95321d8669d09b864a769e4be64736f6c63430009000033",
}

// ChoVay is an auto generated Go binding around an Ethereum contract.
type ChoVay struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ChoVay) GetABI() abi.ABI {
	return c.abi
}

// NewChoVay creates a new instance of ChoVay.
func NewChoVay() *ChoVay {
	parsed, err := ChoVayMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ChoVay{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ChoVay) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address t, address s) payable returns()
func (choVay *ChoVay) PackConstructor(t common.Address, s common.Address) []byte {
	enc, err := choVay.abi.Pack("", t, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBorrow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc5ebeaec.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function borrow(uint256 v) returns()
func (choVay *ChoVay) PackBorrow(v *big.Int) []byte {
	enc, err := choVay.abi.Pack("borrow", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBorrow is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc5ebeaec.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function borrow(uint256 v) returns()
func (choVay *ChoVay) TryPackBorrow(v *big.Int) ([]byte, error) {
	return choVay.abi.Pack("borrow", v)
}

// PackCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa5fdc5de.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function collateral(address ) view returns(uint256)
func (choVay *ChoVay) PackCollateral(arg0 common.Address) []byte {
	enc, err := choVay.abi.Pack("collateral", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa5fdc5de.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function collateral(address ) view returns(uint256)
func (choVay *ChoVay) TryPackCollateral(arg0 common.Address) ([]byte, error) {
	return choVay.abi.Pack("collateral", arg0)
}

// UnpackCollateral is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa5fdc5de.
//
// Solidity: function collateral(address ) view returns(uint256)
func (choVay *ChoVay) UnpackCollateral(data []byte) (*big.Int, error) {
	out, err := choVay.abi.Unpack("collateral", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9b6c56ec.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function debt(address ) view returns(uint256)
func (choVay *ChoVay) PackDebt(arg0 common.Address) []byte {
	enc, err := choVay.abi.Pack("debt", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9b6c56ec.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function debt(address ) view returns(uint256)
func (choVay *ChoVay) TryPackDebt(arg0 common.Address) ([]byte, error) {
	return choVay.abi.Pack("debt", arg0)
}

// UnpackDebt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x9b6c56ec.
//
// Solidity: function debt(address ) view returns(uint256)
func (choVay *ChoVay) UnpackDebt(data []byte) (*big.Int, error) {
	out, err := choVay.abi.Unpack("debt", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6b55f25.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit(uint256 v) returns()
func (choVay *ChoVay) PackDeposit(v *big.Int) []byte {
	enc, err := choVay.abi.Pack("deposit", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6b55f25.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit(uint256 v) returns()
func (choVay *ChoVay) TryPackDeposit(v *big.Int) ([]byte, error) {
	return choVay.abi.Pack("deposit", v)
}

// PackLimit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8797262.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function limit(address a) view returns(uint256)
func (choVay *ChoVay) PackLimit(a common.Address) []byte {
	enc, err := choVay.abi.Pack("limit", a)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLimit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8797262.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function limit(address a) view returns(uint256)
func (choVay *ChoVay) TryPackLimit(a common.Address) ([]byte, error) {
	return choVay.abi.Pack("limit", a)
}

// UnpackLimit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd8797262.
//
// Solidity: function limit(address a) view returns(uint256)
func (choVay *ChoVay) UnpackLimit(data []byte) (*big.Int, error) {
	out, err := choVay.abi.Unpack("limit", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
