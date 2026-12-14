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

// KeXauMetaData contains all meta data concerning the KeXau contract.
var KeXauMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractDauGia\",\"name\":\"x\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"}],\"name\":\"bidRefuse\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"}],\"name\":\"bidSelf\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"n\",\"type\":\"uint256\"}],\"name\":\"cancelLoop\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "KeXau",
	Bin: "0x60a060405234801561000f575f5ffd5b506040516103fc3803806103fc83398101604081905261002e9161003f565b6001600160a01b031660805261006c565b5f6020828403121561004f575f5ffd5b81516001600160a01b0381168114610065575f5ffd5b9392505050565b6080516103646100985f395f8181607f0152818161014901528181610229015261029d01526103645ff3fe608060405260043610610036575f3560e01c8063694fddc9146100e5578063bb33a22114610104578063d4f8c59514610117575f5ffd5b366100e15760025460ff161561004a575f5ffd5b600154156100df5760018054905f610061836102d6565b90915550505f546040516340e58ee560e01b815260048101919091527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906340e58ee5906024015f604051808303815f87803b1580156100c8575f5ffd5b505af11580156100da573d5f5f3e3d5ffd5b505050505b005b5f5ffd5b3480156100f0575f5ffd5b506100df6100ff3660046102f7565b61012a565b6100df610112366004610317565b6101fe565b6100df610125366004610317565b610287565b60018190555f8290556040516340e58ee560e01b8152600481018390527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906340e58ee5906024015f604051808303815f87803b158015610192575f5ffd5b505af11580156101a4573d5f5f3e3d5ffd5b50506040515f925033915047908381818185875af1925050503d805f81146101e7576040519150601f19603f3d011682016040523d82523d5f602084013e6101ec565b606091505b50509050806101f9575f5ffd5b505050565b6002805460ff1916600117905560405163454a2ab360e01b8152600481018290526001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063454a2ab39034906024015b5f604051808303818588803b15801561026d575f5ffd5b505af115801561027f573d5f5f3e3d5ffd5b505050505050565b60405163454a2ab360e01b8152600481018290527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063454a2ab3903490602401610256565b5f816102f057634e487b7160e01b5f52601160045260245ffd5b505f190190565b5f5f60408385031215610308575f5ffd5b50508035926020909101359150565b5f60208284031215610327575f5ffd5b503591905056fea2646970667358221220f16557c35236f0ae8d03665088e3fa328d3d54a788d8dc897e51c7ac2eae99fb64736f6c63430009000033",
}

// KeXau is an auto generated Go binding around an Ethereum contract.
type KeXau struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *KeXau) GetABI() abi.ABI {
	return c.abi
}

// NewKeXau creates a new instance of KeXau.
func NewKeXau() *KeXau {
	parsed, err := KeXauMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &KeXau{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *KeXau) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address x) returns()
func (keXau *KeXau) PackConstructor(x common.Address) []byte {
	enc, err := keXau.abi.Pack("", x)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBidRefuse is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbb33a221.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bidRefuse(uint256 i) payable returns()
func (keXau *KeXau) PackBidRefuse(i *big.Int) []byte {
	enc, err := keXau.abi.Pack("bidRefuse", i)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBidRefuse is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xbb33a221.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bidRefuse(uint256 i) payable returns()
func (keXau *KeXau) TryPackBidRefuse(i *big.Int) ([]byte, error) {
	return keXau.abi.Pack("bidRefuse", i)
}

// PackBidSelf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd4f8c595.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bidSelf(uint256 i) payable returns()
func (keXau *KeXau) PackBidSelf(i *big.Int) []byte {
	enc, err := keXau.abi.Pack("bidSelf", i)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBidSelf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd4f8c595.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bidSelf(uint256 i) payable returns()
func (keXau *KeXau) TryPackBidSelf(i *big.Int) ([]byte, error) {
	return keXau.abi.Pack("bidSelf", i)
}

// PackCancelLoop is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x694fddc9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function cancelLoop(uint256 i, uint256 n) returns()
func (keXau *KeXau) PackCancelLoop(i *big.Int, n *big.Int) []byte {
	enc, err := keXau.abi.Pack("cancelLoop", i, n)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCancelLoop is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x694fddc9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function cancelLoop(uint256 i, uint256 n) returns()
func (keXau *KeXau) TryPackCancelLoop(i *big.Int, n *big.Int) ([]byte, error) {
	return keXau.abi.Pack("cancelLoop", i, n)
}
