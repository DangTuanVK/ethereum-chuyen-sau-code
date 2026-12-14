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

// ShopMetaData contains all meta data concerning the Shop contract.
var ShopMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"NotForSale\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Paused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sent\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"}],\"name\":\"WrongPayment\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"seller\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"amount\",\"type\":\"uint96\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"price\",\"type\":\"uint96\"}],\"name\":\"Listed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"buyer\",\"type\":\"address\"}],\"name\":\"Sold\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"FEE_PERCENT\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"buy\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"amount\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"price\",\"type\":\"uint96\"}],\"name\":\"list\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"orders\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"seller\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"price\",\"type\":\"uint96\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"amount\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pending\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"p\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "Shop",
	Bin: "0x60a0604052348015600e575f5ffd5b50336080526080516109486100395f395f818161015401528181610219015261065401526109485ff3fe608060405260043610610084575f3560e01c80635eebea20116100575780635eebea20146101185780638da5cb5b14610143578063a85c38ef1461018e578063d96a094a146101e7578063eaf98d23146101fa575f5ffd5b806316c38b3c146100885780633ccfd60b146100a9578063483b4f84146100bd5780635c975abb146100ef575b5f5ffd5b348015610093575f5ffd5b506100a76100a23660046107b1565b61020e565b005b3480156100b4575f5ffd5b506100a7610271565b3480156100c8575f5ffd5b506100dc6100d73660046107fd565b6102ee565b6040519081526020015b60405180910390f35b3480156100fa575f5ffd5b506002546101089060ff1681565b60405190151581526020016100e6565b348015610123575f5ffd5b506100dc61013236600461083d565b60016020525f908152604090205481565b34801561014e575f5ffd5b506101767f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020016100e6565b348015610199575f5ffd5b506101ad6101a8366004610856565b6104b8565b604080516001600160a01b0395861681526001600160601b03948516602082015294909216918401919091521660608201526080016100e6565b6100a76101f5366004610856565b61050a565b348015610205575f5ffd5b506100dc600181565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161461025e5760405163245aecd360e01b81523360048201526024015b60405180910390fd5b6002805460ff1916911515919091179055565b335f81815260016020526040808220805490839055905190929083908381818185875af1925050503d805f81146102c3576040519150601f19603f3d011682016040523d82523d5f602084013e6102c8565b606091505b50509050806102ea576040516312171d8360e31b815260040160405180910390fd5b5050565b6002545f9060ff1615610314576040516313d0ff5960e31b815260040160405180910390fd5b505f805460408051608081018252338082526001600160601b0386811660208085018281526001600160a01b038c81168789018181528d87166060808b0182815260018e018f559d8052995194518816600160a01b9081029585169590951760028d027f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e56381019190915591519c519097169093029a909116999099177f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e564909101558551978852870191909152928501929092529192909183917f5d3b76d208b54a0f27da1a13c47e87ef76ab1f2db5d1907f10d5e492abf59bd6910160405180910390a36040516323b872dd60e01b81523360048201523060248201526001600160601b03841660448201526001600160a01b038516906323b872dd906064016020604051808303815f875af1158015610470573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610494919061086d565b6104b1576040516312171d8360e31b815260040160405180910390fd5b9392505050565b5f81815481106104c6575f80fd5b5f918252602090912060029091020180546001909101546001600160a01b0380831693506001600160601b03600160a01b9384900481169391831692919091041684565b60025460ff161561052e576040516313d0ff5960e31b815260040160405180910390fd5b5f5f828154811061054157610541610888565b5f91825260209182902060408051608081018252600290930290910180546001600160a01b038082168086526001600160601b03600160a01b9384900481169787019790975260019093015490811693850193909352909104909216606082015291506105c457604051630cb5f92160e41b815260048101839052602401610255565b80602001516001600160601b03163414610608576020810151604051630374cb4760e21b81523460048201526001600160601b039091166024820152604401610255565b5f828154811061061a5761061a610888565b5f91825260208220600290910201818155600190810182905560649061064090346108b0565b61064a91906108cd565b6001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000165f908152600160205260408120805492935083929091906106969084906108ec565b909155506106a6905081346108ff565b82516001600160a01b03165f90815260016020526040812080549091906106ce9084906108ec565b9091555050604051339084907fdc0971a41bd3cc3dec88e610438b1a9f0752975bbd80f195baf7b766c0aec03e905f90a36040808301516060840151915163a9059cbb60e01b81523360048201526001600160601b0390921660248301526001600160a01b03169063a9059cbb906044016020604051808303815f875af115801561075b573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061077f919061086d565b61079c576040516312171d8360e31b815260040160405180910390fd5b505050565b80151581146107ae575f5ffd5b50565b5f602082840312156107c1575f5ffd5b81356104b1816107a1565b80356001600160a01b03811681146107e2575f5ffd5b919050565b80356001600160601b03811681146107e2575f5ffd5b5f5f5f6060848603121561080f575f5ffd5b610818846107cc565b9250610826602085016107e7565b9150610834604085016107e7565b90509250925092565b5f6020828403121561084d575f5ffd5b6104b1826107cc565b5f60208284031215610866575f5ffd5b5035919050565b5f6020828403121561087d575f5ffd5b81516104b1816107a1565b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b80820281158282048414176108c7576108c761089c565b92915050565b5f826108e757634e487b7160e01b5f52601260045260245ffd5b500490565b808201808211156108c7576108c761089c565b818103818111156108c7576108c761089c56fea2646970667358221220c57fa74a9251e1bf8d0ac12ba89518ca5e2747bd36b126ff111ecab496f79c5f64736f6c63430009000033",
}

// Shop is an auto generated Go binding around an Ethereum contract.
type Shop struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *Shop) GetABI() abi.ABI {
	return c.abi
}

// NewShop creates a new instance of Shop.
func NewShop() *Shop {
	parsed, err := ShopMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &Shop{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *Shop) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackFEEPERCENT is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeaf98d23.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function FEE_PERCENT() view returns(uint256)
func (shop *Shop) PackFEEPERCENT() []byte {
	enc, err := shop.abi.Pack("FEE_PERCENT")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackFEEPERCENT is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xeaf98d23.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function FEE_PERCENT() view returns(uint256)
func (shop *Shop) TryPackFEEPERCENT() ([]byte, error) {
	return shop.abi.Pack("FEE_PERCENT")
}

// UnpackFEEPERCENT is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xeaf98d23.
//
// Solidity: function FEE_PERCENT() view returns(uint256)
func (shop *Shop) UnpackFEEPERCENT(data []byte) (*big.Int, error) {
	out, err := shop.abi.Unpack("FEE_PERCENT", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackBuy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd96a094a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function buy(uint256 id) payable returns()
func (shop *Shop) PackBuy(id *big.Int) []byte {
	enc, err := shop.abi.Pack("buy", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBuy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd96a094a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function buy(uint256 id) payable returns()
func (shop *Shop) TryPackBuy(id *big.Int) ([]byte, error) {
	return shop.abi.Pack("buy", id)
}

// PackList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x483b4f84.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function list(address token, uint96 amount, uint96 price) returns(uint256 id)
func (shop *Shop) PackList(token common.Address, amount *big.Int, price *big.Int) []byte {
	enc, err := shop.abi.Pack("list", token, amount, price)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackList is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x483b4f84.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function list(address token, uint96 amount, uint96 price) returns(uint256 id)
func (shop *Shop) TryPackList(token common.Address, amount *big.Int, price *big.Int) ([]byte, error) {
	return shop.abi.Pack("list", token, amount, price)
}

// UnpackList is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x483b4f84.
//
// Solidity: function list(address token, uint96 amount, uint96 price) returns(uint256 id)
func (shop *Shop) UnpackList(data []byte) (*big.Int, error) {
	out, err := shop.abi.Unpack("list", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackOrders is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa85c38ef.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function orders(uint256 ) view returns(address seller, uint96 price, address token, uint96 amount)
func (shop *Shop) PackOrders(arg0 *big.Int) []byte {
	enc, err := shop.abi.Pack("orders", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOrders is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa85c38ef.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function orders(uint256 ) view returns(address seller, uint96 price, address token, uint96 amount)
func (shop *Shop) TryPackOrders(arg0 *big.Int) ([]byte, error) {
	return shop.abi.Pack("orders", arg0)
}

// OrdersOutput serves as a container for the return parameters of contract
// method Orders.
type OrdersOutput struct {
	Seller common.Address
	Price  *big.Int
	Token  common.Address
	Amount *big.Int
}

// UnpackOrders is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa85c38ef.
//
// Solidity: function orders(uint256 ) view returns(address seller, uint96 price, address token, uint96 amount)
func (shop *Shop) UnpackOrders(data []byte) (OrdersOutput, error) {
	out, err := shop.abi.Unpack("orders", data)
	outstruct := new(OrdersOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Seller = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Price = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Token = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Amount = abi.ConvertType(out[3], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (shop *Shop) PackOwner() []byte {
	enc, err := shop.abi.Pack("owner")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function owner() view returns(address)
func (shop *Shop) TryPackOwner() ([]byte, error) {
	return shop.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (shop *Shop) UnpackOwner(data []byte) (common.Address, error) {
	out, err := shop.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5c975abb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function paused() view returns(bool)
func (shop *Shop) PackPaused() []byte {
	enc, err := shop.abi.Pack("paused")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5c975abb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function paused() view returns(bool)
func (shop *Shop) TryPackPaused() ([]byte, error) {
	return shop.abi.Pack("paused")
}

// UnpackPaused is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (shop *Shop) UnpackPaused(data []byte) (bool, error) {
	out, err := shop.abi.Unpack("paused", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackPending is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5eebea20.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function pending(address ) view returns(uint256)
func (shop *Shop) PackPending(arg0 common.Address) []byte {
	enc, err := shop.abi.Pack("pending", arg0)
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
func (shop *Shop) TryPackPending(arg0 common.Address) ([]byte, error) {
	return shop.abi.Pack("pending", arg0)
}

// UnpackPending is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5eebea20.
//
// Solidity: function pending(address ) view returns(uint256)
func (shop *Shop) UnpackPending(data []byte) (*big.Int, error) {
	out, err := shop.abi.Unpack("pending", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackSetPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x16c38b3c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setPaused(bool p) returns()
func (shop *Shop) PackSetPaused(p bool) []byte {
	enc, err := shop.abi.Pack("setPaused", p)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetPaused is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x16c38b3c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setPaused(bool p) returns()
func (shop *Shop) TryPackSetPaused(p bool) ([]byte, error) {
	return shop.abi.Pack("setPaused", p)
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x3ccfd60b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw() returns()
func (shop *Shop) PackWithdraw() []byte {
	enc, err := shop.abi.Pack("withdraw")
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
func (shop *Shop) TryPackWithdraw() ([]byte, error) {
	return shop.abi.Pack("withdraw")
}

// ShopListed represents a Listed event raised by the Shop contract.
type ShopListed struct {
	Id     *big.Int
	Seller common.Address
	Token  common.Address
	Amount *big.Int
	Price  *big.Int
	Raw    *types.Log // Blockchain specific contextual infos
}

const ShopListedEventName = "Listed"

// ContractEventName returns the user-defined event name.
func (ShopListed) ContractEventName() string {
	return ShopListedEventName
}

// UnpackListedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Listed(uint256 indexed id, address indexed seller, address token, uint96 amount, uint96 price)
func (shop *Shop) UnpackListedEvent(log *types.Log) (*ShopListed, error) {
	event := "Listed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != shop.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(ShopListed)
	if len(log.Data) > 0 {
		if err := shop.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range shop.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// ShopSold represents a Sold event raised by the Shop contract.
type ShopSold struct {
	Id    *big.Int
	Buyer common.Address
	Raw   *types.Log // Blockchain specific contextual infos
}

const ShopSoldEventName = "Sold"

// ContractEventName returns the user-defined event name.
func (ShopSold) ContractEventName() string {
	return ShopSoldEventName
}

// UnpackSoldEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Sold(uint256 indexed id, address indexed buyer)
func (shop *Shop) UnpackSoldEvent(log *types.Log) (*ShopSold, error) {
	event := "Sold"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != shop.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(ShopSold)
	if len(log.Data) > 0 {
		if err := shop.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range shop.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (shop *Shop) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], shop.abi.Errors["NotForSale"].ID.Bytes()[:4]) {
		return shop.UnpackNotForSaleError(raw[4:])
	}
	if bytes.Equal(raw[:4], shop.abi.Errors["NotOwner"].ID.Bytes()[:4]) {
		return shop.UnpackNotOwnerError(raw[4:])
	}
	if bytes.Equal(raw[:4], shop.abi.Errors["Paused"].ID.Bytes()[:4]) {
		return shop.UnpackPausedError(raw[4:])
	}
	if bytes.Equal(raw[:4], shop.abi.Errors["TransferFailed"].ID.Bytes()[:4]) {
		return shop.UnpackTransferFailedError(raw[4:])
	}
	if bytes.Equal(raw[:4], shop.abi.Errors["WrongPayment"].ID.Bytes()[:4]) {
		return shop.UnpackWrongPaymentError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// ShopNotForSale represents a NotForSale error raised by the Shop contract.
type ShopNotForSale struct {
	Id *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotForSale(uint256 id)
func ShopNotForSaleErrorID() common.Hash {
	return common.HexToHash("0xcb5f921029a99794b7ab7ff4cf9da2391b2a7f36ab9f9fbdd73f9e6e20f8062a")
}

// UnpackNotForSaleError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotForSale(uint256 id)
func (shop *Shop) UnpackNotForSaleError(raw []byte) (*ShopNotForSale, error) {
	out := new(ShopNotForSale)
	if err := shop.abi.UnpackIntoInterface(out, "NotForSale", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ShopNotOwner represents a NotOwner error raised by the Shop contract.
type ShopNotOwner struct {
	Caller common.Address
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotOwner(address caller)
func ShopNotOwnerErrorID() common.Hash {
	return common.HexToHash("0x245aecd3fabbd17d6c3c92dc7f0ab916ea8cbf6fc1862c8b56893090ac3fff4c")
}

// UnpackNotOwnerError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotOwner(address caller)
func (shop *Shop) UnpackNotOwnerError(raw []byte) (*ShopNotOwner, error) {
	out := new(ShopNotOwner)
	if err := shop.abi.UnpackIntoInterface(out, "NotOwner", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ShopPaused represents a Paused error raised by the Shop contract.
type ShopPaused struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error Paused()
func ShopPausedErrorID() common.Hash {
	return common.HexToHash("0x9e87fac88ff661f02d44f95383c817fece4bce600a3dab7a54406878b965e752")
}

// UnpackPausedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error Paused()
func (shop *Shop) UnpackPausedError(raw []byte) (*ShopPaused, error) {
	out := new(ShopPaused)
	if err := shop.abi.UnpackIntoInterface(out, "Paused", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ShopTransferFailed represents a TransferFailed error raised by the Shop contract.
type ShopTransferFailed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TransferFailed()
func ShopTransferFailedErrorID() common.Hash {
	return common.HexToHash("0x90b8ec1877afffd816d05d9b13947f3ff18ec5851c38bad15ec2b710f92391b1")
}

// UnpackTransferFailedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TransferFailed()
func (shop *Shop) UnpackTransferFailedError(raw []byte) (*ShopTransferFailed, error) {
	out := new(ShopTransferFailed)
	if err := shop.abi.UnpackIntoInterface(out, "TransferFailed", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ShopWrongPayment represents a WrongPayment error raised by the Shop contract.
type ShopWrongPayment struct {
	Sent  *big.Int
	Price *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error WrongPayment(uint256 sent, uint256 price)
func ShopWrongPaymentErrorID() common.Hash {
	return common.HexToHash("0x0dd32d1c3ef0af2f42e38a7f633c5c154da0aa1d3a58e8dcd04bcd6fb310ac9d")
}

// UnpackWrongPaymentError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error WrongPayment(uint256 sent, uint256 price)
func (shop *Shop) UnpackWrongPaymentError(raw []byte) (*ShopWrongPayment, error) {
	out := new(ShopWrongPayment)
	if err := shop.abi.UnpackIntoInterface(out, "WrongPayment", raw); err != nil {
		return nil, err
	}
	return out, nil
}
