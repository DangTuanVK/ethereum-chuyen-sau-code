// Từ entropy tới địa chỉ: cụm từ khôi phục BIP-39, khóa phân cấp BIP-32, đường dẫn BIP-44
// và tệp lưu khóa của Geth. Mọi bước được đối chiếu với véc-tơ kiểm thử trong văn bản BIP.
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/crypto/ripemd160"
)

//go:embed english.txt
var wordFile string

var words = strings.Fields(wordFile)

// mnemonic đổi entropy (16 tới 32 byte, bội của 4) thành cụm từ theo BIP-39.
func mnemonic(ent []byte) []string {
	sum := sha256.Sum256(ent)
	n := new(big.Int).SetBytes(append(append([]byte{}, ent...), sum[0])) // entropy nối 8 bit đầu của SHA-256
	cs := len(ent) * 8 / 32                                              // số bit kiểm tra
	n.Rsh(n, uint(8-cs))                                                 // chỉ giữ cs bit kiểm tra
	count := (len(ent)*8 + cs) / 11
	out := make([]string, count)
	mask := big.NewInt(2047)
	for i := count - 1; i >= 0; i-- {
		out[i] = words[new(big.Int).And(n, mask).Int64()]
		n.Rsh(n, 11)
	}
	return out
}

// seed tính hạt giống 64 byte từ cụm từ và mật khẩu phụ.
func seed(m []string, pass string) []byte {
	return pbkdf2.Key([]byte(strings.Join(m, " ")), []byte("mnemonic"+pass), 2048, 64, sha512.New)
}

// xkey là một khóa bí mật mở rộng của BIP-32.
type xkey struct {
	k, c     []byte // khóa bí mật và mã chuỗi, mỗi phần 32 byte
	depth    byte
	parentFP []byte // 4 byte đầu của HASH160 khóa công khai cha
	index    uint32
}

const hard = uint32(1) << 31

func hmac512(key, data []byte) []byte {
	h := hmac.New(sha512.New, key)
	h.Write(data)
	return h.Sum(nil)
}

func master(s []byte) xkey {
	I := hmac512([]byte("Bitcoin seed"), s)
	return xkey{k: I[:32], c: I[32:], parentFP: make([]byte, 4)}
}

func (x xkey) pub() []byte {
	return crypto.CompressPubkey(&mang.Must(crypto.ToECDSA(x.k)).PublicKey)
}

// child là hàm CKDpriv của BIP-32.
func (x xkey) child(i uint32) xkey {
	var data []byte
	if i >= hard {
		data = append([]byte{0}, x.k...)
	} else {
		data = x.pub()
	}
	data = binary.BigEndian.AppendUint32(data, i)
	I := hmac512(x.c, data)
	n := crypto.S256().Params().N
	k := new(big.Int).Add(new(big.Int).SetBytes(I[:32]), new(big.Int).SetBytes(x.k))
	k.Mod(k, n)
	fp := hash160(x.pub())[:4]
	return xkey{k: k.FillBytes(make([]byte, 32)), c: I[32:], depth: x.depth + 1, parentFP: fp, index: i}
}

func (x xkey) path(p ...uint32) xkey {
	for _, i := range p {
		x = x.child(i)
	}
	return x
}

func (x xkey) key() *ecdsa.PrivateKey { return mang.Must(crypto.ToECDSA(x.k)) }

// xprv viết khóa mở rộng theo định dạng Base58Check của BIP-32, để so với véc-tơ kiểm thử.
func (x xkey) xprv() string {
	b := []byte{0x04, 0x88, 0xAD, 0xE4, x.depth}
	b = append(b, x.parentFP...)
	b = binary.BigEndian.AppendUint32(b, x.index)
	b = append(b, x.c...)
	b = append(append(b, 0), x.k...)
	h1 := sha256.Sum256(b)
	h2 := sha256.Sum256(h1[:])
	return base58(append(b, h2[:4]...))
}

func hash160(b []byte) []byte {
	h := sha256.Sum256(b)
	r := ripemd160.New()
	r.Write(h[:])
	return r.Sum(nil)
}

func base58(b []byte) string {
	const alpha = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	n := new(big.Int).SetBytes(b)
	var out []byte
	r, m := new(big.Int), big.NewInt(58)
	for n.Sign() > 0 {
		n.DivMod(n, m, r)
		out = append(out, alpha[r.Int64()])
	}
	for _, v := range b {
		if v != 0 {
			break
		}
		out = append(out, '1')
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

func main() {
	// 1. Sinh khóa ngẫu nhiên như Geth.
	k := mang.Must(crypto.GenerateKey())
	n := crypto.S256().Params().N
	fmt.Printf("== 1. Khóa ngẫu nhiên: 1 <= d < n: %v; địa chỉ có %d byte (đổi ở mỗi lần chạy)\n", k.D.Sign() > 0 && k.D.Cmp(n) < 0, len(crypto.PubkeyToAddress(k.PublicKey)))

	// 2. BIP-39 trên hai véc-tơ kiểm thử.
	fmt.Println("== 2. BIP-39")
	for _, v := range []struct{ ent, want, seed string }{
		{"00000000000000000000000000000000", "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about",
			"c55257c360c07c72029aebc1b53c05ed0362ada38ead3e3e9efa3708e53495531f09a6987599d18264c1e1c92f2cf141630c7a3c4ab7c81b2f001698e7463b04"},
		{"7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f7f", "legal winner thank year wave sausage worth useful legal winner thank yellow",
			"2e8905819b8723fe2c1d161860e5ee1830318dbf49a83bd451cfb8440c28bd6fa457fe1296106559a3c80937a1c1069be3a3a5bd381ee6260e8d9739fce1f607"},
	} {
		ent := mang.Must(hex.DecodeString(v.ent))
		m := mnemonic(ent)
		s := seed(m, "TREZOR")
		fmt.Printf("entropy %s\n  cụm từ: %s\n  khớp véc-tơ: %v; hạt giống (mật khẩu phụ TREZOR) khớp: %v\n", v.ent, strings.Join(m, " "), strings.Join(m, " ") == v.want, hex.EncodeToString(s) == v.seed)
	}
	ent := bytes.Repeat([]byte{0x7f}, 16)
	sum := sha256.Sum256(ent)
	fmt.Printf("  entropy 7f...7f: SHA-256 bắt đầu bằng %x, 4 bit kiểm tra là %04b\n", sum[:2], sum[0]>>4)
	bits := fmt.Sprintf("%08b%08b%08b%08b", ent[0], ent[1], ent[2], ent[3])
	for i := 0; i < 2; i++ {
		var idx int
		fmt.Sscanf(bits[11*i:11*i+11], "%b", &idx)
		fmt.Printf("  nhóm %d: %s = %d -> %s\n", i+1, bits[11*i:11*i+11], idx, words[idx])
	}
	last := (int(ent[15])&0x7f)<<4 | int(sum[0]>>4)
	fmt.Printf("  nhóm 12: 7 bit cuối của entropy nối 4 bit kiểm tra = %011b = %d -> %s\n", last, last, words[last])

	// 3. BIP-32, véc-tơ kiểm thử 1.
	fmt.Println("== 3. BIP-32, véc-tơ kiểm thử 1 (hạt giống 000102...0f)")
	m := master(mang.Must(hex.DecodeString("000102030405060708090a0b0c0d0e0f")))
	for _, v := range []struct {
		name string
		x    xkey
		want string
	}{
		{"m", m, "xprv9s21ZrQH143K3QTDL4LXw2F7HEK3wJUD2nW2nRk4stbPy6cq3jPPqjiChkVvvNKmPGJxWUtg6LnF5kejMRNNU3TGtRBeJgk33yuGBxrMPHi"},
		{"m/0'", m.path(hard), "xprv9uHRZZhk6KAJC1avXpDAp4MDc3sQKNxDiPvvkX8Br5ngLNv1TxvUxt4cV1rGL5hj6KCesnDYUhd7oWgT11eZG7XnxHrnYeSvkzY7d2bhkJ7"},
		{"m/0'/1", m.path(hard, 1), "xprv9wTYmMFdV23N2TdNG573QoEsfRrWKQgWeibmLntzniatZvR9BmLnvSxqu53Kw1UmYPxLgboyZQaXwTCg8MSY3H2EU4pWcQDnRnrVA1xe8fs"},
	} {
		fmt.Printf("%-7s khóa %x..., mã chuỗi %x..., khớp chuỗi xprv của BIP-32: %v\n", v.name, v.x.k[:4], v.x.c[:4], v.x.xprv() == v.want)
	}

	// 4. Đường dẫn BIP-44 của Ethereum trên cụm từ "legal winner ... yellow", không mật khẩu phụ.
	fmt.Println("== 4. m/44'/60'/0'/0/i từ cụm từ legal winner ... yellow, không mật khẩu phụ")
	phrase := strings.Fields("legal winner thank year wave sausage worth useful legal winner thank yellow")
	s := seed(phrase, "")
	root := master(s)
	fmt.Printf("hạt giống %x... (64 byte); khóa gốc %x..., mã chuỗi %x...\n", s[:6], root.k[:4], root.c[:4])
	acct := root.path(hard+44, hard+60, hard, 0)
	for i := uint32(0); i < 3; i++ {
		x := acct.child(i)
		fmt.Printf("i = %d: khóa bí mật %x..., địa chỉ %s\n", i, x.k[:4], crypto.PubkeyToAddress(x.key().PublicKey).Hex())
	}
	// Từ khóa con thường và khóa công khai mở rộng của cha, tính ngược được khóa bí mật của cha.
	c0 := acct.child(0)
	IL := hmac512(acct.c, binary.BigEndian.AppendUint32(acct.pub(), 0))[:32]
	back := new(big.Int).Sub(new(big.Int).SetBytes(c0.k), new(big.Int).SetBytes(IL))
	back.Mod(back, crypto.S256().Params().N)
	fmt.Printf("khóa cha m/44'/60'/0'/0 tính ngược từ khóa con 0 và (khóa công khai, mã chuỗi) của cha: khớp %v\n", bytes.Equal(back.FillBytes(make([]byte, 32)), acct.k))
	other := master(seed(phrase, "a")).path(hard+44, hard+60, hard, 0, 0)
	fmt.Printf("mật khẩu phụ \"a\", i = 0: địa chỉ %s\n", crypto.PubkeyToAddress(other.key().PublicKey).Hex())

	// 5. Tệp lưu khóa của Geth cho khóa của Alice.
	fmt.Println("== 5. Tệp lưu khóa (keystore) của Geth")
	for _, p := range []struct {
		name string
		n, p int
	}{{"nhẹ", keystore.LightScryptN, keystore.LightScryptP}, {"chuẩn", keystore.StandardScryptN, keystore.StandardScryptP}} {
		t := time.Now()
		cj := mang.Must(keystore.EncryptDataV3(crypto.FromECDSA(mang.AliceKey), []byte("mat khau"), p.n, p.p))
		enc := time.Since(t)
		t = time.Now()
		plain, err := keystore.DecryptDataV3(cj, "mat khau")
		dec := time.Since(t)
		_, bad := keystore.DecryptDataV3(cj, "sai")
		fmt.Printf("%-5s N = 2^%d, r = %v, p = %d: mã hóa %4d ms, giải mã %4d ms; khôi phục đúng khóa: %v; mật khẩu sai: %v\n",
			p.name, bits2(p.n), cj.KDFParams["r"], p.p, enc.Milliseconds(), dec.Milliseconds(), err == nil && bytes.Equal(plain, crypto.FromECDSA(mang.AliceKey)), bad)
		if p.name == "nhẹ" {
			cj.CipherText, cj.MAC = cj.CipherText[:8]+"...", cj.MAC[:8]+"..."
			cj.CipherParams.IV = cj.CipherParams.IV[:8] + "..."
			cj.KDFParams["salt"] = cj.KDFParams["salt"].(string)[:8] + "..."
			fmt.Println(" ", string(mang.Must(json.Marshal(cj))))
		}
	}
}

func bits2(n int) int {
	b := 0
	for n > 1 {
		n >>= 1
		b++
	}
	return b
}
