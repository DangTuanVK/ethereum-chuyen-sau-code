// Gộp chữ ký BLS trên BLS12-381 và tấn công khóa giả mạo.
package main

import (
	"fmt"
	"time"

	blst "github.com/supranational/blst/bindings/go"
)

var (
	dst    = []byte("BLS_SIG_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_")
	dstPop = []byte("BLS_POP_BLS12381G2_XMD:SHA-256_SSWU_RO_POP_")
)

type (
	PK  = blst.P1Affine
	Sig = blst.P2Affine
)

func key(b byte) *blst.SecretKey {
	ikm := make([]byte, 32)
	for i := range ikm {
		ikm[i] = b
	}
	return blst.KeyGen(ikm)
}

func main() {
	msg := []byte("chứng thực khối ở slot 15859341")
	var pks []*PK
	var sigs []*Sig
	for i := byte(1); i <= 3; i++ {
		sk := key(i)
		pks = append(pks, new(PK).From(sk))
		sigs = append(sigs, new(Sig).Sign(sk, msg, dst))
	}
	agg := new(blst.P2Aggregate)
	agg.Aggregate(sigs, true)
	a := agg.ToAffine()
	fmt.Printf("khóa công khai %d byte, chữ ký gộp %d byte: %x...\n", len(pks[0].Compress()), len(a.Compress()), a.Compress()[:8])
	fmt.Println("ba khóa, cùng thông điệp:", a.FastAggregateVerify(true, pks, msg, dst))
	fmt.Println("thiếu một khóa:", a.FastAggregateVerify(true, pks[:2], msg, dst))

	// Tấn công: pk' = xG - pk1, không cần khóa bí mật của nạn nhân.
	x := key(9)
	neg := new(blst.P1)
	neg.FromAffine(new(PK).From(x))
	neg.SubAssign(pks[0])
	rogue := neg.ToAffine()
	forged := new(Sig).Sign(x, msg, dst)
	fmt.Println("chữ ký giả dưới tên {nạn nhân, kẻ tấn công}:", forged.FastAggregateVerify(true, []*PK{pks[0], rogue}, msg, dst))
	// Kẻ tấn công không biết khóa bí mật ứng với pk' nên không ký được PoP.
	pop := new(Sig).Sign(x, rogue.Compress(), dstPop)
	fmt.Println("bằng chứng sở hữu khóa của kẻ tấn công:", pop.Verify(true, rogue, true, rogue.Compress(), dstPop))

	// Thời gian kiểm tra theo số người ký.
	const n = 512
	var ps []*PK
	var ss []*Sig
	for i := 0; i < n; i++ {
		ikm := make([]byte, 32)
		ikm[0], ikm[1] = byte(i), byte(i>>8)
		sk := blst.KeyGen(ikm)
		ps, ss = append(ps, new(PK).From(sk)), append(ss, new(Sig).Sign(sk, msg, dst))
	}
	t := time.Now()
	for i := range ps {
		if !ss[i].Verify(false, ps[i], false, msg, dst) {
			panic(i)
		}
	}
	each := time.Since(t)
	ag := new(blst.P2Aggregate)
	ag.Aggregate(ss, false)
	t = time.Now()
	ok := ag.ToAffine().FastAggregateVerify(false, ps, msg, dst)
	fmt.Printf("%d chữ ký: từng cái %v, gộp %v (%v)\n", n, each.Round(time.Millisecond), time.Since(t).Round(10*time.Microsecond), ok)
}
