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

// DayGiaMetaData contains all meta data concerning the DayGia contract.
var DayGiaMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractITok\",\"name\":\"t\",\"type\":\"address\"},{\"internalType\":\"contractISan\",\"name\":\"s\",\"type\":\"address\"},{\"internalType\":\"contractChoVay\",\"name\":\"c\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"contractVayNhanh\",\"name\":\"n\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"attack\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"onLoan\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "DayGia",
	Bin: "0x60e060405234801561000f575f5ffd5b5060405161057c38038061057c83398101604081905261002e91610062565b6001600160a01b0392831660805290821660a0521660c0526100ac565b6001600160a01b038116811461005f575f5ffd5b50565b5f5f5f60608486031215610074575f5ffd5b835161007f8161004b565b60208501519093506100908161004b565b60408501519092506100a18161004b565b809150509250925092565b60805160a05160c0516104986100e45f395f81816101ae0152818161026301526102d501525f61012a01525f6101e001526104985ff3fe60806040526004361061002b575f3560e01c806352fba25c146100365780635e78bdd514610057575f5ffd5b3661003257005b5f5ffd5b348015610041575f5ffd5b506100556100503660046103f0565b61005f565b005b61005561010a565b604051631b2d298360e11b8152600481018290526001600160a01b0383169063365a5306906024015f604051808303815f87803b15801561009e575f5ffd5b505af11580156100b0573d5f5f3e3d5ffd5b50506040515f925033915047908381818185875af1925050503d805f81146100f3576040519150601f19603f3d011682016040523d82523d5f602084013e6100f8565b606091505b5050905080610105575f5ffd5b505050565b604051636cb504a560e11b81525f60048201819052906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063d96a094a90349060240160206040518083038185885af1158015610172573d5f5f3e3d5ffd5b50505050506040513d601f19601f820116820180604052508101906101979190610425565b60405163095ea7b360e01b81526001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081166004830152602482018390529192507f00000000000000000000000000000000000000000000000000000000000000009091169063095ea7b3906044016020604051808303815f875af1158015610228573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061024c919061043c565b5060405163b6b55f2560e01b8152600481018290527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063b6b55f25906024015f604051808303815f87803b1580156102ac575f5ffd5b505af11580156102be573d5f5f3e3d5ffd5b5050604051636c3cb93160e11b81523060048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316925063c5ebeaec9150829063d879726290602401602060405180830381865afa15801561032c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906103509190610425565b6040518263ffffffff1660e01b815260040161036e91815260200190565b5f604051808303815f87803b158015610385575f5ffd5b505af1158015610397573d5f5f3e3d5ffd5b50506040515f925033915034908381818185875af1925050503d805f81146103da576040519150601f19603f3d011682016040523d82523d5f602084013e6103df565b606091505b50509050806103ec575f5ffd5b5050565b5f5f60408385031215610401575f5ffd5b82356001600160a01b0381168114610417575f5ffd5b946020939093013593505050565b5f60208284031215610435575f5ffd5b5051919050565b5f6020828403121561044c575f5ffd5b8151801515811461045b575f5ffd5b939250505056fea26469706673582212209f6a851010fad7146fee019be12a0c45ae45b94f26a56ef72d7e509abde533ff64736f6c63430009000033",
}

// DayGia is an auto generated Go binding around an Ethereum contract.
type DayGia struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DayGia) GetABI() abi.ABI {
	return c.abi
}

// NewDayGia creates a new instance of DayGia.
func NewDayGia() *DayGia {
	parsed, err := DayGiaMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DayGia{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DayGia) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address t, address s, address c) returns()
func (dayGia *DayGia) PackConstructor(t common.Address, s common.Address, c common.Address) []byte {
	enc, err := dayGia.abi.Pack("", t, s, c)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAttack is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52fba25c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function attack(address n, uint256 v) returns()
func (dayGia *DayGia) PackAttack(n common.Address, v *big.Int) []byte {
	enc, err := dayGia.abi.Pack("attack", n, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAttack is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52fba25c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function attack(address n, uint256 v) returns()
func (dayGia *DayGia) TryPackAttack(n common.Address, v *big.Int) ([]byte, error) {
	return dayGia.abi.Pack("attack", n, v)
}

// PackOnLoan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e78bdd5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function onLoan() payable returns()
func (dayGia *DayGia) PackOnLoan() []byte {
	enc, err := dayGia.abi.Pack("onLoan")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOnLoan is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e78bdd5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function onLoan() payable returns()
func (dayGia *DayGia) TryPackOnLoan() ([]byte, error) {
	return dayGia.abi.Pack("onLoan")
}
