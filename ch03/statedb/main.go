// StateDB: ảnh chụp, hoàn tác và gốc trạng thái.
package main

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/holiman/uint256"
)

var rules = params.MainnetChainConfig.Rules(big.NewInt(26618941), true, 1797136115) // Osaka

func eth(n uint64) *uint256.Int {
	return new(uint256.Int).Mul(uint256.NewInt(n), uint256.NewInt(params.Ether))
}

func main() {
	alice := common.HexToAddress("0x9d8A62f656a8d1615C1294fd71e9CFb3E4855A4F")
	bob := common.HexToAddress("0x3535353535353535353535353535353535353535")
	token := common.HexToAddress("0x72665d3e94Cb4f374b7728F1ab21A3115C4D50Eb")
	slot := common.HexToHash("0x01")

	db := state.NewDatabaseForTesting()
	s, err := state.New(types.EmptyRootHash, db)
	if err != nil {
		panic(err)
	}
	s.AddBalance(alice, eth(5), tracing.BalanceChangeUnspecified)
	s.SetNonce(token, 1, tracing.NonceChangeUnspecified)
	s.SetState(token, slot, common.BigToHash(common.Big256))
	r1 := s.IntermediateRoot(rules)
	fmt.Printf("gốc sau bước chuẩn bị:   %x\n", r1[:8])

	id := s.Snapshot()
	s.SubBalance(alice, eth(2), tracing.BalanceChangeTransfer)
	s.AddBalance(bob, eth(2), tracing.BalanceChangeTransfer)
	s.SetState(token, slot, common.HexToHash("0x07"))
	fmt.Println("trong khung gọi:  Alice", s.GetBalance(alice), "Bob", s.GetBalance(bob), "ô nhớ", s.GetState(token, slot).Big())
	s.RevertToSnapshot(id)
	fmt.Println("sau khi hoàn tác: Alice", s.GetBalance(alice), "Bob tồn tại:", s.Exist(bob), "ô nhớ", s.GetState(token, slot).Big())
	r2 := s.IntermediateRoot(rules)
	fmt.Printf("gốc sau khi hoàn tác:    %x, không đổi: %v\n", r2[:8], r1 == r2)

	s.AddBalance(bob, new(uint256.Int), tracing.BalanceChangeTransfer) // chạm tài khoản rỗng
	r3 := s.IntermediateRoot(rules)
	fmt.Printf("gốc sau khi gửi 0 wei:   %x, không đổi: %v\n", r3[:8], r3 == r1)

	s.SetState(token, slot, common.Hash{}) // ghi 0 là xóa ô nhớ
	s.IntermediateRoot(rules)
	fmt.Println("storageRoot rỗng sau khi ghi 0:", s.GetStorageRoot(token) == types.EmptyRootHash)
	root, err := s.Commit(rules, 1)
	if err != nil {
		panic(err)
	}
	enc, _ := rlp.EncodeToBytes(&types.StateAccount{Balance: eth(5), Root: types.EmptyRootHash, CodeHash: types.EmptyCodeHash[:]})
	fmt.Printf("gốc đã ghi:              %x\nRLP tài khoản Alice (%d byte): %x\n", root[:8], len(enc), enc)
}
