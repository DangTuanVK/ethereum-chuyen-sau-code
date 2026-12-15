"""Sinh bảng tra cấu trúc dữ liệu cho phụ lục tra từ mã về sách: với mỗi kiểu (Go) hoặc lớp
(đặc tả Python) mà sách trích hoặc liên kết tới, ghi nơi định nghĩa và mục của sách.

    python3 code/phuluc/cautruc.py > chapters/phuluc-f/cautruc.tex

Nguồn là các dòng \\nguonma, \\nguonmatiep và \\nguondn trong 13 chương."""
import collections, re, sys

E = "code-ethereum/"
ROOT = {"geth": "go-ethereum", "exec": "execution-specs", "cons": "consensus-specs", "aa": "account-abstraction",
        "op": "optimism", "oz": "openzeppelin-contracts", "snark": "snarkjs", "boost": "mev-boost"}
NAME = {"geth": "Geth", "exec": "execution-specs", "cons": "consensus-specs", "aa": "account-abstraction",
        "op": "optimism", "oz": "OpenZeppelin", "snark": "snarkjs", "boost": "mev-boost"}
decl = re.compile(r"^(?:type (\w+) (?:struct|interface)\b|class (\w+)\b|struct (\w+) \{)")
ref = re.compile(r"\\(nguonma|nguonmatiep|nguondn)\{(\w+)\}\{([^}]*)\}(?:\{[^}]*\})?\{(\d+)\}")

found = collections.OrderedDict()  # tên -> {"src": {(kho, tệp, dòng)}, "sec": [nhãn]}
for ch in range(1, 14):
    label = None
    for line in open(f"chapters/ch{ch}/main.tex", encoding="utf8"):
        m = re.search(r"\\label\{(sec:[^}]+)\}", line)
        if m:
            label = m.group(1)
        for cmd, repo, path, n in ref.findall(line):
            if repo not in ROOT:
                continue
            src = open(f"{E}{ROOT[repo]}/{path}", encoding="utf8").read().split("\n")
            n = int(n)
            # dòng ghi là dòng đầu của khối; định nghĩa có thể nằm ngay sau vài dòng chú thích
            for k in range(n - 1, min(n + 3, len(src))):
                d = decl.match(src[k])
                if d:
                    name = next(g for g in d.groups() if g)
                    e = found.setdefault(name, {"src": set(), "sec": []})
                    e["src"].add((repo, path, k + 1))
                    if label not in e["sec"]:
                        e["sec"].append(label)
                    break


def brk(s):
    s = re.sub(r"(?<=[a-z0-9])(?=[A-Z])", "\x00", s).replace("_", "\\_")
    return s.replace("/", "/\\allowbreak ").replace(".", ".\\allowbreak ").replace("\x00", "\\allowbreak ")


print("% Sinh tự động bởi code/phuluc/cautruc.py; không sửa bằng tay.")
for name in sorted(found, key=str.lower):
    e = found[name]
    links = " \\newline ".join(
        f"{NAME[r]}: \\malk{{{r}}}{{{p}}}{{{n}}}{{\\texttt{{{brk(p)}:{n}}}}}" for r, p, n in sorted(e["src"]))
    secs = ", ".join(f"\\ref{{{l}}}" for l in e["sec"][:3])
    print(f"\\texttt{{{brk(name)}}} & {links} & {secs} \\\\")
print(f"% {len(found)} cấu trúc", file=sys.stderr)
