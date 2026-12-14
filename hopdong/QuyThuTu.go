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

// QuyThuTuMetaData contains all meta data concerning the QuyThuTu contract.
var QuyThuTuMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"SendFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"total\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "QuyThuTu",
	Bin: "0x6080604052348015600e575f5ffd5b506102288061001c5f395ff3fe60806040526004361061003e575f3560e01c80632ddbd13a146100425780633ccfd60b1461006957806370a082311461007f578063d0e30db0146100aa575b5f5ffd5b34801561004d575f5ffd5b5061005760015481565b60405190815260200160405180910390f35b348015610074575f5ffd5b5061007d6100b2565b005b34801561008a575f5ffd5b50610057610099366004610185565b5f6020819052908152604090205481565b61007d610148565b335f90815260208190526040812080549082905560018054919283926100d99084906101c6565b90915550506040515f90339083908381818185875af1925050503d805f811461011d576040519150601f19603f3d011682016040523d82523d5f602084013e610122565b606091505b5050905080610144576040516381063e5160e01b815260040160405180910390fd5b5050565b335f90815260208190526040812080543492906101669084906101df565b925050819055503460015f82825461017e91906101df565b9091555050565b5f60208284031215610195575f5ffd5b81356001600160a01b03811681146101ab575f5ffd5b9392505050565b634e487b7160e01b5f52601160045260245ffd5b818103818111156101d9576101d96101b2565b92915050565b808201808211156101d9576101d96101b256fea26469706673582212201153afe5d805464398e2008989be04fd151fd260fe351acee5f1d1191381fdae64736f6c63430009000033",
}

// QuyThuTu is an auto generated Go binding around an Ethereum contract.
type QuyThuTu struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *QuyThuTu) GetABI() abi.ABI {
	return c.abi
}

// NewQuyThuTu creates a new instance of QuyThuTu.
func NewQuyThuTu() *QuyThuTu {
	parsed, err := QuyThuTuMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &QuyThuTu{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *QuyThuTu) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyThuTu *QuyThuTu) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := quyThuTu.abi.Pack("balanceOf", arg0)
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
func (quyThuTu *QuyThuTu) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return quyThuTu.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (quyThuTu *QuyThuTu) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := quyThuTu.abi.Unpack("balanceOf", data)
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
func (quyThuTu *QuyThuTu) PackDeposit() []byte {
	enc, err := quyThuTu.abi.Pack("deposit")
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
func (quyThuTu *QuyThuTu) TryPackDeposit() ([]byte, error) {
	return quyThuTu.abi.Pack("deposit")
}

// PackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function total() view returns(uint256)
func (quyThuTu *QuyThuTu) PackTotal() []byte {
	enc, err := quyThuTu.abi.Pack("total")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function total() view returns(uint256)
func (quyThuTu *QuyThuTu) TryPackTotal() ([]byte, error) {
	return quyThuTu.abi.Pack("total")
}

// UnpackTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2ddbd13a.
//
// Solidity: function total() view returns(uint256)
func (quyThuTu *QuyThuTu) UnpackTotal(data []byte) (*big.Int, error) {
	out, err := quyThuTu.abi.Unpack("total", data)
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
func (quyThuTu *QuyThuTu) PackWithdraw() []byte {
	enc, err := quyThuTu.abi.Pack("withdraw")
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
func (quyThuTu *QuyThuTu) TryPackWithdraw() ([]byte, error) {
	return quyThuTu.abi.Pack("withdraw")
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (quyThuTu *QuyThuTu) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], quyThuTu.abi.Errors["SendFailed"].ID.Bytes()[:4]) {
		return quyThuTu.UnpackSendFailedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// QuyThuTuSendFailed represents a SendFailed error raised by the QuyThuTu contract.
type QuyThuTuSendFailed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error SendFailed()
func QuyThuTuSendFailedErrorID() common.Hash {
	return common.HexToHash("0x81063e51806c3994c498b39c9d9f4124c2e61b7cd154bc84f959aea44d44ce4f")
}

// UnpackSendFailedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error SendFailed()
func (quyThuTu *QuyThuTu) UnpackSendFailedError(raw []byte) (*QuyThuTuSendFailed, error) {
	out := new(QuyThuTuSendFailed)
	if err := quyThuTu.abi.UnpackIntoInterface(out, "SendFailed", raw); err != nil {
		return nil, err
	}
	return out, nil
}
