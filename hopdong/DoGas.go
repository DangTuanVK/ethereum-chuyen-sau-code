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

// DoGasMetaData contains all meta data concerning the DoGas contract.
var DoGasMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"TooSmall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"v\",\"type\":\"uint256[]\"}],\"name\":\"addEach\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"v\",\"type\":\"uint256[]\"}],\"name\":\"addOnce\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"failAssert\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"failCustom\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"failEmpty\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"failIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"failString\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"failSub\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"x\",\"type\":\"uint128\"}],\"name\":\"packed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"v\",\"type\":\"uint256[]\"}],\"name\":\"sumCalldata\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"s\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"v\",\"type\":\"uint256[]\"}],\"name\":\"sumMemory\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"s\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"v\",\"type\":\"uint256[]\"}],\"name\":\"sumUnchecked\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"s\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"total\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"x\",\"type\":\"uint128\"}],\"name\":\"unpacked\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "DoGas",
	Bin: "0x6080604052348015600e575f5ffd5b506106a78061001c5f395ff3fe608060405234801561000f575f5ffd5b50600436106100e5575f3560e01c8063a28d676011610088578063ae7dbe9f11610063578063ae7dbe9f146101f1578063b6da3c2f14610204578063ec2173de14610217578063f89f64341461022a575f5ffd5b8063a28d6760146101b8578063a7b8133a146101cb578063ade34380146101de575f5ffd5b80633824d537116100c35780633824d5371461012a57806374c6a4bf1461016f5780637bc2e5ac146101825780639f71a43714610195575f5ffd5b806313201b5d146100e957806317872d101461010e5780632ddbd13a14610121575b5f5ffd5b6100fc6100f7366004610492565b61023d565b60405190815260200160405180910390f35b6100fc61011c36600461055a565b61027e565b6100fc60045481565b61016d6101383660046105cb565b600180546001600160801b039092166fffffffffffffffffffffffffffffffff19928316811790915560038054909216179055565b005b61016d61017d3660046105f8565b6102b8565b6100fc61019036600461055a565b6102c7565b61016d6101a33660046105cb565b6001600160801b0316600160801b8102175f55565b6100fc6101c63660046105f8565b610300565b61016d6101d93660046105f8565b610347565b61016d6101ec3660046105f8565b610379565b61016d6101ff36600461055a565b6103d4565b6100fc6102123660046105f8565b610419565b61016d61022536600461055a565b61042b565b61016d6102383660046105f8565b61046e565b5f805b82518110156102785782818151811061025b5761025b61060f565b60200260200101518261026e9190610637565b9150600101610240565b50919050565b5f805b828110156102b15783838281811061029b5761029b61060f565b6020029190910135929092019150600101610281565b5092915050565b606481116102c4575f5ffd5b50565b5f805b828110156102b1578383828181106102e4576102e461060f565b90506020020135826102f69190610637565b91506001016102ca565b604080516003808252608082019092525f91829190602082016060803683370190505090508083815181106103375761033761060f565b6020026020010151915050919050565b8060648111610375576040516342128ec360e01b815260040161036c91815260200190565b60405180910390fd5b5050565b606481116102c45760405162461bcd60e51b815260206004820152602260248201527f78206d7573742062652067726561746572207468616e206f6e652068756e6472604482015261195960f21b606482015260840161036c565b5f5b81811015610414578282828181106103f0576103f061060f565b9050602002013560045f8282546104079190610637565b90915550506001016103d6565b505050565b5f61042560648361064a565b92915050565b6004545f5b828110156104665783838281811061044a5761044a61060f565b905060200201358261045c9190610637565b9150600101610430565b506004555050565b606481116102c4576102c461065d565b634e487b7160e01b5f52604160045260245ffd5b5f602082840312156104a2575f5ffd5b813567ffffffffffffffff8111156104b8575f5ffd5b8201601f810184136104c8575f5ffd5b803567ffffffffffffffff8111156104e2576104e261047e565b8060051b604051601f19603f830116810181811067ffffffffffffffff8211171561050f5761050f61047e565b60405291825260208184018101929081018784111561052c575f5ffd5b6020850194505b8385101561054f57843580825260209586019590935001610533565b509695505050505050565b5f5f6020838503121561056b575f5ffd5b823567ffffffffffffffff811115610581575f5ffd5b8301601f81018513610591575f5ffd5b803567ffffffffffffffff8111156105a7575f5ffd5b8560208260051b84010111156105bb575f5ffd5b6020919091019590945092505050565b5f602082840312156105db575f5ffd5b81356001600160801b03811681146105f1575f5ffd5b9392505050565b5f60208284031215610608575f5ffd5b5035919050565b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b8082018082111561042557610425610623565b8181038181111561042557610425610623565b634e487b7160e01b5f52600160045260245ffdfea264697066735822122078aacaff47d3a795dee1bc5f4d980ccf0541201f989851d65d4ba0c55bd0e86164736f6c63430009000033",
}

// DoGas is an auto generated Go binding around an Ethereum contract.
type DoGas struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DoGas) GetABI() abi.ABI {
	return c.abi
}

// NewDoGas creates a new instance of DoGas.
func NewDoGas() *DoGas {
	parsed, err := DoGasMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DoGas{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DoGas) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAddEach is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xae7dbe9f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addEach(uint256[] v) returns()
func (doGas *DoGas) PackAddEach(v []*big.Int) []byte {
	enc, err := doGas.abi.Pack("addEach", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddEach is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xae7dbe9f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addEach(uint256[] v) returns()
func (doGas *DoGas) TryPackAddEach(v []*big.Int) ([]byte, error) {
	return doGas.abi.Pack("addEach", v)
}

// PackAddOnce is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xec2173de.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function addOnce(uint256[] v) returns()
func (doGas *DoGas) PackAddOnce(v []*big.Int) []byte {
	enc, err := doGas.abi.Pack("addOnce", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAddOnce is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xec2173de.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function addOnce(uint256[] v) returns()
func (doGas *DoGas) TryPackAddOnce(v []*big.Int) ([]byte, error) {
	return doGas.abi.Pack("addOnce", v)
}

// PackFailAssert is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf89f6434.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function failAssert(uint256 x) pure returns()
func (doGas *DoGas) PackFailAssert(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("failAssert", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFailAssert is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf89f6434.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function failAssert(uint256 x) pure returns()
func (doGas *DoGas) TryPackFailAssert(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("failAssert", x)
}

// PackFailCustom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa7b8133a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function failCustom(uint256 x) pure returns()
func (doGas *DoGas) PackFailCustom(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("failCustom", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFailCustom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa7b8133a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function failCustom(uint256 x) pure returns()
func (doGas *DoGas) TryPackFailCustom(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("failCustom", x)
}

// PackFailEmpty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74c6a4bf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function failEmpty(uint256 x) pure returns()
func (doGas *DoGas) PackFailEmpty(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("failEmpty", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFailEmpty is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74c6a4bf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function failEmpty(uint256 x) pure returns()
func (doGas *DoGas) TryPackFailEmpty(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("failEmpty", x)
}

// PackFailIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa28d6760.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function failIndex(uint256 x) pure returns(uint256)
func (doGas *DoGas) PackFailIndex(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("failIndex", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFailIndex is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa28d6760.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function failIndex(uint256 x) pure returns(uint256)
func (doGas *DoGas) TryPackFailIndex(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("failIndex", x)
}

// UnpackFailIndex is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa28d6760.
//
// Solidity: function failIndex(uint256 x) pure returns(uint256)
func (doGas *DoGas) UnpackFailIndex(data []byte) (*big.Int, error) {
	out, err := doGas.abi.Unpack("failIndex", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackFailString is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xade34380.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function failString(uint256 x) pure returns()
func (doGas *DoGas) PackFailString(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("failString", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFailString is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xade34380.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function failString(uint256 x) pure returns()
func (doGas *DoGas) TryPackFailString(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("failString", x)
}

// PackFailSub is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6da3c2f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function failSub(uint256 x) pure returns(uint256)
func (doGas *DoGas) PackFailSub(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("failSub", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFailSub is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb6da3c2f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function failSub(uint256 x) pure returns(uint256)
func (doGas *DoGas) TryPackFailSub(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("failSub", x)
}

// UnpackFailSub is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb6da3c2f.
//
// Solidity: function failSub(uint256 x) pure returns(uint256)
func (doGas *DoGas) UnpackFailSub(data []byte) (*big.Int, error) {
	out, err := doGas.abi.Unpack("failSub", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPacked is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9f71a437.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function packed(uint128 x) returns()
func (doGas *DoGas) PackPacked(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("packed", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPacked is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9f71a437.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function packed(uint128 x) returns()
func (doGas *DoGas) TryPackPacked(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("packed", x)
}

// PackSumCalldata is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7bc2e5ac.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function sumCalldata(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) PackSumCalldata(v []*big.Int) []byte {
	enc, err := doGas.abi.Pack("sumCalldata", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSumCalldata is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7bc2e5ac.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function sumCalldata(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) TryPackSumCalldata(v []*big.Int) ([]byte, error) {
	return doGas.abi.Pack("sumCalldata", v)
}

// UnpackSumCalldata is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7bc2e5ac.
//
// Solidity: function sumCalldata(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) UnpackSumCalldata(data []byte) (*big.Int, error) {
	out, err := doGas.abi.Unpack("sumCalldata", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSumMemory is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x13201b5d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function sumMemory(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) PackSumMemory(v []*big.Int) []byte {
	enc, err := doGas.abi.Pack("sumMemory", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSumMemory is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x13201b5d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function sumMemory(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) TryPackSumMemory(v []*big.Int) ([]byte, error) {
	return doGas.abi.Pack("sumMemory", v)
}

// UnpackSumMemory is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x13201b5d.
//
// Solidity: function sumMemory(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) UnpackSumMemory(data []byte) (*big.Int, error) {
	out, err := doGas.abi.Unpack("sumMemory", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSumUnchecked is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x17872d10.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function sumUnchecked(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) PackSumUnchecked(v []*big.Int) []byte {
	enc, err := doGas.abi.Pack("sumUnchecked", v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSumUnchecked is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x17872d10.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function sumUnchecked(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) TryPackSumUnchecked(v []*big.Int) ([]byte, error) {
	return doGas.abi.Pack("sumUnchecked", v)
}

// UnpackSumUnchecked is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x17872d10.
//
// Solidity: function sumUnchecked(uint256[] v) pure returns(uint256 s)
func (doGas *DoGas) UnpackSumUnchecked(data []byte) (*big.Int, error) {
	out, err := doGas.abi.Unpack("sumUnchecked", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTotal is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2ddbd13a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function total() view returns(uint256)
func (doGas *DoGas) PackTotal() []byte {
	enc, err := doGas.abi.Pack("total")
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
func (doGas *DoGas) TryPackTotal() ([]byte, error) {
	return doGas.abi.Pack("total")
}

// UnpackTotal is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2ddbd13a.
//
// Solidity: function total() view returns(uint256)
func (doGas *DoGas) UnpackTotal(data []byte) (*big.Int, error) {
	out, err := doGas.abi.Unpack("total", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackUnpacked is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3824d537.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function unpacked(uint128 x) returns()
func (doGas *DoGas) PackUnpacked(x *big.Int) []byte {
	enc, err := doGas.abi.Pack("unpacked", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUnpacked is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3824d537.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function unpacked(uint128 x) returns()
func (doGas *DoGas) TryPackUnpacked(x *big.Int) ([]byte, error) {
	return doGas.abi.Pack("unpacked", x)
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (doGas *DoGas) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], doGas.abi.Errors["TooSmall"].ID.Bytes()[:4]) {
		return doGas.UnpackTooSmallError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// DoGasTooSmall represents a TooSmall error raised by the DoGas contract.
type DoGasTooSmall struct {
	X *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TooSmall(uint256 x)
func DoGasTooSmallErrorID() common.Hash {
	return common.HexToHash("0x42128ec3bbb75a6d2a4d9dd6abac6c5f8bc9332c196a16a0e27753ff2bd18164")
}

// UnpackTooSmallError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TooSmall(uint256 x)
func (doGas *DoGas) UnpackTooSmallError(raw []byte) (*DoGasTooSmall, error) {
	out := new(DoGasTooSmall)
	if err := doGas.abi.UnpackIntoInterface(out, "TooSmall", raw); err != nil {
		return nil, err
	}
	return out, nil
}
