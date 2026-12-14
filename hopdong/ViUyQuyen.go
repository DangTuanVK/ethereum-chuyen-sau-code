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

// ViUyQuyenMetaData contains all meta data concerning the ViUyQuyen contract.
var ViUyQuyenMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"o\",\"type\":\"address\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"addresspayable\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"d\",\"type\":\"bytes\"}],\"name\":\"run\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "ViUyQuyen",
	Bin: "0x6080604052348015600e575f5ffd5b506102ab8061001c5f395ff3fe608060405260043610610036575f3560e01c806319ab453c146100415780637ceba018146100625780638da5cb5b14610081575f5ffd5b3661003d57005b5f5ffd5b34801561004c575f5ffd5b5061006061005b3660046101bf565b6100bb565b005b34801561006d575f5ffd5b5061006061007c3660046101e1565b6100f0565b34801561008c575f5ffd5b505f5461009f906001600160a01b031681565b6040516001600160a01b03909116815260200160405180910390f35b5f546001600160a01b0316156100cf575f5ffd5b5f80546001600160a01b0319166001600160a01b0392909216919091179055565b5f546001600160a01b031633146101395760405162461bcd60e51b81526020600482015260096024820152683737ba1037bbb732b960b91b604482015260640160405180910390fd5b5f846001600160a01b0316848484604051610155929190610266565b5f6040518083038185875af1925050503d805f811461018f576040519150601f19603f3d011682016040523d82523d5f602084013e610194565b606091505b50509050806101a1575f5ffd5b5050505050565b6001600160a01b03811681146101bc575f5ffd5b50565b5f602082840312156101cf575f5ffd5b81356101da816101a8565b9392505050565b5f5f5f5f606085870312156101f4575f5ffd5b84356101ff816101a8565b935060208501359250604085013567ffffffffffffffff811115610221575f5ffd5b8501601f81018713610231575f5ffd5b803567ffffffffffffffff811115610247575f5ffd5b876020828401011115610258575f5ffd5b949793965060200194505050565b818382375f910190815291905056fea2646970667358221220ea4cd085fb62ae1b48e3d213cd1d3e10335e1c6446be593826664668113c7b1964736f6c63430009000033",
}

// ViUyQuyen is an auto generated Go binding around an Ethereum contract.
type ViUyQuyen struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ViUyQuyen) GetABI() abi.ABI {
	return c.abi
}

// NewViUyQuyen creates a new instance of ViUyQuyen.
func NewViUyQuyen() *ViUyQuyen {
	parsed, err := ViUyQuyenMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ViUyQuyen{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ViUyQuyen) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackInit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19ab453c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function init(address o) returns()
func (viUyQuyen *ViUyQuyen) PackInit(o common.Address) []byte {
	enc, err := viUyQuyen.abi.Pack("init", o)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackInit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19ab453c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function init(address o) returns()
func (viUyQuyen *ViUyQuyen) TryPackInit(o common.Address) ([]byte, error) {
	return viUyQuyen.abi.Pack("init", o)
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (viUyQuyen *ViUyQuyen) PackOwner() []byte {
	enc, err := viUyQuyen.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner() view returns(address)
func (viUyQuyen *ViUyQuyen) TryPackOwner() ([]byte, error) {
	return viUyQuyen.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (viUyQuyen *ViUyQuyen) UnpackOwner(data []byte) (common.Address, error) {
	out, err := viUyQuyen.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackRun is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ceba018.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function run(address to, uint256 v, bytes d) returns()
func (viUyQuyen *ViUyQuyen) PackRun(to common.Address, v *big.Int, d []byte) []byte {
	enc, err := viUyQuyen.abi.Pack("run", to, v, d)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRun is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ceba018.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function run(address to, uint256 v, bytes d) returns()
func (viUyQuyen *ViUyQuyen) TryPackRun(to common.Address, v *big.Int, d []byte) ([]byte, error) {
	return viUyQuyen.abi.Pack("run", to, v, d)
}
