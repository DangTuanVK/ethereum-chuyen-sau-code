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

// TaiNhapCheoMetaData contains all meta data concerning the TaiNhapCheo contract.
var TaiNhapCheoMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractQuyKhoaThieu\",\"name\":\"q\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"f\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"attack\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "TaiNhapCheo",
	Bin: "0x60c060405234801561000f575f5ffd5b5060405161032138038061032183398101604081905261002e9161005c565b6001600160a01b039182166080521660a052610094565b6001600160a01b0381168114610059575f5ffd5b50565b5f5f6040838503121561006d575f5ffd5b825161007881610045565b602084015190925061008981610045565b809150509250929050565b60805160a0516102606100c15f395f606b01525f8181603a0152818161013501526101a501526102605ff3fe608060405260043610610020575f3560e01c80639e5faafc14610130575f5ffd5b3661012c576040516370a0823160e01b81523060048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063987ff31c907f00000000000000000000000000000000000000000000000000000000000000009083906370a0823190602401602060405180830381865afa1580156100b1573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100d59190610213565b6040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044015f604051808303815f87803b158015610118575f5ffd5b505af115801561012a573d5f5f3e3d5ffd5b005b5f5ffd5b61012a7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663d0e30db0346040518263ffffffff1660e01b81526004015f604051808303818588803b15801561018c575f5ffd5b505af115801561019e573d5f5f3e3d5ffd5b50505050507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316633ccfd60b6040518163ffffffff1660e01b81526004015f604051808303815f87803b1580156101fb575f5ffd5b505af115801561020d573d5f5f3e3d5ffd5b50505050565b5f60208284031215610223575f5ffd5b505191905056fea2646970667358221220fa1d5007f306e6301e1c063198399add0549537a6914b4a2501e33ed1b2b2f2964736f6c63430009000033",
}

// TaiNhapCheo is an auto generated Go binding around an Ethereum contract.
type TaiNhapCheo struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TaiNhapCheo) GetABI() abi.ABI {
	return c.abi
}

// NewTaiNhapCheo creates a new instance of TaiNhapCheo.
func NewTaiNhapCheo() *TaiNhapCheo {
	parsed, err := TaiNhapCheoMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TaiNhapCheo{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TaiNhapCheo) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address q, address f) returns()
func (taiNhapCheo *TaiNhapCheo) PackConstructor(q common.Address, f common.Address) []byte {
	enc, err := taiNhapCheo.abi.Pack("", q, f)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackAttack is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9e5faafc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function attack() payable returns()
func (taiNhapCheo *TaiNhapCheo) PackAttack() []byte {
	enc, err := taiNhapCheo.abi.Pack("attack")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAttack is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9e5faafc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function attack() payable returns()
func (taiNhapCheo *TaiNhapCheo) TryPackAttack() ([]byte, error) {
	return taiNhapCheo.abi.Pack("attack")
}
