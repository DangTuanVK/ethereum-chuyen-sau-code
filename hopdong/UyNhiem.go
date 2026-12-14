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

// UyNhiemMetaData contains all meta data concerning the UyNhiem contract.
var UyNhiemMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"impl\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"}]",
	ID:  "UyNhiem",
	Bin: "0x6080604052348015600e575f5ffd5b50604051610136380380610136833981016040819052602b916087565b7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc8190556040516001600160a01b038216907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b905f90a25060b2565b5f602082840312156096575f5ffd5b81516001600160a01b038116811460ab575f5ffd5b9392505050565b6078806100be5f395ff3fe6080604052365f5f375f5f365f7f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc545af43d5f5f3e808015603e573d5ff35b3d5ffdfea2646970667358221220c14b37c9340cf4a9d31cf0ca353881654b44471073dc03d1b1e6bcbe794925ed64736f6c63430009000033",
}

// UyNhiem is an auto generated Go binding around an Ethereum contract.
type UyNhiem struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *UyNhiem) GetABI() abi.ABI {
	return c.abi
}

// NewUyNhiem creates a new instance of UyNhiem.
func NewUyNhiem() *UyNhiem {
	parsed, err := UyNhiemMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &UyNhiem{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *UyNhiem) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address impl) returns()
func (uyNhiem *UyNhiem) PackConstructor(impl common.Address) []byte {
	enc, err := uyNhiem.abi.Pack("", impl)
	if err != nil {
		panic(err)
	}
	return enc
}

// UyNhiemUpgraded represents a Upgraded event raised by the UyNhiem contract.
type UyNhiemUpgraded struct {
	Implementation common.Address
	Raw            *types.Log // Blockchain specific contextual infos
}

const UyNhiemUpgradedEventName = "Upgraded"

// ContractEventName returns the user-defined event name.
func (UyNhiemUpgraded) ContractEventName() string {
	return UyNhiemUpgradedEventName
}

// UnpackUpgradedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Upgraded(address indexed implementation)
func (uyNhiem *UyNhiem) UnpackUpgradedEvent(log *types.Log) (*UyNhiemUpgraded, error) {
	event := "Upgraded"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != uyNhiem.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(UyNhiemUpgraded)
	if len(log.Data) > 0 {
		if err := uyNhiem.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range uyNhiem.abi.Events[event].Inputs {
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
