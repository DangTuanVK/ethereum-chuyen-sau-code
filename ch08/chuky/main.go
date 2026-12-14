// Băm và ký dữ liệu có cấu trúc theo EIP-712; phát lại chữ ký.
package main

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"ethbook/ch05/geth"
	"ethbook/ch08/thu"
	"ethbook/hopdong"
	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

func k(b ...[]byte) []byte { return crypto.Keccak256(b...) }

func num(n *big.Int) []byte { return common.LeftPadBytes(n.Bytes(), 32) }

func addr(a common.Address) []byte { return common.LeftPadBytes(a[:], 32) }

// digest ghép tiền tố 0x1901, giá trị phân miền và hash của thông điệp.
func digest(domain, msg []byte) []byte { return k([]byte{0x19, 0x01}, domain, msg) }

func domain(name, version string, chain int64, c common.Address) []byte {
	return k(k([]byte("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)")),
		k([]byte(name)), k([]byte(version)), num(big.NewInt(chain)), addr(c))
}

func sign(key *ecdsa.PrivateKey, h []byte) (v uint8, r, s [32]byte) {
	sig := mang.Must(crypto.Sign(h, key))
	copy(r[:], sig[:32])
	copy(s[:], sig[32:64])
	return sig[64] + 27, r, s
}

func main() {
	fmt.Println("== ví dụ Mail của EIP-712")
	person := []byte("Person(string name,address wallet)")
	cow, bob := common.HexToAddress("0xCD2a3d9F938E13CD947Ec05AbC7FE734Df8DD826"), common.HexToAddress("0xbBbBBBBbbBBBbbbBbbBbbbbBBbBbbbbBbBbbBBbB")
	hp := func(name string, w common.Address) []byte { return k(k(person), k([]byte(name)), addr(w)) }
	mailType := append([]byte("Mail(Person from,Person to,string contents)"), person...)
	msg := k(k(mailType), hp("Cow", cow), hp("Bob", bob), k([]byte("Hello, Bob!")))
	dom := domain("Ether Mail", "1", 1, common.HexToAddress("0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC"))
	h := digest(dom, msg)
	fmt.Printf("phân miền %x\nthông điệp %x\ngiá trị ký %x\n", dom, msg, h)
	sig := common.FromHex("0x4355c47d63924e8a72e509b65029052eb6c299d53a04e167c5775fd466751c9d07299936d304c153f6443dfa05f40ff007d72911b6f72307f996231605b915621c")
	sig[64] -= 27
	pub := mang.Must(crypto.SigToPub(h, sig))
	fmt.Println("người ký khôi phục từ chữ ký trong EIP:", crypto.PubkeyToAddress(*pub), crypto.PubkeyToAddress(*pub) == cow)
	td := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {{Name: "name", Type: "string"}, {Name: "version", Type: "string"}, {Name: "chainId", Type: "uint256"}, {Name: "verifyingContract", Type: "address"}},
			"Person":       {{Name: "name", Type: "string"}, {Name: "wallet", Type: "address"}},
			"Mail":         {{Name: "from", Type: "Person"}, {Name: "to", Type: "Person"}, {Name: "contents", Type: "string"}},
		},
		PrimaryType: "Mail",
		Domain:      apitypes.TypedDataDomain{Name: "Ether Mail", Version: "1", ChainId: (*math.HexOrDecimal256)(big.NewInt(1)), VerifyingContract: "0xCcCCccccCCCCcCCCCCCcCcCccCcCCCcCcccccccC"},
		Message: apitypes.TypedDataMessage{
			"from": map[string]any{"name": "Cow", "wallet": cow.Hex()}, "to": map[string]any{"name": "Bob", "wallet": bob.Hex()}, "contents": "Hello, Bob!"},
	}
	g, _, err := apitypes.TypedDataAndHash(td)
	fmt.Printf("Geth tính %x %v %v\n", g, common.Bytes2Hex(g) == common.Bytes2Hex(h), err)

	fmt.Println("== permit")
	zero := new(big.Int)
	e := thu.New()
	gp := hopdong.NewGiayPhep()
	t := e.Deploy("GiayPhep", mang.Alice, zero, hopdong.GiayPhepMetaData.Bin, nil)
	typ := k([]byte("Permit(address owner,address spender,uint256 value,uint256 nonce,uint256 deadline)"))
	dl := big.NewInt(geth.OsakaTime + 3600)
	permit := func(chain int64, c common.Address, nonce int64) []byte {
		return digest(domain("Token Sach", "1", chain, c), k(typ, addr(mang.Alice), addr(mang.Bob), num(big.NewInt(70)), num(big.NewInt(nonce)), num(dl)))
	}
	on := mang.Must(gp.UnpackDOMAINSEPARATOR(e.Must(mang.Bob, t, zero, gp.PackDOMAINSEPARATOR())))
	fmt.Println("giá trị phân miền khớp với hợp đồng:", common.Hash(on) == common.BytesToHash(domain("Token Sach", "1", 1, t)))
	try := func(name string, h []byte, d *big.Int) {
		v, r, s := sign(mang.AliceKey, h)
		ret, err := e.Call(mang.Carol, t, zero, gp.PackPermit(mang.Alice, mang.Bob, big.NewInt(70), d, v, r, s))
		res := "chấp nhận"
		if err != nil {
			x, _ := gp.UnpackError(ret)
			res = fmt.Sprintf("từ chối, %T", x)
		}
		fmt.Printf("  %-34s %s\n", name, res)
	}
	try("ký cho chuỗi 10", permit(10, t, 0), dl)
	try("ký cho hợp đồng khác", permit(1, mang.Carol, 0), dl)
	try("ký với nonce 1", permit(1, t, 1), dl)
	try("ký đúng, Carol gửi hộ", permit(1, t, 0), dl)
	gas := e.Gas
	try("gửi lại chữ ký vừa dùng", permit(1, t, 0), dl)
	try("quá hạn", permit(1, t, 1), big.NewInt(geth.OsakaTime-1))
	allow := mang.Must(gp.UnpackAllowance(e.Must(mang.Bob, t, zero, gp.PackAllowance(mang.Alice, mang.Bob))))
	fmt.Println("allowance[Alice][Bob] =", allow, "| gas khung của permit", gas)

	fmt.Println("== chữ ký không có nonce")
	rb := hopdong.NewRutBangChuKy()
	q := e.Deploy("RutBangChuKy", mang.Alice, zero, hopdong.RutBangChuKyMetaData.Bin, nil)
	e.Must(mang.Alice, q, thu.Eth(5), rb.PackDeposit())
	e.Must(mang.Bob, q, thu.Eth(3), rb.PackDeposit())
	v, r, s := sign(mang.AliceKey, k(addr(mang.Alice), addr(mang.Carol), num(thu.Eth(1))))
	c0 := e.Balance(mang.Carol)
	n := 0
	for ; ; n++ {
		if _, err := e.Call(mang.Carol, q, zero, rb.PackWithdrawFor(mang.Alice, mang.Carol, thu.Eth(1), v, r, s)); err != nil {
			break
		}
	}
	fmt.Println("Alice ký một lần rút 1 ETH; Carol dùng được", n, "lần, nhận", thu.Show(new(big.Int).Sub(e.Balance(mang.Carol), c0)))
}
