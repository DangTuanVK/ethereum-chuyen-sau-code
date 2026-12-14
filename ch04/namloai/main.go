// Cùng một lệnh chuyển token viết bằng năm loại giao dịch.
package main

import (
	"fmt"
	"math/big"

	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/kzg4844"
	"github.com/ethereum/go-ethereum/params"
	"github.com/holiman/uint256"
)

func main() {
	token := crypto.CreateAddress(mang.Alice, 0)
	data := hopdong.NewToken().PackTransfer(mang.Bob, big.NewInt(70))
	tip, cap := big.NewInt(1e9), big.NewInt(20e9)
	id := big.NewInt(1)
	access := types.AccessList{{Address: token, StorageKeys: []common.Hash{{1}, {2}}}}
	auth := mang.Must(types.SignSetCode(mang.BobKey, types.SetCodeAuthorization{ChainID: *uint256.NewInt(1), Address: token, Nonce: 0}))
	blob := new(kzg4844.Blob)
	c := mang.Must(kzg4844.BlobToCommitment(blob))
	proofs := mang.Must(kzg4844.ComputeCellProofs(blob))
	side := types.NewBlobTxSidecar(types.BlobSidecarVersion1, []kzg4844.Blob{*blob}, []kzg4844.Commitment{c}, proofs)
	u := uint256.MustFromBig
	fmt.Printf("calldata (%d byte): %x\n", len(data), data)
	fmt.Println("loại  byte  byte kèm blob  gas nội tại  hash")
	for _, in := range []types.TxData{
		&types.LegacyTx{Nonce: 1, GasPrice: cap, Gas: 100000, To: &token, Data: data},
		&types.AccessListTx{ChainID: id, Nonce: 1, GasPrice: cap, Gas: 100000, To: &token, Data: data, AccessList: access},
		&types.DynamicFeeTx{ChainID: id, Nonce: 1, GasTipCap: tip, GasFeeCap: cap, Gas: 100000, To: &token, Data: data},
		&types.BlobTx{ChainID: u(id), Nonce: 1, GasTipCap: u(tip), GasFeeCap: u(cap), Gas: 100000, To: token, Data: data, BlobFeeCap: uint256.NewInt(1e9), BlobHashes: side.BlobHashes(), Sidecar: side},
		&types.SetCodeTx{ChainID: u(id), Nonce: 1, GasTipCap: u(tip), GasFeeCap: u(cap), Gas: 100000, To: token, Data: data, AuthList: []types.SetCodeAuthorization{auth}},
	} {
		tx := mang.Must(types.SignNewTx(mang.AliceKey, types.LatestSignerForChainID(id), in))
		full := len(mang.Must(tx.MarshalBinary()))
		bare := mang.Must(tx.WithoutBlobTxSidecar().MarshalBinary())
		rules := params.MainnetChainConfig.Rules(big.NewInt(26618941), true, 1797136115)
		gas := mang.Must(core.IntrinsicGas(tx.Data(), tx.AccessList(), tx.SetCodeAuthorizations(), mang.Alice, tx.To(), new(uint256.Int), rules))
		fmt.Printf("%4d  %4d  %13d  %11d  %x...\n", tx.Type(), len(bare), full, gas, crypto.Keccak256(bare)[:8])
		if h := crypto.Keccak256Hash(bare); h != tx.Hash() {
			panic("hash sai")
		}
	}
}
