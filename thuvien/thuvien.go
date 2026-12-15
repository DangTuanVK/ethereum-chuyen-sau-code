// Package thuvien biên dịch hợp đồng của OpenZeppelin và mẫu hợp đồng của snarkjs từ các kho ở
// ../code-ethereum (xem VERSIONS.md). Mã nguồn không được chép vào kho này; điểm sửa duy nhất là
// dòng pragma, vì hai kho khai báo phiên bản trình biên dịch cũ hơn 0.9.0.
package thuvien

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"ethbook/mang"

	"github.com/ethereum/go-ethereum/common"
)

// Dir là thư mục chứa các kho nguồn, tính từ thư mục code/.
var Dir = "../code-ethereum"

var pragma = regexp.MustCompile(`(?m)^pragma solidity .*;`)

// Compile biên dịch một tệp Solidity cùng thư mục contracts của OpenZeppelin, trả về mã khởi tạo theo tên.
func Compile(src string) map[string][]byte {
	tmp := mang.Must(os.MkdirTemp("", "ethbook"))
	defer os.RemoveAll(tmp)
	oz := filepath.Join(Dir, "openzeppelin-contracts")
	mang.Must(0, filepath.WalkDir(filepath.Join(oz, "contracts"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".sol") {
			return err
		}
		rel := mang.Must(filepath.Rel(oz, p))
		to := filepath.Join(tmp, rel)
		mang.Must(0, os.MkdirAll(filepath.Dir(to), 0o755))
		return os.WriteFile(to, pragma.ReplaceAll(mang.Must(os.ReadFile(p)), []byte("pragma solidity ^0.9.0;")), 0o644)
	}))
	mang.Must(0, os.WriteFile(filepath.Join(tmp, "T.sol"), []byte(src), 0o644))
	cmd := exec.Command("solc", "--optimize", "--combined-json", "bin", "T.sol")
	cmd.Dir = tmp
	var errs bytes.Buffer
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if err != nil {
		log.Fatal("solc: ", err, "\n", errs.String())
	}
	var v struct {
		Contracts map[string]struct{ Bin string }
	}
	mang.Must(0, json.Unmarshal(out, &v))
	res := map[string][]byte{}
	for name, c := range v.Contracts {
		if n, ok := strings.CutPrefix(name, "T.sol:"); ok {
			res[n] = common.FromHex(c.Bin)
		}
	}
	return res
}

// Groth16 điền khóa kiểm tra vào mẫu của snarkjs cho mạch có một đầu vào công khai, và biên dịch.
// k có 18 số theo thứ tự của KiemGroth16: alpha, beta, gamma, delta (phần ảo trước), IC0, IC1.
func Groth16(k [18]string) []byte {
	s := string(mang.Must(os.ReadFile(filepath.Join(Dir, "snarkjs/templates/verifier_groth16_bn128.sol.ejs"))))
	s = pragma.ReplaceAllString(s, "pragma solidity ^0.9.0;")
	// Vòng lặp của mẫu: <% for (let i=a; i<n; i++) { %> thân <% } %>
	loop := regexp.MustCompile(`(?s)<% for \(let i ?= ?(\d); i ?(<|<=) ?([\w.]+); i\+\+\) \{ %>(.*?)<% \} %>`)
	s = loop.ReplaceAllStringFunc(s, func(m string) string {
		g := loop.FindStringSubmatch(m)
		from, n := int(g[1][0]-'0'), map[string]int{"IC.length": 2, "nPublic": 1}[g[3]]
		if g[2] == "<=" {
			n++
		}
		var b strings.Builder
		for i := from; i < n; i++ {
			t := strings.NewReplacer("<%=i%>", fmt.Sprint(i), "<%=IC[i][0]%>", k[14+2*i], "<%=IC[i][1]%>", k[15+2*i],
				"<%=(i-1)*32%>", fmt.Sprint((i-1)*32), "<%=i*32%>", fmt.Sprint(i*32)).Replace(g[4])
			b.WriteString(t)
		}
		return b.String()
	})
	vals := map[string]string{"IC.length-1": "1"}
	vals["vk_alpha_1[0]"], vals["vk_alpha_1[1]"] = k[0], k[1]
	for j, g := range []string{"beta", "gamma", "delta"} {
		for q, at := range []string{"[0][1]", "[0][0]", "[1][1]", "[1][0]"} {
			vals["vk_"+g+"_2"+at] = k[2+4*j+q]
		}
	}
	tag := regexp.MustCompile(`<%= *([^ %]+) *%>`)
	s = tag.ReplaceAllStringFunc(s, func(m string) string {
		v, ok := vals[tag.FindStringSubmatch(m)[1]]
		if !ok {
			log.Fatal("mẫu snarkjs có thẻ lạ: ", m)
		}
		return v
	})
	return Compile(s)["Groth16Verifier"]
}
