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

// ChuyenAnToanMetaData contains all meta data concerning the ChuyenAnToan contract.
var ChuyenAnToanMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"CallFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"direct\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"safe\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "ChuyenAnToan",
	Bin: "0x6080604052348015600e575f5ffd5b506102de8061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c80633a4c91ae1461003857806397bddb2f1461005f575b5f5ffd5b61004b610046366004610233565b610074565b604051901515815260200160405180910390f35b61007261006d366004610233565b6100ef565b005b60405163a9059cbb60e01b81526001600160a01b038381166004830152602482018390525f919085169063a9059cbb906044016020604051808303815f875af11580156100c3573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100e7919061026c565b949350505050565b6040516001600160a01b038381166024830152604482018390525f91829186169060640160408051601f198184030181529181526020820180516001600160e01b031663a9059cbb60e01b179052516101489190610292565b5f604051808303815f865af19150503d805f8114610181576040519150601f19603f3d011682016040523d82523d5f602084013e610186565b606091505b5091509150816101a957604051633204506f60e01b815260040160405180910390fd5b80515f036101e057846001600160a01b03163b5f036101db57604051633204506f60e01b815260040160405180910390fd5b610211565b808060200190518101906101f4919061026c565b61021157604051633204506f60e01b815260040160405180910390fd5b5050505050565b80356001600160a01b038116811461022e575f5ffd5b919050565b5f5f5f60608486031215610245575f5ffd5b61024e84610218565b925061025c60208501610218565b9150604084013590509250925092565b5f6020828403121561027c575f5ffd5b8151801515811461028b575f5ffd5b9392505050565b5f82518060208501845e5f92019182525091905056fea26469706673582212205d3996c0ad79e059c5c4441d93bdf401cbff46ef49405ff2594543e02326533364736f6c63430009000033",
}

// ChuyenAnToan is an auto generated Go binding around an Ethereum contract.
type ChuyenAnToan struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ChuyenAnToan) GetABI() abi.ABI {
	return c.abi
}

// NewChuyenAnToan creates a new instance of ChuyenAnToan.
func NewChuyenAnToan() *ChuyenAnToan {
	parsed, err := ChuyenAnToanMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ChuyenAnToan{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ChuyenAnToan) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDirect is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a4c91ae.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function direct(address token, address to, uint256 v) returns(bool)
func (chuyenAnToan *ChuyenAnToan) PackDirect(token common.Address, to common.Address, v *big.Int) []byte {
	enc, err := chuyenAnToan.abi.Pack("direct", token, to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDirect is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3a4c91ae.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function direct(address token, address to, uint256 v) returns(bool)
func (chuyenAnToan *ChuyenAnToan) TryPackDirect(token common.Address, to common.Address, v *big.Int) ([]byte, error) {
	return chuyenAnToan.abi.Pack("direct", token, to, v)
}

// UnpackDirect is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3a4c91ae.
//
// Solidity: function direct(address token, address to, uint256 v) returns(bool)
func (chuyenAnToan *ChuyenAnToan) UnpackDirect(data []byte) (bool, error) {
	out, err := chuyenAnToan.abi.Unpack("direct", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackSafe is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97bddb2f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function safe(address token, address to, uint256 v) returns()
func (chuyenAnToan *ChuyenAnToan) PackSafe(token common.Address, to common.Address, v *big.Int) []byte {
	enc, err := chuyenAnToan.abi.Pack("safe", token, to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSafe is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x97bddb2f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function safe(address token, address to, uint256 v) returns()
func (chuyenAnToan *ChuyenAnToan) TryPackSafe(token common.Address, to common.Address, v *big.Int) ([]byte, error) {
	return chuyenAnToan.abi.Pack("safe", token, to, v)
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (chuyenAnToan *ChuyenAnToan) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], chuyenAnToan.abi.Errors["CallFailed"].ID.Bytes()[:4]) {
		return chuyenAnToan.UnpackCallFailedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// ChuyenAnToanCallFailed represents a CallFailed error raised by the ChuyenAnToan contract.
type ChuyenAnToanCallFailed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error CallFailed()
func ChuyenAnToanCallFailedErrorID() common.Hash {
	return common.HexToHash("0x3204506f6a813959cffc5fd04d7ea98039e9c7444048856baf6c10ae312eb843")
}

// UnpackCallFailedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error CallFailed()
func (chuyenAnToan *ChuyenAnToan) UnpackCallFailedError(raw []byte) (*ChuyenAnToanCallFailed, error) {
	out := new(ChuyenAnToanCallFailed)
	if err := chuyenAnToan.abi.UnpackIntoInterface(out, "CallFailed", raw); err != nil {
		return nil, err
	}
	return out, nil
}
