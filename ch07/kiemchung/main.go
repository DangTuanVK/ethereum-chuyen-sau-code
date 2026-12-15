// Kiểm chứng mã nguồn của EntryPoint v0.8 trên mạng chính: tìm lại đúng các tệp nguồn theo giá trị
// băm trong siêu dữ liệu, biên dịch lại bằng solc 0.8.28 và so với mã đã triển khai.
// Cần: ../code-ethereum/account-abstraction (có thẻ v0.8.0), ../code-ethereum/openzeppelin-contracts
// (có các thẻ v5.x), và solc 0.8.28 ở SOLC (mặc định ../../ethereum-tools/solc-0.8.28/solc).
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	repo     = "../code-ethereum/"
	solcHash = "9a0fb7e0db2c0641dbae1c5cc645dc686820c83af516226abb1c0a2f76636f25" // theo binaries.soliditylang.org
)

var ozTags = []string{"v5.1.0", "v5.2.0", "v5.3.0", "v5.0.2"}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func gitShow(dir, rev, path string) ([]byte, error) {
	return exec.Command("git", "-C", dir, "show", rev+":"+path).Output()
}

type metadata struct {
	Compiler struct{ Version string }
	Settings map[string]json.RawMessage
	Sources  map[string]struct{ Keccak256 string }
}

type output struct {
	Errors    []struct{ Severity, FormattedMessage string }
	Contracts map[string]map[string]struct {
		Evm struct {
			Bytecode         struct{ Object string }
			DeployedBytecode struct {
				Object              string
				ImmutableReferences map[string][]struct{ Start, Length int }
			}
		}
	}
	Sources map[string]struct{ AST json.RawMessage }
}

// compile chạy solc với đầu vào JSON chuẩn, trả về mã khởi tạo, mã chạy và vị trí của biến immutable.
var senderCreator []byte // mã khởi tạo của SenderCreator, do EntryPoint tạo trong constructor

func compile(solc string, sources map[string]string, settings map[string]json.RawMessage) ([]byte, []byte, map[string][]struct{ Start, Length int }, map[string]json.RawMessage) {
	src := map[string]map[string]string{}
	for k, v := range sources {
		src[k] = map[string]string{"content": v}
	}
	s := map[string]any{}
	for k, v := range settings {
		if k != "compilationTarget" {
			s[k] = v
		}
	}
	s["outputSelection"] = map[string]any{"*": map[string]any{
		"EntryPoint":    []string{"evm.bytecode.object", "evm.deployedBytecode.object", "evm.deployedBytecode.immutableReferences"},
		"SenderCreator": []string{"evm.bytecode.object"},
		"":              []string{"ast"}}}
	in := must(json.Marshal(map[string]any{"language": "Solidity", "sources": src, "settings": s}))
	cmd := exec.Command(solc, "--standard-json")
	cmd.Stdin = bytes.NewReader(in)
	var out output
	must(0, json.Unmarshal(must(cmd.Output()), &out))
	for _, e := range out.Errors {
		if e.Severity == "error" {
			log.Fatal(e.FormattedMessage)
		}
	}
	c := out.Contracts["contracts/core/EntryPoint.sol"]["EntryPoint"]
	senderCreator = common.FromHex(out.Contracts["contracts/core/SenderCreator.sol"]["SenderCreator"].Evm.Bytecode.Object)
	asts := map[string]json.RawMessage{}
	for k, v := range out.Sources {
		asts[k] = v.AST
	}
	return common.FromHex(c.Evm.Bytecode.Object), common.FromHex(c.Evm.DeployedBytecode.Object), c.Evm.DeployedBytecode.ImmutableReferences, asts
}

// names tìm tên khai báo theo id trong cây cú pháp.
func names(asts map[string]json.RawMessage) map[string]string {
	res := map[string]string{}
	var walk func(any)
	walk = func(n any) {
		switch x := n.(type) {
		case map[string]any:
			if x["nodeType"] == "VariableDeclaration" {
				res[fmt.Sprint(int(x["id"].(float64)))] = fmt.Sprint(x["name"])
			}
			for _, v := range x {
				walk(v)
			}
		case []any:
			for _, v := range x {
				walk(v)
			}
		}
	}
	for _, a := range asts {
		var v any
		json.Unmarshal(a, &v)
		walk(v)
	}
	return res
}

// cbor tách phần siêu dữ liệu ở cuối mã: hai byte cuối là độ dài của phần đứng trước.
func cbor(code []byte) (body, meta []byte) {
	n := int(code[len(code)-2])<<8 | int(code[len(code)-1])
	return code[:len(code)-n-2], code[len(code)-n-2:]
}

func main() {
	solc := os.Getenv("SOLC")
	if solc == "" {
		solc = "../../ethereum-tools/solc-0.8.28/solc"
	}
	sum := sha256.Sum256(must(os.ReadFile(solc)))
	fmt.Println("solc 0.8.28, SHA-256 khớp bản phát hành:", hex.EncodeToString(sum[:]) == solcHash)

	var dep struct {
		Address         common.Address
		TransactionHash common.Hash
		Metadata        string
	}
	must(0, json.Unmarshal(must(os.ReadFile(repo+"account-abstraction/deployments/ethereum/EntryPoint.json")), &dep))
	var md metadata
	must(0, json.Unmarshal([]byte(dep.Metadata), &md))
	fmt.Printf("siêu dữ liệu: %s, %d tệp nguồn, cấu hình %s %s %s\n", md.Compiler.Version, len(md.Sources),
		md.Settings["optimizer"], md.Settings["viaIR"], md.Settings["evmVersion"])

	// Bước 1: tìm nội dung khớp giá trị băm của từng tệp.
	sources := map[string]string{}
	from := map[string]int{}
	paths := make([]string, 0, len(md.Sources))
	for p := range md.Sources {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		want := common.HexToHash(md.Sources[p].Keccak256)
		cands := []struct{ dir, rev, path, label string }{{repo + "account-abstraction", "v0.8.0", p, "account-abstraction v0.8.0"}}
		if rest, ok := strings.CutPrefix(p, "@openzeppelin/contracts/"); ok {
			cands = nil
			for _, t := range ozTags {
				cands = append(cands, struct{ dir, rev, path, label string }{repo + "openzeppelin-contracts", t, "contracts/" + rest, "OpenZeppelin " + t})
			}
		}
		for _, c := range cands {
			b, err := gitShow(c.dir, c.rev, c.path)
			if err == nil && crypto.Keccak256Hash(b) == want {
				sources[p] = string(b)
				from[c.label]++
				break
			}
		}
		if _, ok := sources[p]; !ok {
			log.Fatal("không tìm được nội dung khớp cho ", p)
		}
	}
	fmt.Println("mọi tệp khớp giá trị băm; nguồn:", from)

	// Bước 2: biên dịch lại và so với mạng chính.
	initc, runtime, imm, asts := compile(solc, sources, md.Settings)
	rpc := os.Getenv("RPC")
	if rpc == "" {
		rpc = "https://ethereum-rpc.publicnode.com"
	}
	cl := must(ethclient.Dial(rpc))
	ctx := context.Background()
	chain := must(cl.CodeAt(ctx, dep.Address, nil))
	tx, _ := must2(cl.TransactionByHash(ctx, dep.TransactionHash))
	fmt.Printf("mã chạy: biên dịch %d byte, trên chuỗi %d byte\n", len(runtime), len(chain))

	nm := names(asts)
	filled := bytes.Clone(runtime)
	var ids []string
	for id := range imm {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for i, r := range imm[id] {
			copy(filled[r.Start:r.Start+r.Length], chain[r.Start:r.Start+r.Length])
			if i == 0 {
				fmt.Printf("  immutable %-24s %d chỗ, giá trị trên chuỗi 0x%x\n", nm[id], len(imm[id]), bytes.TrimLeft(chain[r.Start:r.Start+r.Length], "\x00"))
			}
		}
	}
	diff := 0
	for i := range runtime {
		if runtime[i] != chain[i] {
			diff++
		}
	}
	fmt.Printf("số byte khác trước khi điền immutable: %d; sau khi điền, mã chạy trùng: %v\n", diff, bytes.Equal(filled, chain))
	body, meta := cbor(chain)
	fmt.Printf("phần siêu dữ liệu ở cuối mã: %d byte, trùng bản biên dịch: %v\n", len(meta), bytes.Equal(meta, runtime[len(body):]))

	// Bước 3: mã khởi tạo nằm trong dữ liệu của giao dịch triển khai.
	data := tx.Data()
	fmt.Printf("giao dịch triển khai gửi tới %v, dữ liệu %d byte\n", tx.To(), len(data))
	if i := bytes.Index(data, initc); i >= 0 {
		fmt.Printf("mã khởi tạo biên dịch (%d byte) nằm ở vị trí %d, sau 32 byte muối 0x%x; %d byte còn lại sau mã\n", len(initc), i, data[:i], len(data)-i-len(initc))
		salt := data[:32]
		addr := crypto.CreateAddress2(*tx.To(), [32]byte(salt), crypto.Keccak256(initc))
		fmt.Println("địa chỉ CREATE2 tính lại trùng địa chỉ hợp đồng:", addr == dep.Address)
	}
	// Cấu tạo của mã khởi tạo: phần chạy constructor, mã chạy, và phần siêu dữ liệu của chính mã khởi tạo.
	if k := bytes.Index(initc, runtime[:len(runtime)-len(meta)]); k >= 0 {
		fmt.Printf("trong mã khởi tạo: %d byte đầu chạy constructor, mã chạy (chưa điền immutable) ở vị trí %d\n", k, k)
		end := k + len(runtime)
		if j := bytes.Index(initc, senderCreator); j >= 0 {
			fmt.Printf("mã khởi tạo của SenderCreator (%d byte) nằm ở vị trí %d; sau mã chạy còn %d byte\n", len(senderCreator), j, len(initc)-end)
		}
	}

	// Thí nghiệm: sửa một chú thích; đổi số lần chạy của bộ tối ưu.
	mod := map[string]string{}
	for k, v := range sources {
		mod[k] = v
	}
	mod["contracts/core/EntryPoint.sol"] = strings.Replace(sources["contracts/core/EntryPoint.sol"], "pragma solidity", "// chú thích thêm\npragma solidity", 1)
	_, r2, _, _ := compile(solc, mod, md.Settings)
	b2, m2 := cbor(r2)
	fmt.Printf("thêm một dòng chú thích: phần trước siêu dữ liệu trùng: %v; siêu dữ liệu trùng: %v\n", bytes.Equal(b2, runtime[:len(b2)]) && len(b2) == len(body), bytes.Equal(m2, meta))
	st := map[string]json.RawMessage{}
	for k, v := range md.Settings {
		st[k] = v
	}
	st["optimizer"] = json.RawMessage(`{"enabled":true,"runs":200}`)
	_, r3, _, _ := compile(solc, sources, st)
	fmt.Printf("bộ tối ưu runs = 200: mã chạy %d byte, trùng: %v\n", len(r3), bytes.Equal(r3, runtime))
}

func must2[A, B any](a A, b B, err error) (A, B) {
	if err != nil {
		log.Fatal(err)
	}
	return a, b
}
