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

// PhieuThuongMetaData contains all meta data concerning the PhieuThuong contract.
var PhieuThuongMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"b\",\"type\":\"bool\"}],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"p\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"used\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "PhieuThuong",
	Bin: "0x60c06040819052336080526103e738819003908190833981016040819052602491602d565b151560a0526051565b5f60208284031215603c575f5ffd5b81518015158114604a575f5ffd5b9392505050565b60805160a0516103756100725f395f61019f01525f61010001526103755ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c80630d48a77114610038578063b07c411f1461004d575b5f5ffd5b61004b6100463660046102c0565b610083565b005b61006f61005b366004610328565b5f6020819052908152604090205460ff1681565b604051901515815260200160405180910390f35b6040805146602082015230918101919091526001600160a01b03871660608201526080810186905260a081018590525f9060c00160408051601f1981840301815282825280516020918201205f845290830180835281905260ff871691830191909152606082018590526080820184905291506001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169060019060a0016020604051602081039080840390855afa158015610147573d5f5f3e3d5ffd5b505050602060405103516001600160a01b03161461019c5760405162461bcd60e51b815260206004820152600d60248201526c626164207369676e617475726560981b60448201526064015b60405180910390fd5b5f7f00000000000000000000000000000000000000000000000000000000000000006101fa576040805160ff8716602082015290810185905260608101849052608001604051602081830303815290604052805190602001206101fc565b815b5f8181526020819052604090205490915060ff16156102465760405162461bcd60e51b8152600401610193906020808252600490820152631d5cd95960e21b604082015260600190565b5f81815260208190526040808220805460ff19166001179055516001600160a01b038a169089908381818185875af1925050503d805f81146102a3576040519150601f19603f3d011682016040523d82523d5f602084013e6102a8565b606091505b50509050806102b5575f5ffd5b505050505050505050565b5f5f5f5f5f5f60c087890312156102d5575f5ffd5b86356001600160a01b03811681146102eb575f5ffd5b95506020870135945060408701359350606087013560ff8116811461030e575f5ffd5b9598949750929560808101359460a0909101359350915050565b5f60208284031215610338575f5ffd5b503591905056fea26469706673582212208b0882faf33856bf1bce80b2b5bbbb59e5869f346924db28aa1c6954bd41577f64736f6c63430009000033",
}

// PhieuThuong is an auto generated Go binding around an Ethereum contract.
type PhieuThuong struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *PhieuThuong) GetABI() abi.ABI {
	return c.abi
}

// NewPhieuThuong creates a new instance of PhieuThuong.
func NewPhieuThuong() *PhieuThuong {
	parsed, err := PhieuThuongMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &PhieuThuong{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *PhieuThuong) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(bool b) payable returns()
func (phieuThuong *PhieuThuong) PackConstructor(b bool) []byte {
	enc, err := phieuThuong.abi.Pack("", b)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0d48a771.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claim(address to, uint256 v, uint256 id, uint8 p, bytes32 r, bytes32 s) returns()
func (phieuThuong *PhieuThuong) PackClaim(to common.Address, v *big.Int, id *big.Int, p uint8, r [32]byte, s [32]byte) []byte {
	enc, err := phieuThuong.abi.Pack("claim", to, v, id, p, r, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaim is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0d48a771.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claim(address to, uint256 v, uint256 id, uint8 p, bytes32 r, bytes32 s) returns()
func (phieuThuong *PhieuThuong) TryPackClaim(to common.Address, v *big.Int, id *big.Int, p uint8, r [32]byte, s [32]byte) ([]byte, error) {
	return phieuThuong.abi.Pack("claim", to, v, id, p, r, s)
}

// PackUsed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb07c411f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function used(bytes32 ) view returns(bool)
func (phieuThuong *PhieuThuong) PackUsed(arg0 [32]byte) []byte {
	enc, err := phieuThuong.abi.Pack("used", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackUsed is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb07c411f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function used(bytes32 ) view returns(bool)
func (phieuThuong *PhieuThuong) TryPackUsed(arg0 [32]byte) ([]byte, error) {
	return phieuThuong.abi.Pack("used", arg0)
}

// UnpackUsed is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb07c411f.
//
// Solidity: function used(bytes32 ) view returns(bool)
func (phieuThuong *PhieuThuong) UnpackUsed(data []byte) (bool, error) {
	out, err := phieuThuong.abi.Unpack("used", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}
