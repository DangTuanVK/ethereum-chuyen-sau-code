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

// TroChoiMetaData contains all meta data concerning the TroChoi contract.
var TroChoiMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"play\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"winner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "TroChoi",
	Bin: "0x6080604052348015600e575f5ffd5b506101838061001c5f395ff3fe608060405260043610610033575f3560e01c80634e71d92d1461003757806393e84cd91461004d578063dfbf53ae14610055575b5f5ffd5b348015610042575f5ffd5b5061004b61008f565b005b61004b610103565b348015610060575f5ffd5b505f54610073906001600160a01b031681565b6040516001600160a01b03909116815260200160405180910390f35b5f546001600160a01b031633146100a4575f5ffd5b5f80546040516001600160a01b039091169047908381818185875af1925050503d805f81146100ee576040519150601f19603f3d011682016040523d82523d5f602084013e6100f3565b606091505b5050905080610100575f5ffd5b50565b34670de0b6b3a76400001480156101225750676124fee993bc00004711155b61012a575f5ffd5b47676124fee993bc00000361014b575f80546001600160a01b031916331790555b56fea264697066735822122070ae8d5a199d2a436a47b767fe7ef2c8923d575ec8f5697623bbf99e8d1f293864736f6c63430009000033",
}

// TroChoi is an auto generated Go binding around an Ethereum contract.
type TroChoi struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TroChoi) GetABI() abi.ABI {
	return c.abi
}

// NewTroChoi creates a new instance of TroChoi.
func NewTroChoi() *TroChoi {
	parsed, err := TroChoiMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TroChoi{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TroChoi) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e71d92d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim() returns()
func (troChoi *TroChoi) PackClaim() []byte {
	enc, err := troChoi.abi.Pack("claim")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e71d92d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claim() returns()
func (troChoi *TroChoi) TryPackClaim() ([]byte, error) {
	return troChoi.abi.Pack("claim")
}

// PackPlay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x93e84cd9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function play() payable returns()
func (troChoi *TroChoi) PackPlay() []byte {
	enc, err := troChoi.abi.Pack("play")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPlay is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x93e84cd9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function play() payable returns()
func (troChoi *TroChoi) TryPackPlay() ([]byte, error) {
	return troChoi.abi.Pack("play")
}

// PackWinner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdfbf53ae.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function winner() view returns(address)
func (troChoi *TroChoi) PackWinner() []byte {
	enc, err := troChoi.abi.Pack("winner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWinner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdfbf53ae.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function winner() view returns(address)
func (troChoi *TroChoi) TryPackWinner() ([]byte, error) {
	return troChoi.abi.Pack("winner")
}

// UnpackWinner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdfbf53ae.
//
// Solidity: function winner() view returns(address)
func (troChoi *TroChoi) UnpackWinner(data []byte) (common.Address, error) {
	out, err := troChoi.abi.Unpack("winner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}
