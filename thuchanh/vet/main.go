// Lần theo mã: in ngăn xếp lời gọi tại lần đầu một hàm của Geth được chạy.
//
// Công cụ không sửa mã nguồn của Geth. Nó tạo một bản sao của tệp chứa hàm, chèn một lời
// gọi in ngăn xếp vào đầu thân hàm, và biên dịch chương trình ví dụ với cờ -overlay của Go
// để bản sao thay cho tệp gốc.
//
// Cách dùng, chạy trong thư mục code/:
//
//	go run ./thuchanh/vet -ham 'core/txpool.(*TxPool).Add' ./ch04/jsonrpc
//	go run ./thuchanh/vet -ham 'core/vm.(*EVM).Call' -lan 2 ./ch05/...
//
// -ham nhận gói (đường dẫn sau github.com/ethereum/go-ethereum/), tên kiểu nhận nếu có và
// tên hàm. Có thể lặp lại -ham để theo dõi nhiều hàm trong một lần chạy, và thêm hậu tố @n
// vào một hàm để chọn lần gọi riêng cho hàm đó.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const geth = "github.com/ethereum/go-ethereum"

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(s string) error { *l = append(*l, s); return nil }

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, "lỗi:", err)
		os.Exit(1)
	}
	return v
}

// helper là tệp được thêm vào mỗi gói có hàm cần theo dõi.
const helper = `package %s

import (
	"os"
	"runtime"
	"sync"
)

var vetMu sync.Mutex
var vetDem = map[string]int{}

func vetDau(ten string, lan int) {
	vetMu.Lock()
	vetDem[ten]++
	n := vetDem[ten]
	vetMu.Unlock()
	if n != lan {
		return
	}
	buf := make([]byte, 1<<16)
	buf = buf[:runtime.Stack(buf, false)]
	os.Stderr.WriteString("===VET " + ten + "\n" + string(buf) + "===HET\n")
}
`

var spec = regexp.MustCompile(`^(.+?)\.(?:\(\*?(\w+)\)\.)?(\w+)$`)

func main() {
	var hams list
	flag.Var(&hams, "ham", "hàm cần theo dõi, vd. 'core/txpool.(*TxPool).Add'")
	lan := flag.Int("lan", 1, "in ngăn xếp ở lần gọi thứ mấy")
	day := flag.Bool("day", false, "in cả các khung ngoài Geth và ngoài mã ví dụ")
	src := flag.String("geth", "", "thư mục chứa bản sao mã nguồn Geth (mặc định: tự tạo từ bộ đệm module)")
	flag.Parse()
	if len(hams) == 0 || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "cách dùng: go run ./thuchanh/vet -ham 'gói.(*Kiểu).Hàm' [-lan n] ./chNN/chuongtrinh [tham số]")
		os.Exit(2)
	}
	tmp := must(os.MkdirTemp("", "vet"))
	defer os.RemoveAll(tmp)
	root := banSao(*src)
	replace := map[string]string{}
	type diem struct {
		off  int
		call string
	}
	chen := map[string][]diem{} // tệp gốc -> các điểm chèn
	for _, h := range hams {
		// Hậu tố @n chọn lần gọi riêng cho hàm này, thay cho -lan.
		n := *lan
		if i := strings.LastIndex(h, "@"); i > 0 {
			n = must(strconv.Atoi(h[i+1:]))
			h = h[:i]
		}
		m := spec.FindStringSubmatch(h)
		if m == nil {
			must(0, fmt.Errorf("không hiểu %q", h))
		}
		dir, recv, name := filepath.Join(root, m[1]), m[2], m[3]
		fset := token.NewFileSet()
		pkgs := must(parser.ParseDir(fset, dir, func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0))
		found := false
		for pname, pkg := range pkgs {
			for path, file := range pkg.Files {
				for _, d := range file.Decls {
					fn, ok := d.(*ast.FuncDecl)
					if !ok || fn.Name.Name != name || fn.Body == nil || recvName(fn) != recv {
						continue
					}
					chen[path] = append(chen[path], diem{fset.Position(fn.Body.Lbrace).Offset + 1, fmt.Sprintf(" vetDau(%q, %d);", h, n)})
					hp := filepath.Join(dir, "zz_vet.go")
					if _, ok := replace[hp]; !ok {
						out := filepath.Join(tmp, strings.ReplaceAll(m[1], "/", "_")+"_zz_vet.go")
						must(0, os.WriteFile(out, []byte(fmt.Sprintf(helper, pname)), 0o644))
						replace[hp] = out
					}
					found = true
					fmt.Fprintf(os.Stderr, "theo dõi %s tại %s:%d\n", h, strings.TrimPrefix(path, root+"/"), fset.Position(fn.Pos()).Line)
				}
			}
		}
		if !found {
			must(0, fmt.Errorf("không tìm thấy hàm %s trong %s", h, m[1]))
		}
	}
	i := 0
	for path, ds := range chen {
		// Chèn từ cuối tệp về đầu để các vị trí phía trước không bị lệch.
		sort.Slice(ds, func(a, b int) bool { return ds[a].off > ds[b].off })
		src := must(os.ReadFile(path))
		for _, d := range ds {
			src = append(src[:d.off:d.off], append([]byte(d.call), src[d.off:]...)...)
		}
		out := filepath.Join(tmp, fmt.Sprintf("sua%d_%s", i, filepath.Base(path)))
		must(0, os.WriteFile(out, src, 0o644))
		replace[path] = out
		i++
	}
	ov := filepath.Join(tmp, "overlay.json")
	must(0, os.WriteFile(ov, must(json.Marshal(map[string]any{"Replace": replace})), 0o644))

	// go.work tạm: dùng module của sách và thay Geth bằng bản sao ngoài bộ đệm module.
	wd := must(os.Getwd())
	gover := strings.TrimPrefix(strings.TrimSpace(string(must(exec.Command("go", "env", "GOVERSION").Output()))), "go")
	work := filepath.Join(tmp, "go.work")
	must(0, os.WriteFile(work, []byte(fmt.Sprintf("go %s\n\nuse %s\n\nreplace %s => %s\n", gover, wd, geth, root)), 0o644))
	args := append([]string{"run", "-overlay", ov}, flag.Args()...)
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "GOWORK="+work, "GOFLAGS=")
	var errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = os.Stdout, &errb
	runErr := cmd.Run()
	rest := report(errb.String(), root, *day)
	for _, h := range hams {
		n := *lan
		if i := strings.LastIndex(h, "@"); i > 0 {
			n = must(strconv.Atoi(h[i+1:]))
			h = h[:i]
		}
		if !strings.Contains(errb.String(), "===VET "+h+"\n") {
			fmt.Printf("\n%s không được gọi tới lần thứ %d trong lần chạy này.\n", h, n)
		}
	}
	os.Stderr.WriteString(rest)
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "chương trình kết thúc với lỗi:", runErr)
	}
}

// banSao trả về thư mục bản sao mã nguồn Geth nằm ngoài bộ đệm module, vì Go không cho phép
// -overlay thay tệp trong bộ đệm. Bản sao được tạo một lần.
func banSao(dir string) string {
	if dir == "" {
		base := os.Getenv("ETH_TOOLS")
		if base == "" {
			base = must(os.UserCacheDir())
		}
		dir = filepath.Join(base, "geth-ban-sao")
	}
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return dir
	}
	orig := strings.TrimSpace(string(must(exec.Command("go", "list", "-m", "-f", "{{.Dir}}", geth).Output())))
	fmt.Fprintln(os.Stderr, "tạo bản sao mã nguồn Geth ở", dir)
	must(0, os.MkdirAll(filepath.Dir(dir), 0o755))
	if out, err := exec.Command("cp", "-r", orig, dir).CombinedOutput(); err != nil {
		must(0, fmt.Errorf("%s: %s", err, out))
	}
	must(0, exec.Command("chmod", "-R", "u+w", dir).Run())
	return dir
}

func recvName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	t := fn.Recv.List[0].Type
	if s, ok := t.(*ast.StarExpr); ok {
		t = s.X
	}
	if ix, ok := t.(*ast.IndexExpr); ok {
		t = ix.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

var frame = regexp.MustCompile(`^(\S.*)\(.*\)$`)
var where = regexp.MustCompile(`^\s+(\S+):(\d+)`)

// report in mỗi ngăn xếp thành danh sách gọn, từ điểm vào tới hàm được theo dõi, và trả về
// phần còn lại của stderr.
func report(s, root string, all bool) string {
	var rest strings.Builder
	for {
		i := strings.Index(s, "===VET ")
		if i < 0 {
			rest.WriteString(s)
			return rest.String()
		}
		rest.WriteString(s[:i])
		j := strings.Index(s[i:], "===HET\n")
		block := s[i : i+j]
		s = s[i+j+len("===HET\n"):]
		lines := strings.Split(block, "\n")
		fmt.Printf("\nNgăn xếp tại %s (từ ngoài vào trong):\n", strings.TrimPrefix(lines[0], "===VET "))
		type fr struct{ fn, at string }
		var frs []fr
		for k := 2; k+1 < len(lines); k++ {
			m := frame.FindStringSubmatch(lines[k])
			w := where.FindStringSubmatch(lines[k+1])
			if m == nil || w == nil {
				continue
			}
			k++
			fn, file := m[1], w[1]
			if strings.Contains(fn, "vetDau") {
				continue
			}
			inGeth := strings.HasPrefix(file, root+"/")
			inBook := strings.Contains(fn, "ethbook/") || strings.HasPrefix(fn, "main.")
			if !all && !inGeth && !inBook {
				continue
			}
			file = strings.TrimPrefix(file, root+"/")
			if inBook && !inGeth {
				file = filepath.Base(filepath.Dir(file)) + "/" + filepath.Base(file)
			}
			frs = append(frs, fr{strings.TrimPrefix(fn, geth+"/"), file + ":" + w[2]})
		}
		for k := len(frs) - 1; k >= 0; k-- {
			fmt.Printf("%2d. %-58s %s\n", len(frs)-k, frs[k].fn, frs[k].at)
		}
	}
}
