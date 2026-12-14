// Package vi4337 chuẩn bị EntryPoint v0.9 thật và các hàm tạo, ký, gửi UserOperation.
package vi4337

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Địa chỉ trên mạng chính của EntryPoint v0.9 và hợp đồng SenderCreator đi kèm
// (địa chỉ CREATE của EntryPoint với nonce 1).
var (
	EntryPoint    = common.HexToAddress("0x433709009B8330FDa32311DF1C2AFA402eD8D009")
	SenderCreator = crypto.CreateAddress(EntryPoint, 1)
)

// hash mã đã triển khai, để phát hiện nút RPC trả dữ liệu khác.
var codeHash = map[common.Address]common.Hash{
	EntryPoint:    common.HexToHash("0x14ee3fe0191de027aecf20ffd7dbd985f5023b898fa429485d2dfe2286b42750"),
	SenderCreator: common.HexToHash("0xa7d4dd260bca9c96da49f7c0682fdda7f0074694d935815a336d3e60ee3ec6ad"),
}

// Code trả về mã của hợp đồng trên mạng chính, lưu lại ở thư mục đệm của người dùng.
func Code(a common.Address) []byte {
	dir := filepath.Join(mang.Must(os.UserCacheDir()), "ethbook")
	mang.Must(0, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, a.Hex()+".bin")
	code, err := os.ReadFile(path)
	if err != nil {
		url := os.Getenv("RPC")
		if url == "" {
			url = "https://ethereum-rpc.publicnode.com"
		}
		code = mang.Must(mang.Must(ethclient.Dial(url)).CodeAt(context.Background(), a, nil))
		mang.Must(0, os.WriteFile(path, code, 0o644))
	}
	if h := crypto.Keccak256Hash(code); h != codeHash[a] {
		log.Fatalf("mã của %v có hash %v, khác giá trị dự kiến", a, h)
	}
	return code
}

// Alloc là phần trạng thái gốc chứa EntryPoint thật.
func Alloc() types.GenesisAlloc {
	return types.GenesisAlloc{
		EntryPoint:    {Code: Code(EntryPoint), Nonce: 2, Balance: new(big.Int)},
		SenderCreator: {Code: Code(SenderCreator), Nonce: 1, Balance: new(big.Int)},
	}
}

type Op = hopdong.PackedUserOperation

// Pack ghép hai số 128 bit thành một từ 32 byte.
func Pack(hi, lo uint64) (w [32]byte) {
	new(big.Int).SetUint64(hi).FillBytes(w[:16])
	new(big.Int).SetUint64(lo).FillBytes(w[16:])
	return w
}

var packedType = crypto.Keccak256([]byte("PackedUserOperation(address sender,uint256 nonce,bytes initCode,bytes callData,bytes32 accountGasLimits,uint256 preVerificationGas,bytes32 gasFees,bytes paymasterAndData)"))

func word(v *big.Int) []byte { return common.BigToHash(v).Bytes() }

// Hash tính userOpHash theo EIP-712, độc lập với EntryPoint.
func Hash(op Op, chainID *big.Int) common.Hash {
	k := func(b ...[]byte) []byte { return crypto.Keccak256(b...) }
	domain := k(k([]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)")),
		k([]byte("ERC4337")), k([]byte("1")), word(chainID), common.LeftPadBytes(EntryPoint[:], 32))
	msg := k(packedType, common.LeftPadBytes(op.Sender[:], 32), word(op.Nonce), k(op.InitCode), k(op.CallData),
		op.AccountGasLimits[:], word(op.PreVerificationGas), op.GasFees[:], k(op.PaymasterAndData))
	return common.Hash(k([]byte{0x19, 1}, domain, msg))
}

// Sign ký một giá trị băm và đổi v thành 27 hoặc 28.
func Sign(h common.Hash, key *ecdsa.PrivateKey) []byte {
	sig := mang.Must(crypto.Sign(h[:], key))
	sig[64] += 27
	return sig
}

// Reason đọc lỗi FailedOp hoặc FailedOpWithRevert.
func Reason(data []byte) string {
	e, err := hopdong.NewIEntryPoint().UnpackError(data)
	if err != nil {
		return fmt.Sprintf("0x%x", data)
	}
	switch e := e.(type) {
	case *hopdong.IEntryPointFailedOp:
		return fmt.Sprintf("thao tác %v: %s", e.OpIndex, e.Reason)
	case *hopdong.IEntryPointFailedOpWithRevert:
		return fmt.Sprintf("thao tác %v: %s (0x%x)", e.OpIndex, e.Reason, e.Inner[:min(4, len(e.Inner))])
	}
	return fmt.Sprint(e)
}
