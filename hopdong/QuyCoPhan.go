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

// QuyCoPhanMetaData contains all meta data concerning the QuyCoPhan contract.
var QuyCoPhanMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"s\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"shares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "QuyCoPhan",
	Bin: "0x60a0604052348015600e575f5ffd5b50604051610400380380610400833981016040819052602b916032565b6080526048565b5f602082840312156041575f5ffd5b5051919050565b60805161038d6100735f395f818160d70152818160ff015281816101e10152610218015261038d5ff3fe608060405260043610610041575f3560e01c80633a98ef391461004c5780633ccfd60b14610073578063ce7c2ac214610089578063d0e30db0146100b4575f5ffd5b3661004857005b5f5ffd5b348015610057575f5ffd5b5061006160015481565b60405190815260200160405180910390f35b34801561007e575f5ffd5b506100876100bc565b005b348015610094575f5ffd5b506100616100a33660046102b4565b5f6020819052908152604090205481565b6100616101d0565b335f908152602081905260408120546001549091906100fc907f0000000000000000000000000000000000000000000000000000000000000000906102f5565b5f7f000000000000000000000000000000000000000000000000000000000000000011610129575f61012c565b60015b6101399060ff16476102f5565b610143908461030e565b61014d9190610325565b335f908152602081905260408120819055600180549293508492909190610175908490610344565b90915550506040515f90339083908381818185875af1925050503d805f81146101b9576040519150601f19603f3d011682016040523d82523d5f602084013e6101be565b606091505b50509050806101cb575f5ffd5b505050565b5f806101dc3447610344565b90505f7f000000000000000000000000000000000000000000000000000000000000000060015461020d91906102f5565b9050801561026b575f7f000000000000000000000000000000000000000000000000000000000000000011610242575f610245565b60015b6102529060ff16836102f5565b61025c823461030e565b6102669190610325565b61026d565b345b335f908152602081905260408120805492955085929091906102909084906102f5565b925050819055508260015f8282546102a891906102f5565b92505081905550505090565b5f602082840312156102c4575f5ffd5b81356001600160a01b03811681146102da575f5ffd5b9392505050565b634e487b7160e01b5f52601160045260245ffd5b80820180821115610308576103086102e1565b92915050565b8082028115828204841417610308576103086102e1565b5f8261033f57634e487b7160e01b5f52601260045260245ffd5b500490565b81810381811115610308576103086102e156fea2646970667358221220bcdc99085d870db46bec54ebf25619be50ee8cb3f63dc7781165e75590c3e6ad64736f6c63430009000033",
}

// QuyCoPhan is an auto generated Go binding around an Ethereum contract.
type QuyCoPhan struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *QuyCoPhan) GetABI() abi.ABI {
	return c.abi
}

// NewQuyCoPhan creates a new instance of QuyCoPhan.
func NewQuyCoPhan() *QuyCoPhan {
	parsed, err := QuyCoPhanMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &QuyCoPhan{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *QuyCoPhan) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(uint256 v) returns()
func (quyCoPhan *QuyCoPhan) PackConstructor(v *big.Int) []byte {
	enc, err := quyCoPhan.abi.Pack("", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns(uint256 s)
func (quyCoPhan *QuyCoPhan) PackDeposit() []byte {
	enc, err := quyCoPhan.abi.Pack("deposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit() payable returns(uint256 s)
func (quyCoPhan *QuyCoPhan) TryPackDeposit() ([]byte, error) {
	return quyCoPhan.abi.Pack("deposit")
}

// UnpackDeposit is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd0e30db0.
//
// Solidity: function deposit() payable returns(uint256 s)
func (quyCoPhan *QuyCoPhan) UnpackDeposit(data []byte) (*big.Int, error) {
	out, err := quyCoPhan.abi.Unpack("deposit", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xce7c2ac2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function shares(address ) view returns(uint256)
func (quyCoPhan *QuyCoPhan) PackShares(arg0 common.Address) []byte {
	enc, err := quyCoPhan.abi.Pack("shares", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xce7c2ac2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function shares(address ) view returns(uint256)
func (quyCoPhan *QuyCoPhan) TryPackShares(arg0 common.Address) ([]byte, error) {
	return quyCoPhan.abi.Pack("shares", arg0)
}

// UnpackShares is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xce7c2ac2.
//
// Solidity: function shares(address ) view returns(uint256)
func (quyCoPhan *QuyCoPhan) UnpackShares(data []byte) (*big.Int, error) {
	out, err := quyCoPhan.abi.Unpack("shares", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotalShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a98ef39.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function totalShares() view returns(uint256)
func (quyCoPhan *QuyCoPhan) PackTotalShares() []byte {
	enc, err := quyCoPhan.abi.Pack("totalShares")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotalShares is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a98ef39.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function totalShares() view returns(uint256)
func (quyCoPhan *QuyCoPhan) TryPackTotalShares() ([]byte, error) {
	return quyCoPhan.abi.Pack("totalShares")
}

// UnpackTotalShares is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3a98ef39.
//
// Solidity: function totalShares() view returns(uint256)
func (quyCoPhan *QuyCoPhan) UnpackTotalShares(data []byte) (*big.Int, error) {
	out, err := quyCoPhan.abi.Unpack("totalShares", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw() returns()
func (quyCoPhan *QuyCoPhan) PackWithdraw() []byte {
	enc, err := quyCoPhan.abi.Pack("withdraw")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdraw() returns()
func (quyCoPhan *QuyCoPhan) TryPackWithdraw() ([]byte, error) {
	return quyCoPhan.abi.Pack("withdraw")
}
