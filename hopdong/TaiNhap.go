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

// TaiNhapMetaData contains all meta data concerning the TaiNhap contract.
var TaiNhapMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIQuy\",\"name\":\"q\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"n\",\"type\":\"uint256\"}],\"name\":\"attack\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "TaiNhap",
	Bin: "0x60a0604052348015600e575f5ffd5b506040516102a13803806102a1833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b60805161021761008a5f395f818160410152818160ca015261013a01526102175ff3fe608060405260043610610020575f3560e01c806364dd891a146100b4575f5ffd5b366100b0575f54156100ae575f8054908061003a836101a9565b91905055507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316633ccfd60b6040518163ffffffff1660e01b81526004015f604051808303815f87803b158015610097575f5ffd5b505af11580156100a9573d5f5f3e3d5ffd5b505050505b005b5f5ffd5b6100ae6100c23660046101ca565b805f819055507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663d0e30db0346040518263ffffffff1660e01b81526004015f604051808303818588803b158015610121575f5ffd5b505af1158015610133573d5f5f3e3d5ffd5b50505050507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316633ccfd60b6040518163ffffffff1660e01b81526004015f604051808303815f87803b158015610190575f5ffd5b505af11580156101a2573d5f5f3e3d5ffd5b5050505050565b5f816101c357634e487b7160e01b5f52601160045260245ffd5b505f190190565b5f602082840312156101da575f5ffd5b503591905056fea2646970667358221220930e9e02eba34462fdc311c032855dc3cc38ba64a04fc10c02f65c1a7a45609964736f6c63430009000033",
}

// TaiNhap is an auto generated Go binding around an Ethereum contract.
type TaiNhap struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TaiNhap) GetABI() abi.ABI {
	return c.abi
}

// NewTaiNhap creates a new instance of TaiNhap.
func NewTaiNhap() *TaiNhap {
	parsed, err := TaiNhapMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TaiNhap{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TaiNhap) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address q) returns()
func (taiNhap *TaiNhap) PackConstructor(q common.Address) []byte {
	enc, err := taiNhap.abi.Pack("", q)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAttack is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x64dd891a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function attack(uint256 n) payable returns()
func (taiNhap *TaiNhap) PackAttack(n *big.Int) []byte {
	enc, err := taiNhap.abi.Pack("attack", n)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAttack is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x64dd891a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function attack(uint256 n) payable returns()
func (taiNhap *TaiNhap) TryPackAttack(n *big.Int) ([]byte, error) {
	return taiNhap.abi.Pack("attack", n)
}
