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

// ChiaThuongMetaData contains all meta data concerning the ChiaThuong contract.
var ChiaThuongMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"holders\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"join\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"n\",\"type\":\"uint256\"}],\"name\":\"joinMany\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payAll\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
	ID:  "ChiaThuong",
	Bin: "0x6080604052348015600e575f5ffd5b506102b08061001c5f395ff3fe60806040526004361061003e575f3560e01c80632a11ced0146100425780635806beaf1461007d578063b688a36314610087578063be630dfa146100d6575b5f5ffd5b34801561004d575f5ffd5b5061006161005c36600461020b565b6100f5565b6040516001600160a01b03909116815260200160405180910390f35b61008561011c565b005b348015610092575f5ffd5b506100855f80546001810182559080527f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e5630180546001600160a01b03191633179055565b3480156100e1575f5ffd5b506100856100f036600461020b565b6101b9565b5f8181548110610103575f80fd5b5f918252602090912001546001600160a01b0316905081565b5f80546101299034610222565b90505f5b5f548110156101b5575f5f828154811061014957610149610241565b5f9182526020822001546040516001600160a01b039091169185919081818185875af1925050503d805f811461019a576040519150601f19603f3d011682016040523d82523d5f602084013e61019f565b606091505b50509050806101ac575f5ffd5b5060010161012d565b5050565b5f5b818110156101b5575f80546101d4906301000000610255565b8154600180820184555f93845260209093200180546001600160a01b0319166001600160a01b0392909216919091179055016101bb565b5f6020828403121561021b575f5ffd5b5035919050565b5f8261023c57634e487b7160e01b5f52601260045260245ffd5b500490565b634e487b7160e01b5f52603260045260245ffd5b8082018082111561027457634e487b7160e01b5f52601160045260245ffd5b9291505056fea2646970667358221220b6515c9fb58cbed593a405555446582e2bc98e66b2c1e2739e303b85b3b6dec964736f6c63430009000033",
}

// ChiaThuong is an auto generated Go binding around an Ethereum contract.
type ChiaThuong struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ChiaThuong) GetABI() abi.ABI {
	return c.abi
}

// NewChiaThuong creates a new instance of ChiaThuong.
func NewChiaThuong() *ChiaThuong {
	parsed, err := ChiaThuongMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ChiaThuong{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ChiaThuong) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackHolders is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a11ced0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function holders(uint256 ) view returns(address)
func (chiaThuong *ChiaThuong) PackHolders(arg0 *big.Int) []byte {
	enc, err := chiaThuong.abi.Pack("holders", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackHolders is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2a11ced0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function holders(uint256 ) view returns(address)
func (chiaThuong *ChiaThuong) TryPackHolders(arg0 *big.Int) ([]byte, error) {
	return chiaThuong.abi.Pack("holders", arg0)
}

// UnpackHolders is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2a11ced0.
//
// Solidity: function holders(uint256 ) view returns(address)
func (chiaThuong *ChiaThuong) UnpackHolders(data []byte) (common.Address, error) {
	out, err := chiaThuong.abi.Unpack("holders", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackJoin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb688a363.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function join() returns()
func (chiaThuong *ChiaThuong) PackJoin() []byte {
	enc, err := chiaThuong.abi.Pack("join")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackJoin is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb688a363.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function join() returns()
func (chiaThuong *ChiaThuong) TryPackJoin() ([]byte, error) {
	return chiaThuong.abi.Pack("join")
}

// PackJoinMany is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe630dfa.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function joinMany(uint256 n) returns()
func (chiaThuong *ChiaThuong) PackJoinMany(n *big.Int) []byte {
	enc, err := chiaThuong.abi.Pack("joinMany", n)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackJoinMany is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbe630dfa.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function joinMany(uint256 n) returns()
func (chiaThuong *ChiaThuong) TryPackJoinMany(n *big.Int) ([]byte, error) {
	return chiaThuong.abi.Pack("joinMany", n)
}

// PackPayAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5806beaf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function payAll() payable returns()
func (chiaThuong *ChiaThuong) PackPayAll() []byte {
	enc, err := chiaThuong.abi.Pack("payAll")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPayAll is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5806beaf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function payAll() payable returns()
func (chiaThuong *ChiaThuong) TryPackPayAll() ([]byte, error) {
	return chiaThuong.abi.Pack("payAll")
}
