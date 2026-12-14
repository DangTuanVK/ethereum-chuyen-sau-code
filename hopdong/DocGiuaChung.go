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

// DocGiuaChungMetaData contains all meta data concerning the DocGiuaChung contract.
var DocGiuaChungMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractQuyDoc\",\"name\":\"q\",\"type\":\"address\"},{\"internalType\":\"contractThanhLy\",\"name\":\"t\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"attack\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"seen\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "DocGiuaChung",
	Bin: "0x60c060405234801561000f575f5ffd5b5060405161067538038061067583398101604081905261002e9161005c565b6001600160a01b039182166080521660a052610094565b6001600160a01b0381168114610059575f5ffd5b50565b5f5f6040838503121561006d575f5ffd5b825161007881610045565b602084015190925061008981610045565b809150509250929050565b60805160a0516105996100dc5f395f818160c20152818160f1015281816101fb015261039d01525f8181603d0152818161028a01528181610319015261040b01526105995ff3fe60806040526004361061002b575f3560e01c80639e5faafc146101ca578063d99aa8e2146101d2575f5ffd5b366101c65760015460ff16156101c4577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a035b1fe6040518163ffffffff1660e01b8152600401602060405180830381865afa158015610097573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906100bb9190610527565b5f819055507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166328a070257f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316630dca59c16040518163ffffffff1660e01b8152600401602060405180830381865afa15801561014b573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061016f9190610527565b6040518263ffffffff1660e01b815260040160206040518083038185885af115801561019d573d5f5f3e3d5ffd5b50505050506040513d601f19601f820116820180604052508101906101c29190610527565b505b005b5f5ffd5b6101c46101f8565b3480156101dd575f5ffd5b506101e65f5481565b60405190815260200160405180910390f35b5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316630dca59c16040518163ffffffff1660e01b8152600401602060405180830381865afa158015610255573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102799190610527565b90505f610286823461053e565b90507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663d0e30db0826040518263ffffffff1660e01b81526004015f604051808303818588803b1580156102e1575f5ffd5b505af11580156102f3573d5f5f3e3d5ffd5b50506001805460ff1916811790555050604051632e1a7d4d60e01b8152600481018390527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169150632e1a7d4d906024015f604051808303815f87803b158015610363575f5ffd5b505af1158015610375573d5f5f3e3d5ffd5b50506001805460ff19169055505060408051634e71d92d60e01b815290516001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001691634e71d92d916004808301925f92919082900301818387803b1580156103e2575f5ffd5b505af11580156103f4573d5f5f3e3d5ffd5b505060405163673e156160e11b81523060048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169250632e1a7d4d9150829063ce7c2ac290602401602060405180830381865afa158015610462573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104869190610527565b6040518263ffffffff1660e01b81526004016104a491815260200190565b5f604051808303815f87803b1580156104bb575f5ffd5b505af11580156104cd573d5f5f3e3d5ffd5b50506040515f925033915047908381818185875af1925050503d805f8114610510576040519150601f19603f3d011682016040523d82523d5f602084013e610515565b606091505b5050905080610522575f5ffd5b505050565b5f60208284031215610537575f5ffd5b5051919050565b8181038181111561055d57634e487b7160e01b5f52601160045260245ffd5b9291505056fea264697066735822122044bbf1f7ec40819b2ae27fa3a210917df2f5fffa5867499bab20425c6710cc7864736f6c63430009000033",
}

// DocGiuaChung is an auto generated Go binding around an Ethereum contract.
type DocGiuaChung struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DocGiuaChung) GetABI() abi.ABI {
	return c.abi
}

// NewDocGiuaChung creates a new instance of DocGiuaChung.
func NewDocGiuaChung() *DocGiuaChung {
	parsed, err := DocGiuaChungMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DocGiuaChung{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DocGiuaChung) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address q, address t) returns()
func (docGiuaChung *DocGiuaChung) PackConstructor(q common.Address, t common.Address) []byte {
	enc, err := docGiuaChung.abi.Pack("", q, t)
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
func (docGiuaChung *DocGiuaChung) PackAttack() []byte {
	enc, err := docGiuaChung.abi.Pack("attack")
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
func (docGiuaChung *DocGiuaChung) TryPackAttack() ([]byte, error) {
	return docGiuaChung.abi.Pack("attack")
}

// PackSeen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd99aa8e2.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function seen() view returns(uint256)
func (docGiuaChung *DocGiuaChung) PackSeen() []byte {
	enc, err := docGiuaChung.abi.Pack("seen")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSeen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd99aa8e2.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function seen() view returns(uint256)
func (docGiuaChung *DocGiuaChung) TryPackSeen() ([]byte, error) {
	return docGiuaChung.abi.Pack("seen")
}

// UnpackSeen is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd99aa8e2.
//
// Solidity: function seen() view returns(uint256)
func (docGiuaChung *DocGiuaChung) UnpackSeen(data []byte) (*big.Int, error) {
	out, err := docGiuaChung.abi.Unpack("seen", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}
