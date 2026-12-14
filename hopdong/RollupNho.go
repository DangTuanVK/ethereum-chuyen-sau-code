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

// RollupNhoMetaData contains all meta data concerning the RollupNho contract.
var RollupNhoMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"BadProof\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Done\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoBlob\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TooEarly\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"blobHash\",\"type\":\"bytes32\"}],\"name\":\"Batch\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"PERIOD\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"lo\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"blobHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"time\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"reject\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"y\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"commitment\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"proof\",\"type\":\"bytes\"}],\"name\":\"submit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"addresspayable\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"path\",\"type\":\"bytes32[]\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"withdrawn\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RollupNho",
	Bin: "0x60a0604052336080523480156012575f5ffd5b506080516109e861002b5f395f61065f01526109e85ff3fe60806040526004361061006e575f3560e01c80637789b2791161004c5780637789b27914610124578063b4d1d79514610143578063b8adaa1114610171578063d0e30db0146100df575f5ffd5b806302a242da14610072578063259c358d146100c05780632d82d519146100e1575b5f5ffd5b34801561007d575f5ffd5b506100ab61008c36600461072a565b600160209081525f928352604080842090915290825290205460ff1681565b60405190151581526020015b60405180910390f35b3480156100cb575f5ffd5b506100df6100da36600461074a565b610190565b005b3480156100ec575f5ffd5b506101006100fb3660046107f2565b6103e7565b6040805193845260208401929092526001600160401b0316908201526060016100b7565b34801561012f575f5ffd5b506100df61013e36600461084d565b610420565b34801561014e575f5ffd5b5061015962093a8081565b6040516001600160401b0390911681526020016100b7565b34801561017c575f5ffd5b506100df61018b3660046107f2565b610654565b62093a805f87815481106101a6576101a66108cd565b5f9182526020909120600260039092020101546101cc91906001600160401b03166108f5565b6001600160401b03164210156101f55760405163085de62560e01b815260040160405180910390fd5b5f86815260016020908152604080832088845290915290205460ff161561022f576040516327e7ed0d60e21b815260040160405180910390fd5b6040805160208082018890526001600160a01b03871682840152606080830187905283518084039091018152608090920190925280519101205f5b8281101561032157600187821c16156102cc5783838281811061028f5761028f6108cd565b90506020020135826040516020016102b1929190918252602082015260400190565b60405160208183030381529060405280519060200120610317565b818484838181106102df576102df6108cd565b90506020020135604051602001610300929190918252602082015260400190565b604051602081830303815290604052805190602001205b915060010161026a565b505f8781548110610334576103346108cd565b905f5260205f2090600302015f0154811461036257604051637ca55c7760e01b815260040160405180910390fd5b5f8781526001602081815260408084208a8552909152808320805460ff1916909217909155516001600160a01b0387169086908381818185875af1925050503d805f81146103cb576040519150601f19603f3d011682016040523d82523d5f602084013e6103d0565b606091505b50509050806103dd575f5ffd5b5050505050505050565b5f81815481106103f5575f80fd5b5f9182526020909120600390910201805460018201546002909201549092506001600160401b031683565b5f804990819003610444576040516375963dc760e11b815260040160405180910390fd5b5f7f73eda753299d7d483339d80809a1d80553bda402fffe5bfeffffffff000000018289604051602001610482929190918252602082015260400190565b604051602081830303815290604052805190602001205f1c6104a4919061091a565b6040519091505f90600a906104c990859085908c908c908c908c908c90602001610939565b60408051601f19818403018152908290526104e391610975565b5f60405180830381855afa9150503d805f811461051b576040519150601f19603f3d011682016040523d82523d5f602084013e610520565b606091505b505090508061054257604051637ca55c7760e01b815260040160405180910390fd5b604080516060810182528a815260208101858152426001600160401b039081169383019384525f80546001808201835582805294517f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e56360039092029182015592517f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e56484015593517f290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e565909201805467ffffffffffffffff1916929091169190911790559054610610919061098b565b604080518b8152602081018690527f52122938e7c8e335e326b5ec8ce8d365c9649f03b9c094f645a8bcd7226800ca910160405180910390a2505050505050505050565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480156106cf575062093a805f828154811061069d5761069d6108cd565b5f9182526020909120600260039092020101546106c391906001600160401b03166108f5565b6001600160401b031642105b6106d7575f5ffd5b5f54811015610727575f8054806106f0576106f061099e565b5f8281526020812060035f19909301928302018181556001810191909155600201805467ffffffffffffffff1916905590556106d7565b50565b5f5f6040838503121561073b575f5ffd5b50508035926020909101359150565b5f5f5f5f5f5f60a0878903121561075f575f5ffd5b863595506020870135945060408701356001600160a01b0381168114610783575f5ffd5b93506060870135925060808701356001600160401b038111156107a4575f5ffd5b8701601f810189136107b4575f5ffd5b80356001600160401b038111156107c9575f5ffd5b8960208260051b84010111156107dd575f5ffd5b60208201935080925050509295509295509295565b5f60208284031215610802575f5ffd5b5035919050565b5f5f83601f840112610819575f5ffd5b5081356001600160401b0381111561082f575f5ffd5b602083019150836020828501011115610846575f5ffd5b9250929050565b5f5f5f5f5f5f60808789031215610862575f5ffd5b863595506020870135945060408701356001600160401b03811115610885575f5ffd5b61089189828a01610809565b90955093505060608701356001600160401b038111156108af575f5ffd5b6108bb89828a01610809565b979a9699509497509295939492505050565b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b6001600160401b038181168382160190811115610914576109146108e1565b92915050565b5f8261093457634e487b7160e01b5f52601260045260245ffd5b500690565b878152866020820152856040820152838560608301375f848201606081015f815284868237505f93016060019283525090979650505050505050565b5f82518060208501845e5f920191825250919050565b81810381811115610914576109146108e1565b634e487b7160e01b5f52603160045260245ffdfea2646970667358221220ae3f25e656e093ef1230bcad3fc987371f0c3cc917daad5e4abc519ac1c2a10a64736f6c63430009000033",
}

// RollupNho is an auto generated Go binding around an Ethereum contract.
type RollupNho struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RollupNho) GetABI() abi.ABI {
	return c.abi
}

// NewRollupNho creates a new instance of RollupNho.
func NewRollupNho() *RollupNho {
	parsed, err := RollupNhoMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RollupNho{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RollupNho) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackPERIOD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb4d1d795.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function PERIOD() view returns(uint64)
func (rollupNho *RollupNho) PackPERIOD() []byte {
	enc, err := rollupNho.abi.Pack("PERIOD")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPERIOD is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb4d1d795.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function PERIOD() view returns(uint64)
func (rollupNho *RollupNho) TryPackPERIOD() ([]byte, error) {
	return rollupNho.abi.Pack("PERIOD")
}

// UnpackPERIOD is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb4d1d795.
//
// Solidity: function PERIOD() view returns(uint64)
func (rollupNho *RollupNho) UnpackPERIOD(data []byte) (uint64, error) {
	out, err := rollupNho.abi.Unpack("PERIOD", data)
	if err != nil {
		return *new(uint64), err
	}
	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)
	return out0, nil
}

// PackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function deposit() payable returns()
func (rollupNho *RollupNho) PackDeposit() []byte {
	enc, err := rollupNho.abi.Pack("deposit")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDeposit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd0e30db0.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function deposit() payable returns()
func (rollupNho *RollupNho) TryPackDeposit() ([]byte, error) {
	return rollupNho.abi.Pack("deposit")
}

// PackLo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2d82d519.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function lo(uint256 ) view returns(bytes32 root, bytes32 blobHash, uint64 time)
func (rollupNho *RollupNho) PackLo(arg0 *big.Int) []byte {
	enc, err := rollupNho.abi.Pack("lo", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackLo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2d82d519.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function lo(uint256 ) view returns(bytes32 root, bytes32 blobHash, uint64 time)
func (rollupNho *RollupNho) TryPackLo(arg0 *big.Int) ([]byte, error) {
	return rollupNho.abi.Pack("lo", arg0)
}

// LoOutput serves as a container for the return parameters of contract
// method Lo.
type LoOutput struct {
	Root     [32]byte
	BlobHash [32]byte
	Time     uint64
}

// UnpackLo is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2d82d519.
//
// Solidity: function lo(uint256 ) view returns(bytes32 root, bytes32 blobHash, uint64 time)
func (rollupNho *RollupNho) UnpackLo(data []byte) (LoOutput, error) {
	out, err := rollupNho.abi.Unpack("lo", data)
	outstruct := new(LoOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Root = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.BlobHash = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.Time = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	return *outstruct, nil
}

// PackReject is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb8adaa11.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function reject(uint256 id) returns()
func (rollupNho *RollupNho) PackReject(id *big.Int) []byte {
	enc, err := rollupNho.abi.Pack("reject", id)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackReject is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb8adaa11.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function reject(uint256 id) returns()
func (rollupNho *RollupNho) TryPackReject(id *big.Int) ([]byte, error) {
	return rollupNho.abi.Pack("reject", id)
}

// PackSubmit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7789b279.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function submit(bytes32 root, bytes32 y, bytes commitment, bytes proof) returns()
func (rollupNho *RollupNho) PackSubmit(root [32]byte, y [32]byte, commitment []byte, proof []byte) []byte {
	enc, err := rollupNho.abi.Pack("submit", root, y, commitment, proof)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSubmit is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7789b279.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function submit(bytes32 root, bytes32 y, bytes commitment, bytes proof) returns()
func (rollupNho *RollupNho) TryPackSubmit(root [32]byte, y [32]byte, commitment []byte, proof []byte) ([]byte, error) {
	return rollupNho.abi.Pack("submit", root, y, commitment, proof)
}

// PackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x259c358d.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdraw(uint256 id, uint256 i, address to, uint256 amount, bytes32[] path) returns()
func (rollupNho *RollupNho) PackWithdraw(id *big.Int, i *big.Int, to common.Address, amount *big.Int, path [][32]byte) []byte {
	enc, err := rollupNho.abi.Pack("withdraw", id, i, to, amount, path)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdraw is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x259c358d.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdraw(uint256 id, uint256 i, address to, uint256 amount, bytes32[] path) returns()
func (rollupNho *RollupNho) TryPackWithdraw(id *big.Int, i *big.Int, to common.Address, amount *big.Int, path [][32]byte) ([]byte, error) {
	return rollupNho.abi.Pack("withdraw", id, i, to, amount, path)
}

// PackWithdrawn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x02a242da.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function withdrawn(uint256 , uint256 ) view returns(bool)
func (rollupNho *RollupNho) PackWithdrawn(arg0 *big.Int, arg1 *big.Int) []byte {
	enc, err := rollupNho.abi.Pack("withdrawn", arg0, arg1)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWithdrawn is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x02a242da.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function withdrawn(uint256 , uint256 ) view returns(bool)
func (rollupNho *RollupNho) TryPackWithdrawn(arg0 *big.Int, arg1 *big.Int) ([]byte, error) {
	return rollupNho.abi.Pack("withdrawn", arg0, arg1)
}

// UnpackWithdrawn is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x02a242da.
//
// Solidity: function withdrawn(uint256 , uint256 ) view returns(bool)
func (rollupNho *RollupNho) UnpackWithdrawn(data []byte) (bool, error) {
	out, err := rollupNho.abi.Unpack("withdrawn", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// RollupNhoBatch represents a Batch event raised by the RollupNho contract.
type RollupNhoBatch struct {
	Id       *big.Int
	Root     [32]byte
	BlobHash [32]byte
	Raw      *types.Log // Blockchain specific contextual infos
}

const RollupNhoBatchEventName = "Batch"

// ContractEventName returns the user-defined event name.
func (RollupNhoBatch) ContractEventName() string {
	return RollupNhoBatchEventName
}

// UnpackBatchEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event Batch(uint256 indexed id, bytes32 root, bytes32 blobHash)
func (rollupNho *RollupNho) UnpackBatchEvent(log *types.Log) (*RollupNhoBatch, error) {
	event := "Batch"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rollupNho.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RollupNhoBatch)
	if len(log.Data) > 0 {
		if err := rollupNho.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rollupNho.abi.Events[event].Inputs {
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
func (rollupNho *RollupNho) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], rollupNho.abi.Errors["BadProof"].ID.Bytes()[:4]) {
		return rollupNho.UnpackBadProofError(raw[4:])
	}
	if bytes.Equal(raw[:4], rollupNho.abi.Errors["Done"].ID.Bytes()[:4]) {
		return rollupNho.UnpackDoneError(raw[4:])
	}
	if bytes.Equal(raw[:4], rollupNho.abi.Errors["NoBlob"].ID.Bytes()[:4]) {
		return rollupNho.UnpackNoBlobError(raw[4:])
	}
	if bytes.Equal(raw[:4], rollupNho.abi.Errors["TooEarly"].ID.Bytes()[:4]) {
		return rollupNho.UnpackTooEarlyError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// RollupNhoBadProof represents a BadProof error raised by the RollupNho contract.
type RollupNhoBadProof struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error BadProof()
func RollupNhoBadProofErrorID() common.Hash {
	return common.HexToHash("0x7ca55c774976027f27f73629387ed99a2044a8721aec39c3c2717944b08c423a")
}

// UnpackBadProofError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error BadProof()
func (rollupNho *RollupNho) UnpackBadProofError(raw []byte) (*RollupNhoBadProof, error) {
	out := new(RollupNhoBadProof)
	if err := rollupNho.abi.UnpackIntoInterface(out, "BadProof", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// RollupNhoDone represents a Done error raised by the RollupNho contract.
type RollupNhoDone struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error Done()
func RollupNhoDoneErrorID() common.Hash {
	return common.HexToHash("0x9f9fb434574749b74458e0ddc3cf5fd5bdb1b009c8615e825606b53724576f35")
}

// UnpackDoneError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error Done()
func (rollupNho *RollupNho) UnpackDoneError(raw []byte) (*RollupNhoDone, error) {
	out := new(RollupNhoDone)
	if err := rollupNho.abi.UnpackIntoInterface(out, "Done", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// RollupNhoNoBlob represents a NoBlob error raised by the RollupNho contract.
type RollupNhoNoBlob struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NoBlob()
func RollupNhoNoBlobErrorID() common.Hash {
	return common.HexToHash("0xeb2c7b8ebda0fac4b27afef0933d2d4b6f90daa567d76de9b23546985e8886e9")
}

// UnpackNoBlobError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NoBlob()
func (rollupNho *RollupNho) UnpackNoBlobError(raw []byte) (*RollupNhoNoBlob, error) {
	out := new(RollupNhoNoBlob)
	if err := rollupNho.abi.UnpackIntoInterface(out, "NoBlob", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// RollupNhoTooEarly represents a TooEarly error raised by the RollupNho contract.
type RollupNhoTooEarly struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error TooEarly()
func RollupNhoTooEarlyErrorID() common.Hash {
	return common.HexToHash("0x085de625ed51bbce95c12627fc263453b8d214878d184bd1eaa2cc357a507a30")
}

// UnpackTooEarlyError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error TooEarly()
func (rollupNho *RollupNho) UnpackTooEarlyError(raw []byte) (*RollupNhoTooEarly, error) {
	out := new(RollupNhoTooEarly)
	if err := rollupNho.abi.UnpackIntoInterface(out, "TooEarly", raw); err != nil {
		return nil, err
	}
	return out, nil
}
