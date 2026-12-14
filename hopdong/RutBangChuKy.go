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

// RutBangChuKyMetaData contains all meta data concerning the RutBangChuKy contract.
var RutBangChuKyMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"withdrawFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "RutBangChuKy",
	Bin: "0x6080604052348015600e575f5ffd5b506103528061001c5f395ff3fe608060405260043610610033575f3560e01c806370a08231146100375780638f210a5b14610074578063d0e30db014610095575b5f5ffd5b348015610042575f5ffd5b5061006261005136600461025a565b5f6020819052908152604090205481565b60405190815260200160405180910390f35b34801561007f575f5ffd5b5061009361008e36600461027a565b61009d565b005b61009361021a565b604080516001600160a01b038089166020830152871691810191909152606081018590525f9060800160408051601f1981840301815282825280516020918201205f845290830180835281905260ff871691830191909152606082018590526080820184905291506001600160a01b0388169060019060a0016020604051602081039080840390855afa158015610136573d5f5f3e3d5ffd5b505050602060405103516001600160a01b03161461018a5760405162461bcd60e51b815260206004820152600d60248201526c626164207369676e617475726560981b604482015260640160405180910390fd5b6001600160a01b0387165f90815260208190526040812080548792906101b19084906102f0565b90915550506040515f906001600160a01b0388169087908381818185875af1925050503d805f81146101fe576040519150601f19603f3d011682016040523d82523d5f602084013e610203565b606091505b5050905080610210575f5ffd5b5050505050505050565b335f9081526020819052604081208054349290610238908490610309565b9091555050565b80356001600160a01b0381168114610255575f5ffd5b919050565b5f6020828403121561026a575f5ffd5b6102738261023f565b9392505050565b5f5f5f5f5f5f60c0878903121561028f575f5ffd5b6102988761023f565b95506102a66020880161023f565b945060408701359350606087013560ff811681146102c2575f5ffd5b9598949750929560808101359460a0909101359350915050565b634e487b7160e01b5f52601160045260245ffd5b81810381811115610303576103036102dc565b92915050565b80820180821115610303576103036102dc56fea2646970667358221220d78bde40175fea266035dded190c719c34915b24ba6085a7381453387ef2c70864736f6c63430009000033",
}

// RutBangChuKy is an auto generated Go binding around an Ethereum contract.
type RutBangChuKy struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RutBangChuKy) GetABI() abi.ABI {
	return c.abi
}

// NewRutBangChuKy creates a new instance of RutBangChuKy.
func NewRutBangChuKy() *RutBangChuKy {
	parsed, err := RutBangChuKyMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RutBangChuKy{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RutBangChuKy) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (rutBangChuKy *RutBangChuKy) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := rutBangChuKy.abi.Pack("balanceOf", arg0)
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
func (rutBangChuKy *RutBangChuKy) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return rutBangChuKy.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (rutBangChuKy *RutBangChuKy) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := rutBangChuKy.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns()
func (rutBangChuKy *RutBangChuKy) PackDeposit() []byte {
	enc, err := rutBangChuKy.abi.Pack("deposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit() payable returns()
func (rutBangChuKy *RutBangChuKy) TryPackDeposit() ([]byte, error) {
	return rutBangChuKy.abi.Pack("deposit")
}

// PackWithdrawFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f210a5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawFor(address owner, address to, uint256 value, uint8 v, bytes32 r, bytes32 s) returns()
func (rutBangChuKy *RutBangChuKy) PackWithdrawFor(owner common.Address, to common.Address, value *big.Int, v uint8, r [32]byte, s [32]byte) []byte {
	enc, err := rutBangChuKy.abi.Pack("withdrawFor", owner, to, value, v, r, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawFor is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8f210a5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawFor(address owner, address to, uint256 value, uint8 v, bytes32 r, bytes32 s) returns()
func (rutBangChuKy *RutBangChuKy) TryPackWithdrawFor(owner common.Address, to common.Address, value *big.Int, v uint8, r [32]byte, s [32]byte) ([]byte, error) {
	return rutBangChuKy.abi.Pack("withdrawFor", owner, to, value, v, r, s)
}
