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

// PackedUserOperation is an auto generated low-level Go binding around an user-defined struct.
type PackedUserOperation struct {
	Sender             common.Address
	Nonce              *big.Int
	InitCode           []byte
	CallData           []byte
	AccountGasLimits   [32]byte
	PreVerificationGas *big.Int
	GasFees            [32]byte
	PaymasterAndData   []byte
	Signature          []byte
}

// ViThongMinhSession is an auto generated low-level Go binding around an user-defined struct.
type ViThongMinhSession struct {
	Target common.Address
	Until  *big.Int
	Limit  *big.Int
}

// IEntryPointMetaData contains all meta data concerning the IEntryPoint contract.
var IEntryPointMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"opIndex\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"}],\"name\":\"FailedOp\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"opIndex\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"inner\",\"type\":\"bytes\"}],\"name\":\"FailedOpWithRevert\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"userOpHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"paymaster\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"actualGasCost\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"actualGasUsed\",\"type\":\"uint256\"}],\"name\":\"UserOperationEvent\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"depositTo\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint192\",\"name\":\"key\",\"type\":\"uint192\"}],\"name\":\"getNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initCode\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"accountGasLimits\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"preVerificationGas\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"gasFees\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"paymasterAndData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structPackedUserOperation\",\"name\":\"op\",\"type\":\"tuple\"}],\"name\":\"getUserOpHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initCode\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"accountGasLimits\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"preVerificationGas\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"gasFees\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"paymasterAndData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structPackedUserOperation[]\",\"name\":\"ops\",\"type\":\"tuple[]\"},{\"internalType\":\"addresspayable\",\"name\":\"beneficiary\",\"type\":\"address\"}],\"name\":\"handleOps\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "518578d7a541ec94e5f7be00de542c9cea",
}

// IEntryPoint is an auto generated Go binding around an Ethereum contract.
type IEntryPoint struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *IEntryPoint) GetABI() abi.ABI {
	return c.abi
}

// NewIEntryPoint creates a new instance of IEntryPoint.
func NewIEntryPoint() *IEntryPoint {
	parsed, err := IEntryPointMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &IEntryPoint{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *IEntryPoint) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (iEntryPoint *IEntryPoint) PackBalanceOf(account common.Address) []byte {
	enc, err := iEntryPoint.abi.Pack("balanceOf", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (iEntryPoint *IEntryPoint) TryPackBalanceOf(account common.Address) ([]byte, error) {
	return iEntryPoint.abi.Pack("balanceOf", account)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (iEntryPoint *IEntryPoint) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := iEntryPoint.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackDepositTo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb760faf9.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function depositTo(address account) payable returns()
func (iEntryPoint *IEntryPoint) PackDepositTo(account common.Address) []byte {
	enc, err := iEntryPoint.abi.Pack("depositTo", account)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackDepositTo is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb760faf9.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function depositTo(address account) payable returns()
func (iEntryPoint *IEntryPoint) TryPackDepositTo(account common.Address) ([]byte, error) {
	return iEntryPoint.abi.Pack("depositTo", account)
}

// PackGetNonce is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35567e1a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getNonce(address sender, uint192 key) view returns(uint256)
func (iEntryPoint *IEntryPoint) PackGetNonce(sender common.Address, key *big.Int) []byte {
	enc, err := iEntryPoint.abi.Pack("getNonce", sender, key)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetNonce is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x35567e1a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getNonce(address sender, uint192 key) view returns(uint256)
func (iEntryPoint *IEntryPoint) TryPackGetNonce(sender common.Address, key *big.Int) ([]byte, error) {
	return iEntryPoint.abi.Pack("getNonce", sender, key)
}

// UnpackGetNonce is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x35567e1a.
//
// Solidity: function getNonce(address sender, uint192 key) view returns(uint256)
func (iEntryPoint *IEntryPoint) UnpackGetNonce(data []byte) (*big.Int, error) {
	out, err := iEntryPoint.abi.Unpack("getNonce", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetUserOpHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22cdde4c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getUserOpHash((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op) view returns(bytes32)
func (iEntryPoint *IEntryPoint) PackGetUserOpHash(op PackedUserOperation) []byte {
	enc, err := iEntryPoint.abi.Pack("getUserOpHash", op)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetUserOpHash is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x22cdde4c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getUserOpHash((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op) view returns(bytes32)
func (iEntryPoint *IEntryPoint) TryPackGetUserOpHash(op PackedUserOperation) ([]byte, error) {
	return iEntryPoint.abi.Pack("getUserOpHash", op)
}

// UnpackGetUserOpHash is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x22cdde4c.
//
// Solidity: function getUserOpHash((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op) view returns(bytes32)
func (iEntryPoint *IEntryPoint) UnpackGetUserOpHash(data []byte) ([32]byte, error) {
	out, err := iEntryPoint.abi.Unpack("getUserOpHash", data)
	if err != nil {
		return *new([32]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	return out0, nil
}

// PackHandleOps is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x765e827f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function handleOps((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes)[] ops, address beneficiary) returns()
func (iEntryPoint *IEntryPoint) PackHandleOps(ops []PackedUserOperation, beneficiary common.Address) []byte {
	enc, err := iEntryPoint.abi.Pack("handleOps", ops, beneficiary)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackHandleOps is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x765e827f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function handleOps((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes)[] ops, address beneficiary) returns()
func (iEntryPoint *IEntryPoint) TryPackHandleOps(ops []PackedUserOperation, beneficiary common.Address) ([]byte, error) {
	return iEntryPoint.abi.Pack("handleOps", ops, beneficiary)
}

// IEntryPointUserOperationEvent represents a UserOperationEvent event raised by the IEntryPoint contract.
type IEntryPointUserOperationEvent struct {
	UserOpHash    [32]byte
	Sender        common.Address
	Paymaster     common.Address
	Nonce         *big.Int
	Success       bool
	ActualGasCost *big.Int
	ActualGasUsed *big.Int
	Raw           *types.Log // Blockchain specific contextual infos
}

const IEntryPointUserOperationEventEventName = "UserOperationEvent"

// ContractEventName returns the user-defined event name.
func (IEntryPointUserOperationEvent) ContractEventName() string {
	return IEntryPointUserOperationEventEventName
}

// UnpackUserOperationEventEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event UserOperationEvent(bytes32 indexed userOpHash, address indexed sender, address indexed paymaster, uint256 nonce, bool success, uint256 actualGasCost, uint256 actualGasUsed)
func (iEntryPoint *IEntryPoint) UnpackUserOperationEventEvent(log *types.Log) (*IEntryPointUserOperationEvent, error) {
	event := "UserOperationEvent"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != iEntryPoint.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(IEntryPointUserOperationEvent)
	if len(log.Data) > 0 {
		if err := iEntryPoint.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range iEntryPoint.abi.Events[event].Inputs {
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
func (iEntryPoint *IEntryPoint) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], iEntryPoint.abi.Errors["FailedOp"].ID.Bytes()[:4]) {
		return iEntryPoint.UnpackFailedOpError(raw[4:])
	}
	if bytes.Equal(raw[:4], iEntryPoint.abi.Errors["FailedOpWithRevert"].ID.Bytes()[:4]) {
		return iEntryPoint.UnpackFailedOpWithRevertError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// IEntryPointFailedOp represents a FailedOp error raised by the IEntryPoint contract.
type IEntryPointFailedOp struct {
	OpIndex *big.Int
	Reason  string
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error FailedOp(uint256 opIndex, string reason)
func IEntryPointFailedOpErrorID() common.Hash {
	return common.HexToHash("0x220266b6eadfd2488e398d00abc1c765e1f119da6226c1b55ec9cc0186560475")
}

// UnpackFailedOpError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error FailedOp(uint256 opIndex, string reason)
func (iEntryPoint *IEntryPoint) UnpackFailedOpError(raw []byte) (*IEntryPointFailedOp, error) {
	out := new(IEntryPointFailedOp)
	if err := iEntryPoint.abi.UnpackIntoInterface(out, "FailedOp", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// IEntryPointFailedOpWithRevert represents a FailedOpWithRevert error raised by the IEntryPoint contract.
type IEntryPointFailedOpWithRevert struct {
	OpIndex *big.Int
	Reason  string
	Inner   []byte
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error FailedOpWithRevert(uint256 opIndex, string reason, bytes inner)
func IEntryPointFailedOpWithRevertErrorID() common.Hash {
	return common.HexToHash("0x65c8fd4dd32f2bb83f7d57728e1afa231e9956aaf4bdeea76c78b967426acb8c")
}

// UnpackFailedOpWithRevertError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error FailedOpWithRevert(uint256 opIndex, string reason, bytes inner)
func (iEntryPoint *IEntryPoint) UnpackFailedOpWithRevertError(raw []byte) (*IEntryPointFailedOpWithRevert, error) {
	out := new(IEntryPointFailedOpWithRevert)
	if err := iEntryPoint.abi.UnpackIntoInterface(out, "FailedOpWithRevert", raw); err != nil {
		return nil, err
	}
	return out, nil
}

// ITokenTraMetaData contains all meta data concerning the ITokenTra contract.
var ITokenTraMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "96b0f021596da491f7857160d4bd1cdada",
}

// ITokenTra is an auto generated Go binding around an Ethereum contract.
type ITokenTra struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ITokenTra) GetABI() abi.ABI {
	return c.abi
}

// NewITokenTra creates a new instance of ITokenTra.
func NewITokenTra() *ITokenTra {
	parsed, err := ITokenTraMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ITokenTra{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ITokenTra) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (iTokenTra *ITokenTra) PackTransferFrom(from common.Address, to common.Address, v *big.Int) []byte {
	enc, err := iTokenTra.abi.Pack("transferFrom", from, to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (iTokenTra *ITokenTra) TryPackTransferFrom(from common.Address, to common.Address, v *big.Int) ([]byte, error) {
	return iTokenTra.abi.Pack("transferFrom", from, to, v)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (iTokenTra *ITokenTra) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := iTokenTra.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// NhaMayViMetaData contains all meta data concerning the NhaMayVi contract.
var NhaMayViMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIEntryPoint\",\"name\":\"ep\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"}],\"name\":\"create\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"a\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"}],\"name\":\"predict\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "f03c1958d8c259c1fdf63095a062e78364",
	Bin: "0x60a0604052348015600e575f5ffd5b506040516110e73803806110e7833981016040819052602b91603b565b6001600160a01b03166080526066565b5f60208284031215604a575f5ffd5b81516001600160a01b0381168114605f575f5ffd5b9392505050565b6080516110636100845f395f8181609d015261012f01526110635ff3fe608060405234801561000f575f5ffd5b5060043610610034575f3560e01c80630ecaea7314610038578063e824f28214610067575b5f5ffd5b61004b6100463660046101fc565b61007a565b6040516001600160a01b03909116815260200160405180910390f35b61004b6100753660046101fc565b610106565b5f6100858383610106565b9050806001600160a01b03163b5f0361010057815f1b7f0000000000000000000000000000000000000000000000000000000000000000846040516100c9906101ef565b6001600160a01b039283168152911660208201526040018190604051809103905ff59050801580156100fd573d5f5f3e3d5ffd5b50505b92915050565b5f5f60405180602001610118906101ef565b601f1982820381018352601f9091011660408181527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b039081166020840152871681830152805180830382018152606083019091526101819291608001610248565b60408051808303601f1901815282825280516020918201206001600160f81b0319828501523060601b6bffffffffffffffffffffffff191660218501526035840196909652605580840196909652815180840390960186526075909201905283519301929092209392505050565b610dc98061026583390190565b5f5f6040838503121561020d575f5ffd5b82356001600160a01b0381168114610223575f5ffd5b946020939093013593505050565b5f81518060208401855e5f93019283525090919050565b5f61025c6102568386610231565b84610231565b94935050505056fe60a060405234801561000f575f5ffd5b50604051610dc9380380610dc983398101604081905261002e91610069565b5f80546001600160a01b0319166001600160a01b03928316179055166080526100a1565b6001600160a01b0381168114610066575f5ffd5b50565b5f5f6040838503121561007a575f5ffd5b825161008581610052565b602084015190925061009681610052565b809150509250929050565b608051610cfb6100ce5f395f81816103340152818161041c0152818161051001526105a60152610cfb5ff3fe608060405260043610610071575f3560e01c806347e1da2a1161004c57806347e1da2a1461015f57806352665dd4146101805780638da5cb5b1461019f578063b61d27f6146101d5575f5ffd5b80631626ba7e1461007c57806319822f7c146100b9578063431a1b97146100e6575f5ffd5b3661007857005b5f5ffd5b348015610087575f5ffd5b5061009b610096366004610863565b6101f4565b6040516001600160e01b031990911681526020015b60405180910390f35b3480156100c4575f5ffd5b506100d86100d33660046108ab565b610328565b6040519081526020016100b0565b3480156100f1575f5ffd5b50610133610100366004610911565b600160208190525f918252604090912080549101546001600160a01b03821691600160a01b900465ffffffffffff169083565b604080516001600160a01b03909416845265ffffffffffff9092166020840152908201526060016100b0565b34801561016a575f5ffd5b5061017e61017936600461096d565b610411565b005b34801561018b575f5ffd5b5061017e61019a366004610a0c565b610505565b3480156101aa575f5ffd5b505f546101bd906001600160a01b031681565b6040516001600160a01b0390911681526020016100b0565b3480156101e0575f5ffd5b5061017e6101ef366004610a4a565b61059b565b604080517f47e79534a245952e8b16893a336b85a3d9ea9fa8c573f3d803afb92a79469218602082015246918101919091523060608201525f9081906080016040516020818303038152906040528051906020012090505f817f9ec454651b5c1e21cf4ded8061170b79eea2910734a0a85b2c8112ea28a79b9487604051602001610289929190918252602082015260400190565b604051602081830303815290604052805190602001206040516020016102c692919061190160f01b81526002810192909252602282015260420190565b60408051601f1981840301815291905280516020909101205f549091506001600160a01b03166102f7828787610614565b6001600160a01b031614610313576001600160e01b031961031c565b630b135d3f60e11b5b925050505b9392505050565b5f336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161461037257604051631eb49d6d60e11b815260040160405180910390fd5b5f61038a84610385610100880188610aa2565b610614565b5f549091506001600160a01b038083169116146103ba576103b7816103b26060880188610aa2565b6106cf565b91505b8215610409576040515f90339085908381818185875af1925050503d805f81146103ff576040519150601f19603f3d011682016040523d82523d5f602084013e610404565b606091505b505050505b509392505050565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480159061045457505f546001600160a01b03163314155b80156104605750333014155b1561047e57604051631eb49d6d60e11b815260040160405180910390fd5b5f5b858110156104fc576104f487878381811061049d5761049d610ae5565b90506020020160208101906104b29190610911565b8686848181106104c4576104c4610ae5565b905060200201358585858181106104dd576104dd610ae5565b90506020028101906104ef9190610aa2565b6107a8565b600101610480565b50505050505050565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480159061054857505f546001600160a01b03163314155b80156105545750333014155b1561057257604051631eb49d6d60e11b815260040160405180910390fd5b6001600160a01b0382165f90815260016020526040902081906105958282610af9565b50505050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015906105de57505f546001600160a01b03163314155b80156105ea5750333014155b1561060857604051631eb49d6d60e11b815260040160405180910390fd5b610595848484846107a8565b5f6041821461062457505f610321565b6001848484604081811061063a5761063a610ae5565b919091013560f81c905061065160205f8789610b57565b61065a91610b7e565b61066860406020888a610b57565b61067191610b7e565b604080515f8152602081018083529590955260ff909316928401929092526060830152608082015260a0016020604051602081039080840390855afa1580156106bc573d5f5f3e3d5ffd5b5050604051601f19015195945050505050565b6001600160a01b0383165f818152600160205260408120909115806106fc575080546001600160a01b0316155b1561070b576001915050610321565b635b0e93fb60e11b61071d8486610b9c565b6001600160e01b03191614610736576001915050610321565b5f806107458560048189610b57565b8101906107529190610be8565b50845491935091506001600160a01b0380841691161415806107775750826001015481115b156107885760019350505050610321565b505054600160a01b900460a01b65ffffffffffff60a01b16949350505050565b5f5f856001600160a01b03168585856040516107c5929190610cb6565b5f6040518083038185875af1925050503d805f81146107ff576040519150601f19603f3d011682016040523d82523d5f602084013e610804565b606091505b50915091508161081657805160208201fd5b505050505050565b5f5f83601f84011261082e575f5ffd5b50813567ffffffffffffffff811115610845575f5ffd5b60208301915083602082850101111561085c575f5ffd5b9250929050565b5f5f5f60408486031215610875575f5ffd5b83359250602084013567ffffffffffffffff811115610892575f5ffd5b61089e8682870161081e565b9497909650939450505050565b5f5f5f606084860312156108bd575f5ffd5b833567ffffffffffffffff8111156108d3575f5ffd5b840161012081870312156108e5575f5ffd5b95602085013595506040909401359392505050565b6001600160a01b038116811461090e575f5ffd5b50565b5f60208284031215610921575f5ffd5b8135610321816108fa565b5f5f83601f84011261093c575f5ffd5b50813567ffffffffffffffff811115610953575f5ffd5b6020830191508360208260051b850101111561085c575f5ffd5b5f5f5f5f5f5f60608789031215610982575f5ffd5b863567ffffffffffffffff811115610998575f5ffd5b6109a489828a0161092c565b909750955050602087013567ffffffffffffffff8111156109c3575f5ffd5b6109cf89828a0161092c565b909550935050604087013567ffffffffffffffff8111156109ee575f5ffd5b6109fa89828a0161092c565b979a9699509497509295939492505050565b5f5f8284036080811215610a1e575f5ffd5b8335610a29816108fa565b92506060601f1982011215610a3c575f5ffd5b506020830190509250929050565b5f5f5f5f60608587031215610a5d575f5ffd5b8435610a68816108fa565b935060208501359250604085013567ffffffffffffffff811115610a8a575f5ffd5b610a968782880161081e565b95989497509550505050565b5f5f8335601e19843603018112610ab7575f5ffd5b83018035915067ffffffffffffffff821115610ad1575f5ffd5b60200191503681900382131561085c575f5ffd5b634e487b7160e01b5f52603260045260245ffd5b8135610b04816108fa565b8154602084013565ffffffffffff81168114610b1e575f5ffd5b65ffffffffffff60a01b8160a01b1660018060a01b03841665ffffffffffff60d01b841617178455505050604082013560018201555050565b5f5f85851115610b65575f5ffd5b83861115610b71575f5ffd5b5050820193919092039150565b80356020831015610b96575f19602084900360031b1b165b92915050565b80356001600160e01b03198116906004841015610bcd576001600160e01b0319600485900360031b81901b82161691505b5092915050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f60608486031215610bfa575f5ffd5b8335610c05816108fa565b925060208401359150604084013567ffffffffffffffff811115610c27575f5ffd5b8401601f81018613610c37575f5ffd5b803567ffffffffffffffff811115610c5157610c51610bd4565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610c8057610c80610bd4565b604052818152828201602001881015610c97575f5ffd5b816020840160208301375f602083830101528093505050509250925092565b818382375f910190815291905056fea264697066735822122097e3d41c6a5acf8c0f8669092150e086b22acb21ada79b11d6632087c92afd3b64736f6c63430009000033a2646970667358221220c3cd97183b599f60ab51e1a35e90ad7974dca79396498209bc3ca42dc7c4182b64736f6c63430009000033",
}

// NhaMayVi is an auto generated Go binding around an Ethereum contract.
type NhaMayVi struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *NhaMayVi) GetABI() abi.ABI {
	return c.abi
}

// NewNhaMayVi creates a new instance of NhaMayVi.
func NewNhaMayVi() *NhaMayVi {
	parsed, err := NhaMayViMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &NhaMayVi{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *NhaMayVi) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address ep) returns()
func (nhaMayVi *NhaMayVi) PackConstructor(ep common.Address) []byte {
	enc, err := nhaMayVi.abi.Pack("", ep)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackCreate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0ecaea73.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function create(address owner, uint256 salt) returns(address a)
func (nhaMayVi *NhaMayVi) PackCreate(owner common.Address, salt *big.Int) []byte {
	enc, err := nhaMayVi.abi.Pack("create", owner, salt)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCreate is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0ecaea73.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function create(address owner, uint256 salt) returns(address a)
func (nhaMayVi *NhaMayVi) TryPackCreate(owner common.Address, salt *big.Int) ([]byte, error) {
	return nhaMayVi.abi.Pack("create", owner, salt)
}

// UnpackCreate is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0ecaea73.
//
// Solidity: function create(address owner, uint256 salt) returns(address a)
func (nhaMayVi *NhaMayVi) UnpackCreate(data []byte) (common.Address, error) {
	out, err := nhaMayVi.abi.Unpack("create", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackPredict is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe824f282.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function predict(address owner, uint256 salt) view returns(address)
func (nhaMayVi *NhaMayVi) PackPredict(owner common.Address, salt *big.Int) []byte {
	enc, err := nhaMayVi.abi.Pack("predict", owner, salt)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPredict is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xe824f282.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function predict(address owner, uint256 salt) view returns(address)
func (nhaMayVi *NhaMayVi) TryPackPredict(owner common.Address, salt *big.Int) ([]byte, error) {
	return nhaMayVi.abi.Pack("predict", owner, salt)
}

// UnpackPredict is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xe824f282.
//
// Solidity: function predict(address owner, uint256 salt) view returns(address)
func (nhaMayVi *NhaMayVi) UnpackPredict(data []byte) (common.Address, error) {
	out, err := nhaMayVi.abi.Unpack("predict", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// TokenTraMetaData contains all meta data concerning the TokenTra contract.
var TokenTraMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"s\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"v\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "d3254469a747d82ccced363ca5124cbaed",
	Bin: "0x6080604052348015600e575f5ffd5b506103768061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610060575f3560e01c8063095ea7b31461006457806323b872dd1461008c57806340c10f191461009f57806370a08231146100b4578063a9059cbb146100e1578063dd62ed3e146100f4575b5f5ffd5b61007761007236600461025a565b61011e565b60405190151581526020015b60405180910390f35b61007761009a366004610282565b61014b565b6100b26100ad36600461025a565b610198565b005b6100d36100c23660046102bc565b5f6020819052908152604090205481565b604051908152602001610083565b6100776100ef36600461025a565b6101c8565b6100d36101023660046102d5565b600160209081525f928352604080842090915290825290205481565b335f9081526001602081815260408084206001600160a01b03871685529091529091208290555b92915050565b6001600160a01b0383165f90815260016020908152604080832033845290915281208054839190839061017f90849061031a565b9091555061019090508484846101db565b949350505050565b6001600160a01b0382165f90815260208190526040812080548392906101bf90849061032d565b90915550505050565b5f6101d43384846101db565b9392505050565b6001600160a01b0383165f9081526020819052604081208054839190839061020490849061031a565b90915550506001600160a01b0383165f908152602081905260408120805484929061023090849061032d565b90915550600195945050505050565b80356001600160a01b0381168114610255575f5ffd5b919050565b5f5f6040838503121561026b575f5ffd5b6102748361023f565b946020939093013593505050565b5f5f5f60608486031215610294575f5ffd5b61029d8461023f565b92506102ab6020850161023f565b929592945050506040919091013590565b5f602082840312156102cc575f5ffd5b6101d48261023f565b5f5f604083850312156102e6575f5ffd5b6102ef8361023f565b91506102fd6020840161023f565b90509250929050565b634e487b7160e01b5f52601160045260245ffd5b8181038181111561014557610145610306565b808201808211156101455761014561030656fea264697066735822122005bd2714974f4e4585afc7ad513d060fe414a9be66ab366768e510c8da3cb23164736f6c63430009000033",
}

// TokenTra is an auto generated Go binding around an Ethereum contract.
type TokenTra struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TokenTra) GetABI() abi.ABI {
	return c.abi
}

// NewTokenTra creates a new instance of TokenTra.
func NewTokenTra() *TokenTra {
	parsed, err := TokenTraMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TokenTra{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TokenTra) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (tokenTra *TokenTra) PackAllowance(arg0 common.Address, arg1 common.Address) []byte {
	enc, err := tokenTra.abi.Pack("allowance", arg0, arg1)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackAllowance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xdd62ed3e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (tokenTra *TokenTra) TryPackAllowance(arg0 common.Address, arg1 common.Address) ([]byte, error) {
	return tokenTra.abi.Pack("allowance", arg0, arg1)
}

// UnpackAllowance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (tokenTra *TokenTra) UnpackAllowance(data []byte) (*big.Int, error) {
	out, err := tokenTra.abi.Unpack("allowance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function approve(address s, uint256 v) returns(bool)
func (tokenTra *TokenTra) PackApprove(s common.Address, v *big.Int) []byte {
	enc, err := tokenTra.abi.Pack("approve", s, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackApprove is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x095ea7b3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function approve(address s, uint256 v) returns(bool)
func (tokenTra *TokenTra) TryPackApprove(s common.Address, v *big.Int) ([]byte, error) {
	return tokenTra.abi.Pack("approve", s, v)
}

// UnpackApprove is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x095ea7b3.
//
// Solidity: function approve(address s, uint256 v) returns(bool)
func (tokenTra *TokenTra) UnpackApprove(data []byte) (bool, error) {
	out, err := tokenTra.abi.Unpack("approve", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackBalanceOf is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x70a08231.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (tokenTra *TokenTra) PackBalanceOf(arg0 common.Address) []byte {
	enc, err := tokenTra.abi.Pack("balanceOf", arg0)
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
func (tokenTra *TokenTra) TryPackBalanceOf(arg0 common.Address) ([]byte, error) {
	return tokenTra.abi.Pack("balanceOf", arg0)
}

// UnpackBalanceOf is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (tokenTra *TokenTra) UnpackBalanceOf(data []byte) (*big.Int, error) {
	out, err := tokenTra.abi.Unpack("balanceOf", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40c10f19.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function mint(address to, uint256 v) returns()
func (tokenTra *TokenTra) PackMint(to common.Address, v *big.Int) []byte {
	enc, err := tokenTra.abi.Pack("mint", to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackMint is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x40c10f19.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function mint(address to, uint256 v) returns()
func (tokenTra *TokenTra) TryPackMint(to common.Address, v *big.Int) ([]byte, error) {
	return tokenTra.abi.Pack("mint", to, v)
}

// PackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transfer(address to, uint256 v) returns(bool)
func (tokenTra *TokenTra) PackTransfer(to common.Address, v *big.Int) []byte {
	enc, err := tokenTra.abi.Pack("transfer", to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransfer is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa9059cbb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transfer(address to, uint256 v) returns(bool)
func (tokenTra *TokenTra) TryPackTransfer(to common.Address, v *big.Int) ([]byte, error) {
	return tokenTra.abi.Pack("transfer", to, v)
}

// UnpackTransfer is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 v) returns(bool)
func (tokenTra *TokenTra) UnpackTransfer(data []byte) (bool, error) {
	out, err := tokenTra.abi.Unpack("transfer", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (tokenTra *TokenTra) PackTransferFrom(from common.Address, to common.Address, v *big.Int) []byte {
	enc, err := tokenTra.abi.Pack("transferFrom", from, to, v)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackTransferFrom is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x23b872dd.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (tokenTra *TokenTra) TryPackTransferFrom(from common.Address, to common.Address, v *big.Int) ([]byte, error) {
	return tokenTra.abi.Pack("transferFrom", from, to, v)
}

// UnpackTransferFrom is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 v) returns(bool)
func (tokenTra *TokenTra) UnpackTransferFrom(data []byte) (bool, error) {
	out, err := tokenTra.abi.Unpack("transferFrom", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// TraBangTokenMetaData contains all meta data concerning the TraBangToken contract.
var TraBangTokenMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIEntryPoint\",\"name\":\"ep\",\"type\":\"address\"},{\"internalType\":\"contractITokenTra\",\"name\":\"t\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"WEI_PER_TOKEN\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"},{\"internalType\":\"bytes\",\"name\":\"context\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"actualGasCost\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feePerGas\",\"type\":\"uint256\"}],\"name\":\"postOp\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initCode\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"accountGasLimits\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"preVerificationGas\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"gasFees\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"paymasterAndData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structPackedUserOperation\",\"name\":\"op\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"maxCost\",\"type\":\"uint256\"}],\"name\":\"validatePaymasterUserOp\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"context\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"validationData\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	ID:  "5acfb8de9e039bddf01b524f8a5a1f2844",
	Bin: "0x60c060405234801561000f575f5ffd5b5060405161063138038061063183398101604081905261002e9161005c565b6001600160a01b0390811660a05216608052610094565b6001600160a01b0381168114610059575f5ffd5b50565b5f5f6040838503121561006d575f5ffd5b825161007881610045565b602084015190925061008981610045565b809150509250929050565b60805160a0516105706100c15f395f818160e5015261025201525f818160a601526101e301526105705ff3fe608060405234801561000f575f5ffd5b506004361061003f575f3560e01c80632293dbdb1461004357806352b7512c146100625780637c627b2114610083575b5f5ffd5b61004f64e8d4a5100081565b6040519081526020015b60405180910390f35b610075610070366004610327565b610098565b604051610059929190610376565b6100966100913660046103b2565b6101d8565b005b60605f336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146100cf575f5ffd5b5f6100d9846102fa565b90506001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000166323b872dd610117602089018961045f565b6040516001600160e01b031960e084901b1681526001600160a01b039091166004820152306024820152604481018490526064016020604051808303815f875af1158015610167573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061018b9190610481565b610193575f5ffd5b6101a0602087018761045f565b604080516001600160a01b039092166020830152810182905260600160408051601f19818403018152919052965f9650945050505050565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161461020c575f5ffd5b5f8061021a858701876104a0565b90925090505f61023e61022f8561afc86104de565b61023990876104f5565b6102fa565b9050818110156102f0576001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001663a9059cbb846102828486610508565b6040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303815f875af11580156102ca573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906102ee9190610481565b505b5050505050505050565b5f64e8d4a51000600161030d82856104f5565b6103179190610508565b610321919061051b565b92915050565b5f5f5f60608486031215610339575f5ffd5b833567ffffffffffffffff81111561034f575f5ffd5b84016101208187031215610361575f5ffd5b95602085013595506040909401359392505050565b604081525f83518060408401528060208601606085015e5f606082850101526060601f19601f8301168401019150508260208301529392505050565b5f5f5f5f5f608086880312156103c6575f5ffd5b853560ff811681146103d6575f5ffd5b9450602086013567ffffffffffffffff8111156103f1575f5ffd5b8601601f81018813610401575f5ffd5b803567ffffffffffffffff811115610417575f5ffd5b886020828401011115610428575f5ffd5b959860209190910197509495604081013595606090910135945092505050565b6001600160a01b038116811461045c575f5ffd5b50565b5f6020828403121561046f575f5ffd5b813561047a81610448565b9392505050565b5f60208284031215610491575f5ffd5b8151801515811461047a575f5ffd5b5f5f604083850312156104b1575f5ffd5b82356104bc81610448565b946020939093013593505050565b634e487b7160e01b5f52601160045260245ffd5b8082028115828204841417610321576103216104ca565b80820180821115610321576103216104ca565b81810381811115610321576103216104ca565b5f8261053557634e487b7160e01b5f52601260045260245ffd5b50049056fea2646970667358221220771a32aa8100aecf2b157bf68b8aeba67367990c91dff3584c45a91cd735729e64736f6c63430009000033",
}

// TraBangToken is an auto generated Go binding around an Ethereum contract.
type TraBangToken struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *TraBangToken) GetABI() abi.ABI {
	return c.abi
}

// NewTraBangToken creates a new instance of TraBangToken.
func NewTraBangToken() *TraBangToken {
	parsed, err := TraBangTokenMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &TraBangToken{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *TraBangToken) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address ep, address t) returns()
func (traBangToken *TraBangToken) PackConstructor(ep common.Address, t common.Address) []byte {
	enc, err := traBangToken.abi.Pack("", ep, t)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackWEIPERTOKEN is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2293dbdb.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function WEI_PER_TOKEN() view returns(uint256)
func (traBangToken *TraBangToken) PackWEIPERTOKEN() []byte {
	enc, err := traBangToken.abi.Pack("WEI_PER_TOKEN")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackWEIPERTOKEN is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x2293dbdb.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function WEI_PER_TOKEN() view returns(uint256)
func (traBangToken *TraBangToken) TryPackWEIPERTOKEN() ([]byte, error) {
	return traBangToken.abi.Pack("WEI_PER_TOKEN")
}

// UnpackWEIPERTOKEN is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x2293dbdb.
//
// Solidity: function WEI_PER_TOKEN() view returns(uint256)
func (traBangToken *TraBangToken) UnpackWEIPERTOKEN(data []byte) (*big.Int, error) {
	out, err := traBangToken.abi.Unpack("WEI_PER_TOKEN", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPostOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7c627b21.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function postOp(uint8 , bytes context, uint256 actualGasCost, uint256 feePerGas) returns()
func (traBangToken *TraBangToken) PackPostOp(arg0 uint8, context []byte, actualGasCost *big.Int, feePerGas *big.Int) []byte {
	enc, err := traBangToken.abi.Pack("postOp", arg0, context, actualGasCost, feePerGas)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPostOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7c627b21.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function postOp(uint8 , bytes context, uint256 actualGasCost, uint256 feePerGas) returns()
func (traBangToken *TraBangToken) TryPackPostOp(arg0 uint8, context []byte, actualGasCost *big.Int, feePerGas *big.Int) ([]byte, error) {
	return traBangToken.abi.Pack("postOp", arg0, context, actualGasCost, feePerGas)
}

// PackValidatePaymasterUserOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52b7512c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function validatePaymasterUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op, bytes32 , uint256 maxCost) returns(bytes context, uint256 validationData)
func (traBangToken *TraBangToken) PackValidatePaymasterUserOp(op PackedUserOperation, arg1 [32]byte, maxCost *big.Int) []byte {
	enc, err := traBangToken.abi.Pack("validatePaymasterUserOp", op, arg1, maxCost)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackValidatePaymasterUserOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52b7512c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function validatePaymasterUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op, bytes32 , uint256 maxCost) returns(bytes context, uint256 validationData)
func (traBangToken *TraBangToken) TryPackValidatePaymasterUserOp(op PackedUserOperation, arg1 [32]byte, maxCost *big.Int) ([]byte, error) {
	return traBangToken.abi.Pack("validatePaymasterUserOp", op, arg1, maxCost)
}

// ValidatePaymasterUserOpOutput serves as a container for the return parameters of contract
// method ValidatePaymasterUserOp.
type ValidatePaymasterUserOpOutput struct {
	Context        []byte
	ValidationData *big.Int
}

// UnpackValidatePaymasterUserOp is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x52b7512c.
//
// Solidity: function validatePaymasterUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op, bytes32 , uint256 maxCost) returns(bytes context, uint256 validationData)
func (traBangToken *TraBangToken) UnpackValidatePaymasterUserOp(data []byte) (ValidatePaymasterUserOpOutput, error) {
	out, err := traBangToken.abi.Unpack("validatePaymasterUserOp", data)
	outstruct := new(ValidatePaymasterUserOpOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Context = *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	outstruct.ValidationData = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// ViDocGioMetaData contains all meta data concerning the ViDocGio contract.
var ViDocGioMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initCode\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"accountGasLimits\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"preVerificationGas\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"gasFees\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"paymasterAndData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structPackedUserOperation\",\"name\":\"\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"validateUserOp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "aa5674abc4c489c5cd4ea098b78826c62c",
	Bin: "0x60806040525f195f553480156012575f5ffd5b5060e28061001f5f395ff3fe6080604052348015600e575f5ffd5b50600436106026575f3560e01c806319822f7c14602a575b5f5ffd5b603960353660046060565b604b565b60405190815260200160405180910390f35b5f5f5442106057575f5ffd5b505f9392505050565b5f5f5f606084860312156071575f5ffd5b833567ffffffffffffffff8111156086575f5ffd5b840161012081870312156097575f5ffd5b9560208501359550604090940135939250505056fea2646970667358221220ceafe1799da2ec18ad21c9ce57b87b286367a72a4435c06afae92c591030f5db64736f6c63430009000033",
}

// ViDocGio is an auto generated Go binding around an Ethereum contract.
type ViDocGio struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ViDocGio) GetABI() abi.ABI {
	return c.abi
}

// NewViDocGio creates a new instance of ViDocGio.
func NewViDocGio() *ViDocGio {
	parsed, err := ViDocGioMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ViDocGio{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ViDocGio) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackValidateUserOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19822f7c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function validateUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) , bytes32 , uint256 ) view returns(uint256)
func (viDocGio *ViDocGio) PackValidateUserOp(arg0 PackedUserOperation, arg1 [32]byte, arg2 *big.Int) []byte {
	enc, err := viDocGio.abi.Pack("validateUserOp", arg0, arg1, arg2)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackValidateUserOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19822f7c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function validateUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) , bytes32 , uint256 ) view returns(uint256)
func (viDocGio *ViDocGio) TryPackValidateUserOp(arg0 PackedUserOperation, arg1 [32]byte, arg2 *big.Int) ([]byte, error) {
	return viDocGio.abi.Pack("validateUserOp", arg0, arg1, arg2)
}

// UnpackValidateUserOp is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x19822f7c.
//
// Solidity: function validateUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) , bytes32 , uint256 ) view returns(uint256)
func (viDocGio *ViDocGio) UnpackValidateUserOp(data []byte) (*big.Int, error) {
	out, err := viDocGio.abi.Unpack("validateUserOp", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// ViThongMinhMetaData contains all meta data concerning the ViThongMinh contract.
var ViThongMinhMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIEntryPoint\",\"name\":\"ep\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"o\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"NotAllowed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"execute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"to\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"value\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"executeBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"h\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"sig\",\"type\":\"bytes\"}],\"name\":\"isValidSignature\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"sessions\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"until\",\"type\":\"uint48\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"key\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"until\",\"type\":\"uint48\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"internalType\":\"structViThongMinh.Session\",\"name\":\"s\",\"type\":\"tuple\"}],\"name\":\"setSession\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"initCode\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"callData\",\"type\":\"bytes\"},{\"internalType\":\"bytes32\",\"name\":\"accountGasLimits\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"preVerificationGas\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"gasFees\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"paymasterAndData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structPackedUserOperation\",\"name\":\"op\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"opHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"missing\",\"type\":\"uint256\"}],\"name\":\"validateUserOp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
	ID:  "274b1b15ac9ea44103c36a4afbbe792b3d",
	Bin: "0x60a060405234801561000f575f5ffd5b50604051610dc9380380610dc983398101604081905261002e91610069565b5f80546001600160a01b0319166001600160a01b03928316179055166080526100a1565b6001600160a01b0381168114610066575f5ffd5b50565b5f5f6040838503121561007a575f5ffd5b825161008581610052565b602084015190925061009681610052565b809150509250929050565b608051610cfb6100ce5f395f81816103340152818161041c0152818161051001526105a60152610cfb5ff3fe608060405260043610610071575f3560e01c806347e1da2a1161004c57806347e1da2a1461015f57806352665dd4146101805780638da5cb5b1461019f578063b61d27f6146101d5575f5ffd5b80631626ba7e1461007c57806319822f7c146100b9578063431a1b97146100e6575f5ffd5b3661007857005b5f5ffd5b348015610087575f5ffd5b5061009b610096366004610863565b6101f4565b6040516001600160e01b031990911681526020015b60405180910390f35b3480156100c4575f5ffd5b506100d86100d33660046108ab565b610328565b6040519081526020016100b0565b3480156100f1575f5ffd5b50610133610100366004610911565b600160208190525f918252604090912080549101546001600160a01b03821691600160a01b900465ffffffffffff169083565b604080516001600160a01b03909416845265ffffffffffff9092166020840152908201526060016100b0565b34801561016a575f5ffd5b5061017e61017936600461096d565b610411565b005b34801561018b575f5ffd5b5061017e61019a366004610a0c565b610505565b3480156101aa575f5ffd5b505f546101bd906001600160a01b031681565b6040516001600160a01b0390911681526020016100b0565b3480156101e0575f5ffd5b5061017e6101ef366004610a4a565b61059b565b604080517f47e79534a245952e8b16893a336b85a3d9ea9fa8c573f3d803afb92a79469218602082015246918101919091523060608201525f9081906080016040516020818303038152906040528051906020012090505f817f9ec454651b5c1e21cf4ded8061170b79eea2910734a0a85b2c8112ea28a79b9487604051602001610289929190918252602082015260400190565b604051602081830303815290604052805190602001206040516020016102c692919061190160f01b81526002810192909252602282015260420190565b60408051601f1981840301815291905280516020909101205f549091506001600160a01b03166102f7828787610614565b6001600160a01b031614610313576001600160e01b031961031c565b630b135d3f60e11b5b925050505b9392505050565b5f336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161461037257604051631eb49d6d60e11b815260040160405180910390fd5b5f61038a84610385610100880188610aa2565b610614565b5f549091506001600160a01b038083169116146103ba576103b7816103b26060880188610aa2565b6106cf565b91505b8215610409576040515f90339085908381818185875af1925050503d805f81146103ff576040519150601f19603f3d011682016040523d82523d5f602084013e610404565b606091505b505050505b509392505050565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480159061045457505f546001600160a01b03163314155b80156104605750333014155b1561047e57604051631eb49d6d60e11b815260040160405180910390fd5b5f5b858110156104fc576104f487878381811061049d5761049d610ae5565b90506020020160208101906104b29190610911565b8686848181106104c4576104c4610ae5565b905060200201358585858181106104dd576104dd610ae5565b90506020028101906104ef9190610aa2565b6107a8565b600101610480565b50505050505050565b336001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000161480159061054857505f546001600160a01b03163314155b80156105545750333014155b1561057257604051631eb49d6d60e11b815260040160405180910390fd5b6001600160a01b0382165f90815260016020526040902081906105958282610af9565b50505050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015906105de57505f546001600160a01b03163314155b80156105ea5750333014155b1561060857604051631eb49d6d60e11b815260040160405180910390fd5b610595848484846107a8565b5f6041821461062457505f610321565b6001848484604081811061063a5761063a610ae5565b919091013560f81c905061065160205f8789610b57565b61065a91610b7e565b61066860406020888a610b57565b61067191610b7e565b604080515f8152602081018083529590955260ff909316928401929092526060830152608082015260a0016020604051602081039080840390855afa1580156106bc573d5f5f3e3d5ffd5b5050604051601f19015195945050505050565b6001600160a01b0383165f818152600160205260408120909115806106fc575080546001600160a01b0316155b1561070b576001915050610321565b635b0e93fb60e11b61071d8486610b9c565b6001600160e01b03191614610736576001915050610321565b5f806107458560048189610b57565b8101906107529190610be8565b50845491935091506001600160a01b0380841691161415806107775750826001015481115b156107885760019350505050610321565b505054600160a01b900460a01b65ffffffffffff60a01b16949350505050565b5f5f856001600160a01b03168585856040516107c5929190610cb6565b5f6040518083038185875af1925050503d805f81146107ff576040519150601f19603f3d011682016040523d82523d5f602084013e610804565b606091505b50915091508161081657805160208201fd5b505050505050565b5f5f83601f84011261082e575f5ffd5b50813567ffffffffffffffff811115610845575f5ffd5b60208301915083602082850101111561085c575f5ffd5b9250929050565b5f5f5f60408486031215610875575f5ffd5b83359250602084013567ffffffffffffffff811115610892575f5ffd5b61089e8682870161081e565b9497909650939450505050565b5f5f5f606084860312156108bd575f5ffd5b833567ffffffffffffffff8111156108d3575f5ffd5b840161012081870312156108e5575f5ffd5b95602085013595506040909401359392505050565b6001600160a01b038116811461090e575f5ffd5b50565b5f60208284031215610921575f5ffd5b8135610321816108fa565b5f5f83601f84011261093c575f5ffd5b50813567ffffffffffffffff811115610953575f5ffd5b6020830191508360208260051b850101111561085c575f5ffd5b5f5f5f5f5f5f60608789031215610982575f5ffd5b863567ffffffffffffffff811115610998575f5ffd5b6109a489828a0161092c565b909750955050602087013567ffffffffffffffff8111156109c3575f5ffd5b6109cf89828a0161092c565b909550935050604087013567ffffffffffffffff8111156109ee575f5ffd5b6109fa89828a0161092c565b979a9699509497509295939492505050565b5f5f8284036080811215610a1e575f5ffd5b8335610a29816108fa565b92506060601f1982011215610a3c575f5ffd5b506020830190509250929050565b5f5f5f5f60608587031215610a5d575f5ffd5b8435610a68816108fa565b935060208501359250604085013567ffffffffffffffff811115610a8a575f5ffd5b610a968782880161081e565b95989497509550505050565b5f5f8335601e19843603018112610ab7575f5ffd5b83018035915067ffffffffffffffff821115610ad1575f5ffd5b60200191503681900382131561085c575f5ffd5b634e487b7160e01b5f52603260045260245ffd5b8135610b04816108fa565b8154602084013565ffffffffffff81168114610b1e575f5ffd5b65ffffffffffff60a01b8160a01b1660018060a01b03841665ffffffffffff60d01b841617178455505050604082013560018201555050565b5f5f85851115610b65575f5ffd5b83861115610b71575f5ffd5b5050820193919092039150565b80356020831015610b96575f19602084900360031b1b165b92915050565b80356001600160e01b03198116906004841015610bcd576001600160e01b0319600485900360031b81901b82161691505b5092915050565b634e487b7160e01b5f52604160045260245ffd5b5f5f5f60608486031215610bfa575f5ffd5b8335610c05816108fa565b925060208401359150604084013567ffffffffffffffff811115610c27575f5ffd5b8401601f81018613610c37575f5ffd5b803567ffffffffffffffff811115610c5157610c51610bd4565b604051601f8201601f19908116603f0116810167ffffffffffffffff81118282101715610c8057610c80610bd4565b604052818152828201602001881015610c97575f5ffd5b816020840160208301375f602083830101528093505050509250925092565b818382375f910190815291905056fea264697066735822122097e3d41c6a5acf8c0f8669092150e086b22acb21ada79b11d6632087c92afd3b64736f6c63430009000033",
}

// ViThongMinh is an auto generated Go binding around an Ethereum contract.
type ViThongMinh struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *ViThongMinh) GetABI() abi.ABI {
	return c.abi
}

// NewViThongMinh creates a new instance of ViThongMinh.
func NewViThongMinh() *ViThongMinh {
	parsed, err := ViThongMinhMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &ViThongMinh{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *ViThongMinh) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address ep, address o) returns()
func (viThongMinh *ViThongMinh) PackConstructor(ep common.Address, o common.Address) []byte {
	enc, err := viThongMinh.abi.Pack("", ep, o)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb61d27f6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function execute(address to, uint256 value, bytes data) returns()
func (viThongMinh *ViThongMinh) PackExecute(to common.Address, value *big.Int, data []byte) []byte {
	enc, err := viThongMinh.abi.Pack("execute", to, value, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecute is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb61d27f6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function execute(address to, uint256 value, bytes data) returns()
func (viThongMinh *ViThongMinh) TryPackExecute(to common.Address, value *big.Int, data []byte) ([]byte, error) {
	return viThongMinh.abi.Pack("execute", to, value, data)
}

// PackExecuteBatch is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x47e1da2a.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function executeBatch(address[] to, uint256[] value, bytes[] data) returns()
func (viThongMinh *ViThongMinh) PackExecuteBatch(to []common.Address, value []*big.Int, data [][]byte) []byte {
	enc, err := viThongMinh.abi.Pack("executeBatch", to, value, data)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackExecuteBatch is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x47e1da2a.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function executeBatch(address[] to, uint256[] value, bytes[] data) returns()
func (viThongMinh *ViThongMinh) TryPackExecuteBatch(to []common.Address, value []*big.Int, data [][]byte) ([]byte, error) {
	return viThongMinh.abi.Pack("executeBatch", to, value, data)
}

// PackIsValidSignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1626ba7e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function isValidSignature(bytes32 h, bytes sig) view returns(bytes4)
func (viThongMinh *ViThongMinh) PackIsValidSignature(h [32]byte, sig []byte) []byte {
	enc, err := viThongMinh.abi.Pack("isValidSignature", h, sig)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackIsValidSignature is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1626ba7e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function isValidSignature(bytes32 h, bytes sig) view returns(bytes4)
func (viThongMinh *ViThongMinh) TryPackIsValidSignature(h [32]byte, sig []byte) ([]byte, error) {
	return viThongMinh.abi.Pack("isValidSignature", h, sig)
}

// UnpackIsValidSignature is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x1626ba7e.
//
// Solidity: function isValidSignature(bytes32 h, bytes sig) view returns(bytes4)
func (viThongMinh *ViThongMinh) UnpackIsValidSignature(data []byte) ([4]byte, error) {
	out, err := viThongMinh.abi.Unpack("isValidSignature", data)
	if err != nil {
		return *new([4]byte), err
	}
	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)
	return out0, nil
}

// PackOwner is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8da5cb5b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function owner() view returns(address)
func (viThongMinh *ViThongMinh) PackOwner() []byte {
	enc, err := viThongMinh.abi.Pack("owner")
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
func (viThongMinh *ViThongMinh) TryPackOwner() ([]byte, error) {
	return viThongMinh.abi.Pack("owner")
}

// UnpackOwner is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (viThongMinh *ViThongMinh) UnpackOwner(data []byte) (common.Address, error) {
	out, err := viThongMinh.abi.Unpack("owner", data)
	if err != nil {
		return *new(common.Address), err
	}
	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	return out0, nil
}

// PackSessions is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x431a1b97.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function sessions(address ) view returns(address target, uint48 until, uint256 limit)
func (viThongMinh *ViThongMinh) PackSessions(arg0 common.Address) []byte {
	enc, err := viThongMinh.abi.Pack("sessions", arg0)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSessions is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x431a1b97.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function sessions(address ) view returns(address target, uint48 until, uint256 limit)
func (viThongMinh *ViThongMinh) TryPackSessions(arg0 common.Address) ([]byte, error) {
	return viThongMinh.abi.Pack("sessions", arg0)
}

// SessionsOutput serves as a container for the return parameters of contract
// method Sessions.
type SessionsOutput struct {
	Target common.Address
	Until  *big.Int
	Limit  *big.Int
}

// UnpackSessions is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x431a1b97.
//
// Solidity: function sessions(address ) view returns(address target, uint48 until, uint256 limit)
func (viThongMinh *ViThongMinh) UnpackSessions(data []byte) (SessionsOutput, error) {
	out, err := viThongMinh.abi.Unpack("sessions", data)
	outstruct := new(SessionsOutput)
	if err != nil {
		return *outstruct, err
	}
	outstruct.Target = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Until = abi.ConvertType(out[1], new(big.Int)).(*big.Int)
	outstruct.Limit = abi.ConvertType(out[2], new(big.Int)).(*big.Int)
	return *outstruct, nil
}

// PackSetSession is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52665dd4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function setSession(address key, (address,uint48,uint256) s) returns()
func (viThongMinh *ViThongMinh) PackSetSession(key common.Address, s ViThongMinhSession) []byte {
	enc, err := viThongMinh.abi.Pack("setSession", key, s)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackSetSession is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x52665dd4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function setSession(address key, (address,uint48,uint256) s) returns()
func (viThongMinh *ViThongMinh) TryPackSetSession(key common.Address, s ViThongMinhSession) ([]byte, error) {
	return viThongMinh.abi.Pack("setSession", key, s)
}

// PackValidateUserOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19822f7c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function validateUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op, bytes32 opHash, uint256 missing) returns(uint256 data)
func (viThongMinh *ViThongMinh) PackValidateUserOp(op PackedUserOperation, opHash [32]byte, missing *big.Int) []byte {
	enc, err := viThongMinh.abi.Pack("validateUserOp", op, opHash, missing)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackValidateUserOp is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x19822f7c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function validateUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op, bytes32 opHash, uint256 missing) returns(uint256 data)
func (viThongMinh *ViThongMinh) TryPackValidateUserOp(op PackedUserOperation, opHash [32]byte, missing *big.Int) ([]byte, error) {
	return viThongMinh.abi.Pack("validateUserOp", op, opHash, missing)
}

// UnpackValidateUserOp is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x19822f7c.
//
// Solidity: function validateUserOp((address,uint256,bytes,bytes,bytes32,uint256,bytes32,bytes,bytes) op, bytes32 opHash, uint256 missing) returns(uint256 data)
func (viThongMinh *ViThongMinh) UnpackValidateUserOp(data []byte) (*big.Int, error) {
	out, err := viThongMinh.abi.Unpack("validateUserOp", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// UnpackError attempts to decode the provided error data using user-defined
// error definitions.
func (viThongMinh *ViThongMinh) UnpackError(raw []byte) (any, error) {
	if bytes.Equal(raw[:4], viThongMinh.abi.Errors["NotAllowed"].ID.Bytes()[:4]) {
		return viThongMinh.UnpackNotAllowedError(raw[4:])
	}
	return nil, errors.New("Unknown error")
}

// ViThongMinhNotAllowed represents a NotAllowed error raised by the ViThongMinh contract.
type ViThongMinhNotAllowed struct {
}

// ErrorID returns the hash of canonical representation of the error's signature.
//
// Solidity: error NotAllowed()
func ViThongMinhNotAllowedErrorID() common.Hash {
	return common.HexToHash("0x3d693ada2b7d6a2edee20ea0cf19d7267a84cc4ae96aafe9d465faf4dde58518")
}

// UnpackNotAllowedError is the Go binding used to decode the provided
// error data into the corresponding Go error struct.
//
// Solidity: error NotAllowed()
func (viThongMinh *ViThongMinh) UnpackNotAllowedError(raw []byte) (*ViThongMinhNotAllowed, error) {
	out := new(ViThongMinhNotAllowed)
	if err := viThongMinh.abi.UnpackIntoInterface(out, "NotAllowed", raw); err != nil {
		return nil, err
	}
	return out, nil
}
