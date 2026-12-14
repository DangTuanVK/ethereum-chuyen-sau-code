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

// DemBitMetaData contains all meta data concerning the DemBit contract.
var DemBitMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"bangTra\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"r\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"lenhClz\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"r\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"rong\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"r\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"timNhiPhan\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"r\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
	ID:  "DemBit",
	Bin: "0x6080604052348015600e575f5ffd5b506101ba8061001c5f395ff3fe608060405234801561000f575f5ffd5b506004361061004a575f3560e01c80630445650d1461004e5780632cd0e9b1146100715780638385254214610084578063acafd82e14610096575b5f5ffd5b61005f61005c36600461016d565b90565b60405190815260200160405180910390f35b61005f61007f36600461016d565b610130565b61005f61009236600461016d565b1e90565b61005f6100a436600461016d565b80157ff8f9f9faf9fdfafbf9fdfcfdfafbfcfef9fafdfafcfcfbfefafafcfbffffffff6f8421084210842108cc6318c6db6d54be6fffffffffffffffffffffffffffffffff841160071b84811c67ffffffffffffffff1060061b1784811c63ffffffff1060051b1784811c61ffff1060041b1784811c60ff1060031b1793841c1c601f161a9091180190565b5f815f036101415750610100919050565b5060ff60805b80156101675782811c1561015f5791821c9190819003905b60011c610147565b50919050565b5f6020828403121561017d575f5ffd5b503591905056fea2646970667358221220c4acac5af0994168adb9a40eab179fe9d018c56dd2074e417075fbd045ab2ff864736f6c63430009000033",
}

// DemBit is an auto generated Go binding around an Ethereum contract.
type DemBit struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DemBit) GetABI() abi.ABI {
	return c.abi
}

// NewDemBit creates a new instance of DemBit.
func NewDemBit() *DemBit {
	parsed, err := DemBitMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DemBit{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DemBit) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBangTra is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xacafd82e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bangTra(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) PackBangTra(x *big.Int) []byte {
	enc, err := demBit.abi.Pack("bangTra", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBangTra is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xacafd82e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bangTra(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) TryPackBangTra(x *big.Int) ([]byte, error) {
	return demBit.abi.Pack("bangTra", x)
}

// UnpackBangTra is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xacafd82e.
//
// Solidity: function bangTra(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) UnpackBangTra(data []byte) (*big.Int, error) {
	out, err := demBit.abi.Unpack("bangTra", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackLenhClz is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x83852542.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lenhClz(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) PackLenhClz(x *big.Int) []byte {
	enc, err := demBit.abi.Pack("lenhClz", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLenhClz is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x83852542.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lenhClz(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) TryPackLenhClz(x *big.Int) ([]byte, error) {
	return demBit.abi.Pack("lenhClz", x)
}

// UnpackLenhClz is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x83852542.
//
// Solidity: function lenhClz(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) UnpackLenhClz(data []byte) (*big.Int, error) {
	out, err := demBit.abi.Unpack("lenhClz", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackRong is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0445650d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function rong(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) PackRong(x *big.Int) []byte {
	enc, err := demBit.abi.Pack("rong", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRong is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0445650d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function rong(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) TryPackRong(x *big.Int) ([]byte, error) {
	return demBit.abi.Pack("rong", x)
}

// UnpackRong is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0445650d.
//
// Solidity: function rong(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) UnpackRong(data []byte) (*big.Int, error) {
	out, err := demBit.abi.Unpack("rong", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackTimNhiPhan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2cd0e9b1.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function timNhiPhan(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) PackTimNhiPhan(x *big.Int) []byte {
	enc, err := demBit.abi.Pack("timNhiPhan", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTimNhiPhan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2cd0e9b1.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function timNhiPhan(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) TryPackTimNhiPhan(x *big.Int) ([]byte, error) {
	return demBit.abi.Pack("timNhiPhan", x)
}

// UnpackTimNhiPhan is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2cd0e9b1.
//
// Solidity: function timNhiPhan(uint256 x) pure returns(uint256 r)
func (demBit *DemBit) UnpackTimNhiPhan(data []byte) (*big.Int, error) {
	out, err := demBit.abi.Unpack("timNhiPhan", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
