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

// DauGiaDungMetaData contains all meta data concerning the DauGiaDung contract.
var DauGiaDungMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"bid\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"cancel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"close\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"duration\",\"type\":\"uint64\"}],\"name\":\"open\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pending\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"phien\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"seller\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"end\",\"type\":\"uint64\"},{\"internalType\":\"address\",\"name\":\"bidder\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"bid\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "DauGiaDung",
	Bin: "0x6080604052348015600e575f5ffd5b506106e48061001c5f395ff3fe60806040526004361061006e575f3560e01c80633ccfd60b1161004c5780633ccfd60b1461011f57806340e58ee514610133578063454a2ab3146101525780635eebea2014610165575f5ffd5b8063096877e4146100725780630aebeb4e146100d15780633be3ebb0146100f2575b5f5ffd5b34801561007d575f5ffd5b5061009161008c3660046105d5565b610190565b604080516001600160a01b03958616815267ffffffffffffffff949094166020850152919093169082015260608101919091526080015b60405180910390f35b3480156100dc575f5ffd5b506100f06100eb3660046105d5565b6101e2565b005b3480156100fd575f5ffd5b5061011161010c3660046105ec565b6102d5565b6040519081526020016100c8565b34801561012a575f5ffd5b506100f061039e565b34801561013e575f5ffd5b506100f061014d3660046105d5565b610438565b6100f06101603660046105d5565b6104d5565b348015610170575f5ffd5b5061011161017f36600461061a565b60016020525f908152604090205481565b5f818154811061019e575f80fd5b5f9182526020909120600390910201805460018201546002909201546001600160a01b038083169450600160a01b90920467ffffffffffffffff1692919091169084565b5f5f82815481106101f5576101f5610640565b5f91825260209091206003909102018054909150600160a01b900467ffffffffffffffff1642101561025a5760405162461bcd60e51b81526020600482015260096024820152681b9bdd08195b99195960ba1b60448201526064015b60405180910390fd5b600281015481546001600160a01b03165f9081526001602052604081208054909190610287908490610668565b90915550505f80548390811061029f5761029f610640565b5f9182526020822060039091020180546001600160e01b03191681556001810180546001600160a01b0319169055600201555050565b5f5f6040518060800160405280336001600160a01b0316815260200184426102fd919061067b565b67ffffffffffffffff90811682525f602080840182905260409384018290528554600181810188559683528183208651600390920201805492870151909416600160a01b026001600160e01b03199092166001600160a01b0391821617919091178355928401518286018054919094166001600160a01b0319919091161790925560609092015160029092019190915554610398919061069b565b92915050565b335f81815260016020526040808220805490839055905190929083908381818185875af1925050503d805f81146103f0576040519150601f19603f3d011682016040523d82523d5f602084013e6103f5565b606091505b50509050806104345760405162461bcd60e51b815260206004820152600b60248201526a1cd95b990819985a5b195960aa1b6044820152606401610251565b5050565b5f5f828154811061044b5761044b610640565b5f918252602090912060039091020180549091506001600160a01b031633146104a35760405162461bcd60e51b815260206004820152600a6024820152693737ba1039b2b63632b960b11b6044820152606401610251565b60028101546001808301546001600160a01b03165f908152602091909152604081208054909190610287908490610668565b5f5f82815481106104e8576104e8610640565b5f91825260209091206003909102018054909150600160a01b900467ffffffffffffffff1642106105435760405162461bcd60e51b8152602060048201526005602482015264195b99195960da1b6044820152606401610251565b806002015434116105805760405162461bcd60e51b8152602060048201526007602482015266746f6f206c6f7760c81b6044820152606401610251565b60028101546001808301546001600160a01b03165f9081526020919091526040812080549091906105b2908490610668565b90915550506001810180546001600160a01b031916331790553460029091015550565b5f602082840312156105e5575f5ffd5b5035919050565b5f602082840312156105fc575f5ffd5b813567ffffffffffffffff81168114610613575f5ffd5b9392505050565b5f6020828403121561062a575f5ffd5b81356001600160a01b0381168114610613575f5ffd5b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b8082018082111561039857610398610654565b67ffffffffffffffff818116838216019081111561039857610398610654565b818103818111156103985761039861065456fea26469706673582212204e263f1dd2e94d9af6470f9d7e7bb0625c8273b0546d660ce4b1f7ba237856a264736f6c63430009000033",
}

// DauGiaDung is an auto generated Go binding around an Ethereum contract.
type DauGiaDung struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *DauGiaDung) GetABI() abi.ABI {
	return c.abi
}

// NewDauGiaDung creates a new instance of DauGiaDung.
func NewDauGiaDung() *DauGiaDung {
	parsed, err := DauGiaDungMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &DauGiaDung{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *DauGiaDung) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x454a2ab3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function bid(uint256 id) payable returns()
func (dauGiaDung *DauGiaDung) PackBid(id *big.Int) []byte {
	enc, err := dauGiaDung.abi.Pack("bid", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x454a2ab3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function bid(uint256 id) payable returns()
func (dauGiaDung *DauGiaDung) TryPackBid(id *big.Int) ([]byte, error) {
	return dauGiaDung.abi.Pack("bid", id)
}

// PackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40e58ee5.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function cancel(uint256 id) returns()
func (dauGiaDung *DauGiaDung) PackCancel(id *big.Int) []byte {
	enc, err := dauGiaDung.abi.Pack("cancel", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCancel is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40e58ee5.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function cancel(uint256 id) returns()
func (dauGiaDung *DauGiaDung) TryPackCancel(id *big.Int) ([]byte, error) {
	return dauGiaDung.abi.Pack("cancel", id)
}

// PackClose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0aebeb4e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function close(uint256 id) returns()
func (dauGiaDung *DauGiaDung) PackClose(id *big.Int) []byte {
	enc, err := dauGiaDung.abi.Pack("close", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClose is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0aebeb4e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function close(uint256 id) returns()
func (dauGiaDung *DauGiaDung) TryPackClose(id *big.Int) ([]byte, error) {
	return dauGiaDung.abi.Pack("close", id)
}

// PackOpen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3be3ebb0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function open(uint64 duration) returns(uint256 id)
func (dauGiaDung *DauGiaDung) PackOpen(duration uint64) []byte {
	enc, err := dauGiaDung.abi.Pack("open", duration)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOpen is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3be3ebb0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function open(uint64 duration) returns(uint256 id)
func (dauGiaDung *DauGiaDung) TryPackOpen(duration uint64) ([]byte, error) {
	return dauGiaDung.abi.Pack("open", duration)
}

// UnpackOpen is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x3be3ebb0.
//
// Solidity: function open(uint64 duration) returns(uint256 id)
func (dauGiaDung *DauGiaDung) UnpackOpen(data []byte) (*big.Int, error) {
	out, err := dauGiaDung.abi.Unpack("open", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPending is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5eebea20.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pending(address ) view returns(uint256)
func (dauGiaDung *DauGiaDung) PackPending(arg0 common.Address) []byte {
	enc, err := dauGiaDung.abi.Pack("pending", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPending is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5eebea20.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function pending(address ) view returns(uint256)
func (dauGiaDung *DauGiaDung) TryPackPending(arg0 common.Address) ([]byte, error) {
	return dauGiaDung.abi.Pack("pending", arg0)
}

// UnpackPending is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5eebea20.
//
// Solidity: function pending(address ) view returns(uint256)
func (dauGiaDung *DauGiaDung) UnpackPending(data []byte) (*big.Int, error) {
	out, err := dauGiaDung.abi.Unpack("pending", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPhien is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x096877e4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function phien(uint256 ) view returns(address seller, uint64 end, address bidder, uint256 bid)
func (dauGiaDung *DauGiaDung) PackPhien(arg0 *big.Int) []byte {
	enc, err := dauGiaDung.abi.Pack("phien", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPhien is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x096877e4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function phien(uint256 ) view returns(address seller, uint64 end, address bidder, uint256 bid)
func (dauGiaDung *DauGiaDung) TryPackPhien(arg0 *big.Int) ([]byte, error) {
	return dauGiaDung.abi.Pack("phien", arg0)
}

// PhienOutput serves as a container for the return parameters of contract
// method Phien.
type PhienOutput struct {
	Seller common.Address
	End    uint64
	Bidder common.Address
	Bid    *big.Int
}

// UnpackPhien is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x096877e4.
//
// Solidity: function phien(uint256 ) view returns(address seller, uint64 end, address bidder, uint256 bid)
func (dauGiaDung *DauGiaDung) UnpackPhien(data []byte) (PhienOutput, error) {
	out, err := dauGiaDung.abi.Unpack("phien", data)
	outstruct := new(PhienOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Seller = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.End = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Bidder = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Bid = abi.ConvertType(out[3], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw() returns()
func (dauGiaDung *DauGiaDung) PackWithdraw() []byte {
	enc, err := dauGiaDung.abi.Pack("withdraw")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdraw() returns()
func (dauGiaDung *DauGiaDung) TryPackWithdraw() ([]byte, error) {
	return dauGiaDung.abi.Pack("withdraw")
}
