"""Sinh bảng tra ngược của phụ lục tra từ mã về sách: từ hàm hoặc kiểu của Geth tới tệp định nghĩa và mục
của sách nhắc tới. Chạy từ thư mục gốc của sách:

    python3 code/phuluc/tranguoc.py > chapters/phuluc-f/bang.tex

Một tên trong \\texttt{} được đưa vào bảng khi xác định được đúng một định nghĩa trong
Geth: tên có kiểu nhận (Kiểu.Hàm), tên có gói (gói.Hàm), hoặc tên trần chỉ được định nghĩa
một lần trong toàn kho (không kể tệp kiểm thử)."""
import collections, glob, os, re, sys

GETH = "code-ethereum/go-ethereum"
func_re = re.compile(r"^func (?:\(\w+ \*?(\w+)(?:\[[^\]]*\])?\) )?(\w+)[\[(]")
type_re = re.compile(r"^type (\w+)[ \[]")

defs = collections.defaultdict(list)  # tên -> [(kiểu nhận hoặc '', gói, tệp, dòng, 'func'|'type')]
for path in glob.glob(GETH + "/**/*.go", recursive=True):
    rel = path[len(GETH) + 1:]
    if rel.endswith("_test.go") or rel.startswith(("tests/", "build/", "cmd/", "internal/build")) or "/testdata/" in rel:
        continue
    pkg = os.path.basename(os.path.dirname(rel)) or "main"
    for n, line in enumerate(open(path, encoding="utf8", errors="replace"), 1):
        m = func_re.match(line)
        if m:
            defs[m.group(2)].append((m.group(1) or "", pkg, rel, n, "func"))
            continue
        m = type_re.match(line)
        if m:
            defs[m.group(1)].append(("", pkg, rel, n, "type"))


def resolve(tok):
    """Trả về (tên hiển thị, tệp, dòng) hoặc None."""
    m = re.fullmatch(r"(?:(\w+)\.)?\(?\*?(\w+)\)?\.(\w+)", tok)
    if m and m.group(2)[0].isupper() or (m and m.group(2) in ("stateTransition", "stateObject", "handler", "list", "lookup", "encBuffer", "hasher", "callback")):
        pkg, recv, name = m.groups()
        c = [d for d in defs.get(name, []) if d[0] == recv and (pkg is None or d[1] == pkg)]
        if len(c) == 1:
            return (f"{recv}.{name}", c[0][2], c[0][3])
        if c:
            return None
    m = re.fullmatch(r"(\w+)\.(\w+)", tok)
    if m:
        pkg, name = m.groups()
        c = [d for d in defs.get(name, []) if d[1] == pkg and d[0] == ""]
        if len(c) == 1:
            return (f"{pkg}.{name}", c[0][2], c[0][3])
        return None
    if re.fullmatch(r"[A-Za-z]\w{3,}", tok):
        # Tên trần bắt đầu bằng chữ thường dễ trùng với tên trường hay từ thông thường:
        # chỉ nhận khi có chữ hoa bên trong và không thuộc danh sách tên trường.
        if tok[0].islower() and (tok.islower() or tok in ("blobGasUsed", "blockHash", "codeHash", "gasUsed")):
            return None
        c = defs.get(tok, [])
        if len(c) == 1:
            recv, pkg, rel, n, _ = c[0]
            return ((f"{recv}.{tok}" if recv else f"{pkg}.{tok}"), rel, n)
    return None


tt = re.compile(r"\\texttt\{((?:[^{}]|\\[{}])*)\}")
found = {}  # tên hiển thị -> [tệp, dòng, [nhãn mục theo thứ tự gặp]]
order = [f"chapters/ch{i}/main.tex" for i in range(1, 14)]
for path in order:
    label = None
    in_code = False
    for line in open(path, encoding="utf8"):
        if "\\begin{minted}" in line:
            in_code = True
        if "\\end{minted}" in line:
            in_code = False
            continue
        if in_code:
            continue
        m = re.search(r"\\label\{(sec:[^}]+)\}", line)
        if m:
            label = m.group(1)
        if label is None:
            continue
        for raw in tt.findall(line):
            tok = raw.replace("\\_", "_").replace("\\allowbreak", "").replace("\\-", "").replace(" ", "")
            tok = re.sub(r"\(.*\)$", "", tok) if not tok.startswith("(") else tok
            r = resolve(tok)
            if not r:
                continue
            e = found.setdefault(r[0], [r[1], r[2], []])
            if label not in e[2]:
                e[2].append(label)


def esc(s):
    return s.replace("_", "\\_")


def brk(s):  # cho phép ngắt dòng sau dấu / và dấu chấm trong đường dẫn dài
    s = re.sub(r"(?<=[a-z0-9])(?=[A-Z])", "\x00", s)
    return esc(s).replace("/", "/\\allowbreak ").replace(".", ".\\allowbreak ").replace("_", "_\\allowbreak ").replace("\x00", "\\allowbreak ")


print("% Sinh tự động bởi code/phuluc/tranguoc.py; không sửa bằng tay.")
names = sorted(found, key=lambda k: (k.split(".")[-1].lower(), k.lower()))
for k in names:
    rel, n, labels = found[k]
    refs = ", ".join(f"\\ref{{{l}}}" for l in labels[:3])
    print(f"\\texttt{{{brk(k)}}} & \\malk{{geth}}{{{rel}}}{{{n}}}{{\\texttt{{{brk(rel)}:{n}}}}} & {refs} \\\\")
print(f"% {len(names)} mục", file=sys.stderr)
