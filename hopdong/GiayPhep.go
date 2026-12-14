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

// GiayPhepMetaData contains all meta data concerning the GiayPhep contract.
var GiayPhepMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"BadSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"Expired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "GiayPhep",
	Bin: "0x6080604052348015600e575f5ffd5b50335f9081526020819052604090206103e890556106a58061002f5f395ff3fe608060405234801561000f575f5ffd5b5060043610610085575f3560e01c806370a082311161005857806370a08231146101285780637ecebe0014610147578063d505accf14610166578063dd62ed3e1461017b575f5ffd5b806306fdde031461008957806323b872dd146100c857806330adf81f146100eb5780633644e51514610120575b5f5ffd5b6100b26040518060400160405280600a8152602001690a8ded6cadc40a6c2c6d60b31b81525081565b6040516100bf91906104cf565b60405180910390f35b6100db6100d636600461051f565b6101a5565b60405190151581526020016100bf565b6101127f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c981565b6040519081526020016100bf565b610112610240565b610112610136366004610559565b5f6020819052908152604090205481565b610112610155366004610559565b60026020525f908152604090205481565b610179610174366004610579565b6102fd565b005b6101126101893660046105e6565b600160209081525f928352604080842090915290825290205481565b6001600160a01b0383165f9081526001602090815260408083203384529091528120805483919083906101d990849061062b565b90915550506001600160a01b0384165f908152602081905260408120805484929061020590849061062b565b90915550506001600160a01b0383165f9081526020819052604081208054849290610231908490610644565b90915550600195945050505050565b604080518082018252600a8152690a8ded6cadc40a6c2c6d60b31b60209182015281517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f818301527fe183efe14560aa8b87d7f3f2cab16df13459026fdfff14c97b0f965bce04d85b818401527fc89efdaa54c0f20c7adf612882df0950f5a951637e0307cdcb4c672f298b8bc660608201524660808201523060a0808301919091528351808303909101815260c0909101909252815191012090565b8342111561032557604051637c06dd7560e11b81526004810185905260240160405180910390fd5b6001600160a01b0387165f90815260026020526040812080547f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c9918a918a918a91908661037183610657565b909155506040805160208101969096526001600160a01b0394851690860152929091166060840152608083015260a082015260c0810186905260e0016040516020818303038152906040528051906020012090505f60016103d0610240565b60405161190160f01b602082015260228101919091526042810184905260620160408051601f1981840301815282825280516020918201205f84529083018083525260ff881690820152606081018690526080810185905260a0016020604051602081039080840390855afa15801561044b573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b03811615806104805750886001600160a01b0316816001600160a01b031614155b1561049e57604051635cd5d23360e01b815260040160405180910390fd5b5050506001600160a01b039586165f9081526001602090815260408083209790981682529590955250505091902055565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80356001600160a01b038116811461051a575f5ffd5b919050565b5f5f5f60608486031215610531575f5ffd5b61053a84610504565b925061054860208501610504565b929592945050506040919091013590565b5f60208284031215610569575f5ffd5b61057282610504565b9392505050565b5f5f5f5f5f5f5f60e0888a03121561058f575f5ffd5b61059888610504565b96506105a660208901610504565b95506040880135945060608801359350608088013560ff811681146105c9575f5ffd5b9699959850939692959460a0840135945060c09093013592915050565b5f5f604083850312156105f7575f5ffd5b61060083610504565b915061060e60208401610504565b90509250929050565b634e487b7160e01b5f52601160045260245ffd5b8181038181111561063e5761063e610617565b92915050565b8082018082111561063e5761063e610617565b5f6001820161066857610668610617565b506001019056fea2646970667358221220501825d08dd643bec041296858bb0f32a3cc50b57c8bce798798b7b5d85ee52c64736f6c63430009000033",
}

// GiayPhep is an auto generated Go binding around an Ethereum contract.
type GiayPhep struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *GiayPhep) GetABI() abi.ABI {
	return c.abi
}

// NewGiayPhep creates a new instance of GiayPhep.
func NewGiayPhep() *GiayPhep {
	parsed, err := GiayPhepMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &GiayPhep{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *GiayPhep) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackDOMAINSEPARATOR is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3644e515.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (giayPhep *GiayPhep) PackDOMAINSEPARATOR() []byte {
	enc, err := giayPhep.abi.Pack("DOMAIN_SEPARATOR")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDOMAINSEPARATOR is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3644e515.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (giayPhep *GiayPhep) TryPackDOMAINSEPARATOR() ([]byte, error) {
	return giayPhep.abi.Pack("DOMAIN_SEPARATOR")
}

// UnpackDOMAINSEPARATOR is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (giayPhep *GiayPhep) UnpackDOMAINSEPARATOR(data []byte) ([32]byte, error) {
	out, err := giayPhep.abi.Unpack("DOMAIN_SEPARATOR", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackPERMITTYPEHASH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x30adf81f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (giayPhep *GiayPhep) PackPERMITTYPEHASH() []byte {
	enc, err := giayPhep.abi.Pack("PERMIT_TYPEHASH")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPERMITTYPEHASH is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x30adf81f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (giayPhep *GiayPhep) TryPackPERMITTYPEHASH() ([]byte, error) {
	return giayPhep.abi.Pack("PERMIT_TYPEHASH")
}

// UnpackPERMITTYPEHASH is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (giayPhep *GiayPhep) UnpackPERMITTYPEHASH(data []byte) ([32]byte, error) {
	out, err := giayPhep.abi.Unpack("PERMIT_TYPEHASH", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (giayPhep *GiayPhep) PackAllowance(arg0 common.Address, arg1 common.Address) []byte {
	enc, err := giayPhep.abi.Pack("allowance", arg0, arg1)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (giayPhep *GiayPhep) TryPackAllowance(arg0 common.Address, arg1 common.Address) ([]byte, error) {
	return giayPhep.abi.Pack("allowance", arg0, arg1)
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (giayPhep *GiayPhep) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := giayPhep.abi.Unpack("allowance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (giayPhep *GiayPhep) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := giayPhep.abi.Pack("balanceOf", arg0)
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
func (giayPhep *GiayPhep) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return giayPhep.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (giayPhep *GiayPhep) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := giayPhep.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function name() view returns(string)
func (giayPhep *GiayPhep) PackName() []byte {
	enc, err := giayPhep.abi.Pack("name")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackName is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x06fdde03.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function name() view returns(string)
func (giayPhep *GiayPhep) TryPackName() ([]byte, error) {
	return giayPhep.abi.Pack("name")
}

// UnpackName is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (giayPhep *GiayPhep) UnpackName(data []byte) (string, error) {
	out, err := giayPhep.abi.Unpack("name", data)
	if err != nil {
		return *new(string), err
	}
	out0 := *abi.ConvertType(out[0], new(string)).(*string)
	return out0, nil
}

// PackNonces is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ecebe00.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function nonces(address ) view returns(uint256)
func (giayPhep *GiayPhep) PackNonces(arg0 common.Address) []byte {
	enc, err := giayPhep.abi.Pack("nonces", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackNonces is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7ecebe00.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function nonces(address ) view returns(uint256)
func (giayPhep *GiayPhep) TryPackNonces(arg0 common.Address) ([]byte, error) {
	return giayPhep.abi.Pack("nonces", arg0)
}

// UnpackNonces is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (giayPhep *GiayPhep) UnpackNonces(data []byte) (*big.Int, error) {
	out, err := giayPhep.abi.Unpack("nonces", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPermit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd505accf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (giayPhep *GiayPhep) PackPermit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) []byte {
	enc, err := giayPhep.abi.Pack("permit", owner, spender, value, deadline, v, r, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPermit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd505accf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (giayPhep *GiayPhep) TryPackPermit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) ([]byte, error) {
	return giayPhep.abi.Pack("permit", owner, spender, value, deadline, v, r, s)
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (giayPhep *GiayPhep) PackTransferFrom(from common.Address, to common.Address, v *big.Int) []byte {
	enc, err := giayPhep.abi.Pack("transferFrom", from, to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (giayPhep *GiayPhep) TryPackTransferFrom(from common.Address, to common.Address, v *big.Int) ([]byte, error) {
	return giayPhep.abi.Pack("transferFrom", from, to, v)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (giayPhep *GiayPhep) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := giayPhep.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (giayPhep *GiayPhep) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], giayPhep.abi.Errors["BadSignature"].ID.Bytes()[:4]) {
		return giayPhep.UnpackBadSignatureError(raw[4:])
	}
	if bytes.Equal(raw[:4], giayPhep.abi.Errors["Expired"].ID.Bytes()[:4]) {
		return giayPhep.UnpackExpiredError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// GiayPhepBadSignature represents a BadSignature error raised by the GiayPhep contract.
type GiayPhepBadSignature struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error BadSignature()
func GiayPhepBadSignatureErrorID() common.Hash {
	return common.HexToHash("0x5cd5d2335541c4f2ed05fbe44f397e8b79f8e2333157122d2dab06e378ef7685")
}

// UnpackBadSignatureError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error BadSignature()
func (giayPhep *GiayPhep) UnpackBadSignatureError(raw []byte) (*GiayPhepBadSignature, error) {
	out := new(GiayPhepBadSignature)
	if err := giayPhep.abi.UnpackIntoInterface(out, "BadSignature", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// GiayPhepExpired represents a Expired error raised by the GiayPhep contract.
type GiayPhepExpired struct {
	Deadline *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error Expired(uint256 deadline)
func GiayPhepExpiredErrorID() common.Hash {
	return common.HexToHash("0xf80dbaea4785589e52984ca36a31de106adc77759539a5c7d92883bf49692fe9")
}

// UnpackExpiredError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error Expired(uint256 deadline)
func (giayPhep *GiayPhep) UnpackExpiredError(raw []byte) (*GiayPhepExpired, error) {
	out := new(GiayPhepExpired)
	if err := giayPhep.abi.UnpackIntoInterface(out, "Expired", raw); err != nil {
		return nil, err
	}
	return out, nil
}
