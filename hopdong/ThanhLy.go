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

// ThanhLyMetaData contains all meta data concerning the ThanhLy contract.
var ThanhLyMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractQuyDoc\",\"name\":\"q\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"collateral\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"debt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liquidate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"c\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"d\",\"type\":\"uint256\"}],\"name\":\"open\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"toClaim\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "ThanhLy",
	Bin: "0x60a0604052348015600e575f5ffd5b506040516104af3803806104af833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b60805161042361008c5f395f818161010a0152818161025d01526102b901526104235ff3fe608060405260043610610054575f3560e01c80630dca59c11461005857806328a070251461007f5780634e71d92d14610087578063690e7c091461009d578063d8dfeb45146100b0578063fe812d62146100c4575b5f5ffd5b348015610063575f5ffd5b5061006d60015481565b60405190815260200160405180910390f35b61006d6100ef565b348015610092575f5ffd5b5061009b610224565b005b61009b6100ab36600461032f565b6102b7565b3480156100bb575f5ffd5b5061006d5f5481565b3480156100cf575f5ffd5b5061006d6100de366004610346565b60026020525f908152604090205481565b5f60015460056100ff9190610387565b670de0b6b3a76400007f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a035b1fe6040518163ffffffff1660e01b8152600401602060405180830381865afa158015610164573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061018891906103a4565b5f546101949190610387565b61019e91906103bb565b6101a9906004610387565b106101e45760405162461bcd60e51b81526020600482015260076024820152666865616c74687960c81b604482015260640160405180910390fd5b60015434146101f1575f5ffd5b505f8054818055600182905533825260026020526040822080549192839261021a9084906103da565b9250508190555090565b335f8181526002602052604080822080549290555163a9059cbb60e01b8152600481019290925260248201819052906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063a9059cbb906044015f604051808303815f87803b15801561029e575f5ffd5b505af11580156102b0573d5f5f3e3d5ffd5b5050505050565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663d0e30db0346040518263ffffffff1660e01b81526004015f604051808303818588803b158015610310575f5ffd5b505af1158015610322573d5f5f3e3d5ffd5b5050345f55505050600155565b5f6020828403121561033f575f5ffd5b5035919050565b5f60208284031215610356575f5ffd5b81356001600160a01b038116811461036c575f5ffd5b9392505050565b634e487b7160e01b5f52601160045260245ffd5b808202811582820484141761039e5761039e610373565b92915050565b5f602082840312156103b4575f5ffd5b5051919050565b5f826103d557634e487b7160e01b5f52601260045260245ffd5b500490565b8082018082111561039e5761039e61037356fea2646970667358221220b382b9c5ac9a0a24225ec009d29d3074e762f63e4f74afea0b22cc2155e0dfb864736f6c63430009000033",
}

// ThanhLy is an auto generated Go binding around an Ethereum contract.
type ThanhLy struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ThanhLy) GetABI() abi.ABI {
	return c.abi
}

// NewThanhLy creates a new instance of ThanhLy.
func NewThanhLy() *ThanhLy {
	parsed, err := ThanhLyMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ThanhLy{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ThanhLy) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address q) returns()
func (thanhLy *ThanhLy) PackConstructor(q common.Address) []byte {
	enc, err := thanhLy.abi.Pack("", q)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e71d92d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim() returns()
func (thanhLy *ThanhLy) PackClaim() []byte {
	enc, err := thanhLy.abi.Pack("claim")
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
func (thanhLy *ThanhLy) TryPackClaim() ([]byte, error) {
	return thanhLy.abi.Pack("claim")
}

// PackCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8dfeb45.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function collateral() view returns(uint256)
func (thanhLy *ThanhLy) PackCollateral() []byte {
	enc, err := thanhLy.abi.Pack("collateral")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCollateral is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd8dfeb45.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function collateral() view returns(uint256)
func (thanhLy *ThanhLy) TryPackCollateral() ([]byte, error) {
	return thanhLy.abi.Pack("collateral")
}

// UnpackCollateral is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd8dfeb45.
//
// Solidity: function collateral() view returns(uint256)
func (thanhLy *ThanhLy) UnpackCollateral(data []byte) (*big.Int, error) {
	out, err := thanhLy.abi.Unpack("collateral", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0dca59c1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function debt() view returns(uint256)
func (thanhLy *ThanhLy) PackDebt() []byte {
	enc, err := thanhLy.abi.Pack("debt")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDebt is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0dca59c1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function debt() view returns(uint256)
func (thanhLy *ThanhLy) TryPackDebt() ([]byte, error) {
	return thanhLy.abi.Pack("debt")
}

// UnpackDebt is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0dca59c1.
//
// Solidity: function debt() view returns(uint256)
func (thanhLy *ThanhLy) UnpackDebt(data []byte) (*big.Int, error) {
	out, err := thanhLy.abi.Unpack("debt", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLiquidate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x28a07025.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function liquidate() payable returns(uint256 c)
func (thanhLy *ThanhLy) PackLiquidate() []byte {
	enc, err := thanhLy.abi.Pack("liquidate")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLiquidate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x28a07025.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function liquidate() payable returns(uint256 c)
func (thanhLy *ThanhLy) TryPackLiquidate() ([]byte, error) {
	return thanhLy.abi.Pack("liquidate")
}

// UnpackLiquidate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x28a07025.
//
// Solidity: function liquidate() payable returns(uint256 c)
func (thanhLy *ThanhLy) UnpackLiquidate(data []byte) (*big.Int, error) {
	out, err := thanhLy.abi.Unpack("liquidate", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackOpen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x690e7c09.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function open(uint256 d) payable returns()
func (thanhLy *ThanhLy) PackOpen(d *big.Int) []byte {
	enc, err := thanhLy.abi.Pack("open", d)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOpen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x690e7c09.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function open(uint256 d) payable returns()
func (thanhLy *ThanhLy) TryPackOpen(d *big.Int) ([]byte, error) {
	return thanhLy.abi.Pack("open", d)
}

// PackToClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe812d62.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function toClaim(address ) view returns(uint256)
func (thanhLy *ThanhLy) PackToClaim(arg0 common.Address) []byte {
	enc, err := thanhLy.abi.Pack("toClaim", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackToClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfe812d62.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function toClaim(address ) view returns(uint256)
func (thanhLy *ThanhLy) TryPackToClaim(arg0 common.Address) ([]byte, error) {
	return thanhLy.abi.Pack("toClaim", arg0)
}

// UnpackToClaim is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfe812d62.
//
// Solidity: function toClaim(address ) view returns(uint256)
func (thanhLy *ThanhLy) UnpackToClaim(data []byte) (*big.Int, error) {
	out, err := thanhLy.abi.Unpack("toClaim", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
