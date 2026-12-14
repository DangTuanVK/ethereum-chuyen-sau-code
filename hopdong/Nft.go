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

// NftMetaData contains all meta data concerning the Nft contract.
var NftMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"NotAllowed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "Nft",
	Bin: "0x6080604052348015600e575f5ffd5b506105078061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610060575f3560e01c8063081812fc14610064578063095ea7b3146100a957806323b872dd146100be5780636352211e146100d157806370a08231146100f9578063a0712d6814610126575b5f5ffd5b61008c6100723660046103dd565b60026020525f90815260409020546001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b6100bc6100b736600461040f565b610139565b005b6100bc6100cc366004610437565b6101c7565b61008c6100df3660046103dd565b5f602081905290815260409020546001600160a01b031681565b610118610107366004610471565b60016020525f908152604090205481565b6040519081526020016100a0565b6100bc6101343660046103dd565b610336565b5f818152602081905260409020546001600160a01b0316331461016f57604051631eb49d6d60e11b815260040160405180910390fd5b5f8181526002602052604080822080546001600160a01b0319166001600160a01b0386169081179091559051839233917f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9259190a45050565b5f818152602081905260409020546001600160a01b03908116908416811415806101f857506001600160a01b038316155b1561021657604051631eb49d6d60e11b815260040160405180910390fd5b336001600160a01b0382161480159061024557505f828152600260205260409020546001600160a01b03163314155b1561026357604051631eb49d6d60e11b815260040160405180910390fd5b5f82815260026020908152604080832080546001600160a01b03191690556001600160a01b038716835260019182905282208054919290916102a69084906104a5565b90915550506001600160a01b0383165f90815260016020819052604082208054919290916102d59084906104be565b90915550505f8281526020819052604080822080546001600160a01b0319166001600160a01b0387811691821790925591518593918816917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef91a450505050565b5f818152602081905260409020546001600160a01b03161561036b57604051631eb49d6d60e11b815260040160405180910390fd5b5f8181526020818152604080832080546001600160a01b03191633908117909155835260019182905282208054919290916103a79084906104be565b9091555050604051819033905f907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef908290a450565b5f602082840312156103ed575f5ffd5b5035919050565b80356001600160a01b038116811461040a575f5ffd5b919050565b5f5f60408385031215610420575f5ffd5b610429836103f4565b946020939093013593505050565b5f5f5f60608486031215610449575f5ffd5b610452846103f4565b9250610460602085016103f4565b929592945050506040919091013590565b5f60208284031215610481575f5ffd5b61048a826103f4565b9392505050565b634e487b7160e01b5f52601160045260245ffd5b818103818111156104b8576104b8610491565b92915050565b808201808211156104b8576104b861049156fea26469706673582212203e7ac5fa16e48dafa73771e35527fcb8ec41a871b300d918db3dddbd990f1c2664736f6c63430009000033",
}

// Nft is an auto generated Go binding around an Ethereum contract.
type Nft struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *Nft) GetABI() abi.ABI {
	return c.abi
}

// NewNft creates a new instance of Nft.
func NewNft() *Nft {
	parsed, err := NftMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &Nft{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *Nft) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function approve(address to, uint256 id) returns()
func (nft *Nft) PackApprove(to common.Address, id *big.Int) []byte {
	enc, err := nft.abi.Pack("approve", to, id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function approve(address to, uint256 id) returns()
func (nft *Nft) TryPackApprove(to common.Address, id *big.Int) ([]byte, error) {
	return nft.abi.Pack("approve", to, id)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (nft *Nft) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := nft.abi.Pack("balanceOf", arg0)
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
func (nft *Nft) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return nft.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (nft *Nft) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := nft.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetApproved is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x081812fc.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getApproved(uint256 ) view returns(address)
func (nft *Nft) PackGetApproved(arg0 *big.Int) []byte {
	enc, err := nft.abi.Pack("getApproved", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetApproved is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x081812fc.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getApproved(uint256 ) view returns(address)
func (nft *Nft) TryPackGetApproved(arg0 *big.Int) ([]byte, error) {
	return nft.abi.Pack("getApproved", arg0)
}

// UnpackGetApproved is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x081812fc.
//
// Solidity: function getApproved(uint256 ) view returns(address)
func (nft *Nft) UnpackGetApproved(data []byte) (common.Address, error) {
	out, err := nft.abi.Unpack("getApproved", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa0712d68.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function mint(uint256 id) returns()
func (nft *Nft) PackMint(id *big.Int) []byte {
	enc, err := nft.abi.Pack("mint", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa0712d68.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function mint(uint256 id) returns()
func (nft *Nft) TryPackMint(id *big.Int) ([]byte, error) {
	return nft.abi.Pack("mint", id)
}

// PackOwnerOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6352211e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function ownerOf(uint256 ) view returns(address)
func (nft *Nft) PackOwnerOf(arg0 *big.Int) []byte {
	enc, err := nft.abi.Pack("ownerOf", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackOwnerOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x6352211e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function ownerOf(uint256 ) view returns(address)
func (nft *Nft) TryPackOwnerOf(arg0 *big.Int) ([]byte, error) {
	return nft.abi.Pack("ownerOf", arg0)
}

// UnpackOwnerOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x6352211e.
//
// Solidity: function ownerOf(uint256 ) view returns(address)
func (nft *Nft) UnpackOwnerOf(data []byte) (common.Address, error) {
	out, err := nft.abi.Unpack("ownerOf", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferFrom(address from, address to, uint256 id) returns()
func (nft *Nft) PackTransferFrom(from common.Address, to common.Address, id *big.Int) []byte {
	enc, err := nft.abi.Pack("transferFrom", from, to, id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferFrom(address from, address to, uint256 id) returns()
func (nft *Nft) TryPackTransferFrom(from common.Address, to common.Address, id *big.Int) ([]byte, error) {
	return nft.abi.Pack("transferFrom", from, to, id)
}

// NftApproval represents a Approval event raised by the Nft contract.
type NftApproval struct {
	Owner    common.Address
	Approved common.Address
	TokenId  *big.Int
	Raw      *types.Log // Blockchain specific contextual infos
}

const NftApprovalEventName = "Approval"

// ContractEventName returns the user-defined event name.
func (NftApproval) ContractEventName() string {
	return NftApprovalEventName
}

// UnpackApprovalEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (nft *Nft) UnpackApprovalEvent(log *types.Log) (*NftApproval, error) {
	event := "Approval"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nft.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NftApproval)
	if len(log.Data) > 0 {
		if err := nft.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nft.abi.Events[event].Inputs {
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

// NftTransfer represents a Transfer event raised by the Nft contract.
type NftTransfer struct {
	From    common.Address
	To      common.Address
	TokenId *big.Int
	Raw     *types.Log // Blockchain specific contextual infos
}

const NftTransferEventName = "Transfer"

// ContractEventName returns the user-defined event name.
func (NftTransfer) ContractEventName() string {
	return NftTransferEventName
}

// UnpackTransferEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (nft *Nft) UnpackTransferEvent(log *types.Log) (*NftTransfer, error) {
	event := "Transfer"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != nft.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(NftTransfer)
	if len(log.Data) > 0 {
		if err := nft.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range nft.abi.Events[event].Inputs {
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
func (nft *Nft) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], nft.abi.Errors["NotAllowed"].ID.Bytes()[:4]) {
		return nft.UnpackNotAllowedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// NftNotAllowed represents a NotAllowed error raised by the Nft contract.
type NftNotAllowed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotAllowed()
func NftNotAllowedErrorID() common.Hash {
	return common.HexToHash("0x3d693ada2b7d6a2edee20ea0cf19d7267a84cc4ae96aafe9d465faf4dde58518")
}

// UnpackNotAllowedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotAllowed()
func (nft *Nft) UnpackNotAllowedError(raw []byte) (*NftNotAllowed, error) {
	out := new(NftNotAllowed)
	if err := nft.abi.UnpackIntoInterface(out, "NotAllowed", raw); err != nil {
		return nil, err
	}
	return out, nil
}
