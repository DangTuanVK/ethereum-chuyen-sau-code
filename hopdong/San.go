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

// SanMetaData contains all meta data concerning the San contract.
var SanMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIToken20\",\"name\":\"t\",\"type\":\"address\"}],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"got\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"want\",\"type\":\"uint256\"}],\"name\":\"TooLittle\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minOut\",\"type\":\"uint256\"}],\"name\":\"buy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"out\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"eth\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tok\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minOut\",\"type\":\"uint256\"}],\"name\":\"sell\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"out\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractIToken20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "San",
	Bin: "0x60a06040526040516105cf3803806105cf83398101604081905261002291610033565b6001600160a01b0316608052610060565b5f60208284031215610043575f5ffd5b81516001600160a01b0381168114610059575f5ffd5b9392505050565b60805161054361008c5f395f818160c10152818161011e0152818161022d01526103a101526105435ff3fe60806040526004361061003e575f3560e01c806375172a8b14610042578063d79875eb14610070578063d96a094a1461009d578063fc0c546a146100b0575b5f5ffd5b34801561004d575f5ffd5b506100566100fb565b604080519283526020830191909152015b60405180910390f35b34801561007b575f5ffd5b5061008f61008a366004610423565b61018f565b604051908152602001610067565b61008f6100ab366004610443565b610302565b3480156100bb575f5ffd5b506100e37f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610067565b6040516370a0823160e01b81523060048201525f90819047906001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016906370a0823190602401602060405180830381865afa158015610163573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610187919061045a565b915091509091565b5f5f5f61019a6100fb565b90925090505f6101ac866103e5610485565b9050806101bb836103e8610485565b6101c591906104a2565b6101cf8285610485565b6101d991906104b5565b93508484101561020b5760405163618bc7c960e01b815260048101859052602481018690526044015b60405180910390fd5b6040516323b872dd60e01b8152336004820152306024820152604481018790527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906323b872dd906064016020604051808303815f875af115801561027b573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061029f91906104d4565b6102a7575f5ffd5b6040515f90339086908381818185875af1925050503d805f81146102e6576040519150601f19603f3d011682016040523d82523d5f602084013e6102eb565b606091505b50509050806102f8575f5ffd5b5050505092915050565b5f5f5f61030d6100fb565b909250905061031c34836104fa565b91505f61032b346103e5610485565b90508061033a846103e8610485565b61034491906104a2565b61034e8284610485565b61035891906104b5565b9350848410156103855760405163618bc7c960e01b81526004810185905260248101869052604401610202565b60405163a9059cbb60e01b8152336004820152602481018590527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a9059cbb906044016020604051808303815f875af11580156103ef573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061041391906104d4565b61041b575f5ffd5b505050919050565b5f5f60408385031215610434575f5ffd5b50508035926020909101359150565b5f60208284031215610453575f5ffd5b5035919050565b5f6020828403121561046a575f5ffd5b5051919050565b634e487b7160e01b5f52601160045260245ffd5b808202811582820484141761049c5761049c610471565b92915050565b8082018082111561049c5761049c610471565b5f826104cf57634e487b7160e01b5f52601260045260245ffd5b500490565b5f602082840312156104e4575f5ffd5b815180151581146104f3575f5ffd5b9392505050565b8181038181111561049c5761049c61047156fea264697066735822122027a3d618851e2bcdc6afce3d635db8b5759eb19a94d67f54ae24484d166175a164736f6c63430009000033",
}

// San is an auto generated Go binding around an Ethereum contract.
type San struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *San) GetABI() abi.ABI {
	return c.abi
}

// NewSan creates a new instance of San.
func NewSan() *San {
	parsed, err := SanMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &San{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *San) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address t) payable returns()
func (san *San) PackConstructor(t common.Address) []byte {
	enc, err := san.abi.Pack("", t)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackBuy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd96a094a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function buy(uint256 minOut) payable returns(uint256 out)
func (san *San) PackBuy(minOut *big.Int) []byte {
	enc, err := san.abi.Pack("buy", minOut)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBuy is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd96a094a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function buy(uint256 minOut) payable returns(uint256 out)
func (san *San) TryPackBuy(minOut *big.Int) ([]byte, error) {
	return san.abi.Pack("buy", minOut)
}

// UnpackBuy is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd96a094a.
//
// Solidity: function buy(uint256 minOut) payable returns(uint256 out)
func (san *San) UnpackBuy(data []byte) (*big.Int, error) {
	out, err := san.abi.Unpack("buy", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackReserves is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x75172a8b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reserves() view returns(uint256 eth, uint256 tok)
func (san *San) PackReserves() []byte {
	enc, err := san.abi.Pack("reserves")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReserves is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x75172a8b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reserves() view returns(uint256 eth, uint256 tok)
func (san *San) TryPackReserves() ([]byte, error) {
	return san.abi.Pack("reserves")
}

// ReservesOutput serves as a container for the return parameters of contract
// method Reserves.
type ReservesOutput struct {
	Eth *big.Int
	Tok *big.Int
}

// UnpackReserves is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x75172a8b.
//
// Solidity: function reserves() view returns(uint256 eth, uint256 tok)
func (san *San) UnpackReserves(data []byte) (ReservesOutput, error) {
	out, err := san.abi.Unpack("reserves", data)
	outstruct := new(ReservesOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Eth = abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	outstruct.Tok = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackSell is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd79875eb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function sell(uint256 amount, uint256 minOut) returns(uint256 out)
func (san *San) PackSell(amount *big.Int, minOut *big.Int) []byte {
	enc, err := san.abi.Pack("sell", amount, minOut)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSell is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd79875eb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function sell(uint256 amount, uint256 minOut) returns(uint256 out)
func (san *San) TryPackSell(amount *big.Int, minOut *big.Int) ([]byte, error) {
	return san.abi.Pack("sell", amount, minOut)
}

// UnpackSell is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd79875eb.
//
// Solidity: function sell(uint256 amount, uint256 minOut) returns(uint256 out)
func (san *San) UnpackSell(data []byte) (*big.Int, error) {
	out, err := san.abi.Unpack("sell", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfc0c546a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function token() view returns(address)
func (san *San) PackToken() []byte {
	enc, err := san.abi.Pack("token")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackToken is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xfc0c546a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function token() view returns(address)
func (san *San) TryPackToken() ([]byte, error) {
	return san.abi.Pack("token")
}

// UnpackToken is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (san *San) UnpackToken(data []byte) (common.Address, error) {
	out, err := san.abi.Unpack("token", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (san *San) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], san.abi.Errors["TooLittle"].ID.Bytes()[:4]) {
		return san.UnpackTooLittleError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// SanTooLittle represents a TooLittle error raised by the San contract.
type SanTooLittle struct {
	Got  *big.Int
	Want *big.Int
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TooLittle(uint256 got, uint256 want)
func SanTooLittleErrorID() common.Hash {
	return common.HexToHash("0x618bc7c9c5c14b24deb4dc32351517affd27e0eb5e8e859add5a0ba0e7965e56")
}

// UnpackTooLittleError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TooLittle(uint256 got, uint256 want)
func (san *San) UnpackTooLittleError(raw []byte) (*SanTooLittle, error) {
	out := new(SanTooLittle)
	if err := san.abi.UnpackIntoInterface(out, "TooLittle", raw); err != nil {
		return nil, err
	}
	return out, nil
}
