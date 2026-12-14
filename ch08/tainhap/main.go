// Tái hiện lỗi tái nhập, đọc cây lời gọi và kiểm tra các cách sửa.
package main

import (
	"fmt"
	"math/big"

	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	sigs := map[string]string{}
	for _, s := range []string{"deposit()", "withdraw()", "attack(uint256)", "attack()", "move(address,uint256)", "balanceOf(address)"} {
		sigs[common.Bytes2Hex(crypto.Keccak256([]byte(s))[:4])] = s
	}
	q, t := hopdong.NewQuyLoi(), hopdong.NewTaiNhap()
	for _, v := range []struct{ name, bin string }{{"QuyLoi", hopdong.QuyLoiMetaData.Bin}, {"QuyThuTu", hopdong.QuyThuTuMetaData.Bin}, {"QuyKhoaThieu", hopdong.QuyKhoaThieuMetaData.Bin}} {
		e := thu.New()
		quy := e.Deploy(v.name, mang.Alice, new(big.Int), v.bin, nil)
		e.Must(mang.Alice, quy, thu.Eth(10), q.PackDeposit())
		// Rút bình thường, đo gas.
		e.Must(mang.Bob, quy, thu.Eth(1), q.PackDeposit())
		e.Must(mang.Bob, quy, new(big.Int), q.PackWithdraw())
		gas := e.Gas
		x := e.Deploy("TaiNhap", mang.Carol, new(big.Int), hopdong.TaiNhapMetaData.Bin, t.PackConstructor(quy))
		fmt.Printf("== %s: trước tấn công có %s, gas khung của withdraw %d\n", v.name, thu.Show(e.Balance(quy)), gas)
		err := e.Trace(mang.Carol, x, thu.Eth(1), t.PackAttack(big.NewInt(3)), sigs)
		total := new(big.Int).SetBytes(e.Must(mang.Alice, quy, new(big.Int), hopdong.NewQuyLoi().PackTotal()))
		fmt.Printf("kết quả: lỗi %v, quỹ còn %s, sổ ghi %s, bên tấn công có %s\n\n", err, thu.Show(e.Balance(quy)), thu.Show(total), thu.Show(e.Balance(x)))
	}

	// Tái nhập chéo: withdraw có khóa, move không có khóa.
	e := thu.New()
	quy := e.Deploy("QuyKhoaThieu", mang.Alice, new(big.Int), hopdong.QuyKhoaThieuMetaData.Bin, nil)
	e.Must(mang.Alice, quy, thu.Eth(10), q.PackDeposit())
	tc := hopdong.NewTaiNhapCheo()
	x := e.Deploy("TaiNhapCheo", mang.Carol, new(big.Int), hopdong.TaiNhapCheoMetaData.Bin, tc.PackConstructor(quy, mang.Carol))
	fmt.Println("== tái nhập chéo qua move")
	err := e.Trace(mang.Carol, x, thu.Eth(1), tc.PackAttack(), sigs)
	owed := new(big.Int).SetBytes(e.Must(mang.Carol, quy, new(big.Int), q.PackBalanceOf(mang.Carol)))
	fmt.Printf("kết quả: lỗi %v, TaiNhapCheo có %s, Carol còn được rút %s\n", err, thu.Show(e.Balance(x)), thu.Show(owed))
	e.Must(mang.Carol, quy, new(big.Int), q.PackWithdraw())
	fmt.Println("sau khi Carol rút, quỹ còn", thu.Show(e.Balance(quy)), "trong khi Alice đã gửi 10 ETH")
}
