"""Gắn nguồn cho các khối mã trích trong 13 chương: tìm mỗi khối minted (go, python,
solidity) trong các kho mã ở đúng phiên bản của sách và chèn ngay sau khối một dòng

    \\nguonma{kho}{đường dẫn}{dòng bắt đầu}

Chạy từ thư mục gốc của sách:

    python3 code/phuluc/nguonma.py          # chèn hoặc cập nhật
    python3 code/phuluc/nguonma.py --kiem   # chỉ báo cáo, không sửa tệp

Chương trình xóa các dòng \\nguonma cũ trước khi chèn, nên chạy lại được sau khi đổi phiên
bản Geth hoặc sửa nội dung chương. Khối không tìm được nguồn được liệt kê ở cuối."""
import collections, glob, os, re, sys

CHECK = "--kiem" in sys.argv
E = "code-ethereum"
# kho -> (thư mục gốc, mẫu tệp, các tiền tố bỏ qua)
REPOS = {
    "geth": (f"{E}/go-ethereum", ["**/*.go"], ("tests/", "build/")),
    "exec": (f"{E}/execution-specs", ["src/ethereum/forks/osaka/**/*.py", "src/ethereum/forks/amsterdam/**/*.py", "src/ethereum/*.py"], ()),
    "cons": (f"{E}/consensus-specs", ["specs/**/*.md"], ("specs/_features/",)),
    "sach": ("code", ["**/*.go", "**/*.sol", "**/*.py"], ("thuchanh/",)),
}
# Các kho chỉ dùng qua bảng TAY hoặc \\nguonalg, không dò tự động.
KHAC = {"aa": f"{E}/account-abstraction", "boost": f"{E}/mev-boost", "bspec": f"{E}/builder-specs", "op": f"{E}/optimism",
        "oz": f"{E}/openzeppelin-contracts", "snark": f"{E}/snarkjs",
        "lido": f"{E}/lido-core", "rpl": f"{E}/rocketpool", "charon": f"{E}/charon", "eigen": f"{E}/eigenlayer-contracts", "chainlink": f"{E}/chainlink-evm"}
LANG_REPOS = {"go": ("geth", "sach"), "python": ("exec", "cons", "sach"), "solidity": ("sach",)}


def norm(line, lang):
    """Chuẩn hóa một dòng mã: bỏ chú thích cuối dòng và khoảng trắng thừa."""
    s = line.replace("\t", " ")
    cut = "#" if lang == "python" else "//"
    i = s.find(cut)
    if i >= 0 and (lang != "python" or s[:i].count('"') % 2 == 0):
        s = s[:i]
    return re.sub(r"\s+", " ", s).strip()


def significant(s):
    if s.startswith(("pragma ", "package ", "import ")) or "SPDX-License" in s:
        return False  # dòng khuôn mẫu, tệp nào cũng có
    return len(s) >= 10 and "..." not in s and not re.fullmatch(r"[{}()\[\];, ]*", s)


index = collections.defaultdict(lambda: collections.defaultdict(list))  # kho -> dòng -> [(tệp, số dòng)]
for repo, (root, pats, skip) in REPOS.items():
    for pat in pats:
        for path in glob.glob(f"{root}/{pat}", recursive=True):
            rel = path[len(root) + 1:]
            if rel.startswith(skip) or rel.endswith("_test.go"):
                continue
            lang = "python" if rel.endswith((".py", ".md")) else "go"
            try:
                lines = open(path, encoding="utf8").read().split("\n")
            except UnicodeDecodeError:
                continue
            for n, line in enumerate(lines, 1):
                s = norm(line, lang)
                if significant(s):
                    index[repo][s].append((rel, n))


def locate(block, lang):
    sig = [s for s in (norm(l, lang) for l in block) if significant(s)]
    if len(sig) < 2:
        return None, sig
    best = None
    for repo in LANG_REPOS[lang]:
        idx = index[repo]
        per_file = collections.Counter()
        for s in sorted(set(sig)):  # thứ tự cố định, để các lần chạy cho cùng kết quả
            for f in sorted({f for f, _ in idx.get(s, [])}, key=lambda f: ("osaka" not in f, f)):
                per_file[f] += 1
        for f, cnt in per_file.most_common(3):
            # vị trí bắt đầu: lần xuất hiện của dòng khớp đầu tiên có nhiều dòng sau đó nằm gần nhất
            first = next(s for s in sig if any(g == f for g, _ in idx.get(s, [])))
            cand = [n for g, n in idx[first] if g == f]
            others = [[n for g, n in idx.get(s, []) if g == f] for s in set(sig)]
            score, start = max((sum(any(p <= n <= p + 400 for n in o) for o in others), -p) for p in cand)
            key = (score, repo == LANG_REPOS[lang][0])
            if best is None or key > best[0]:
                best = (key, repo, f, -start, score)
    if best is None:
        return None, sig
    _, repo, f, start, score = best
    if score < max(2, (len(set(sig)) + 1) // 2):
        return None, sig
    return (repo, f, start, score, len(set(sig))), sig


# Khối bị rút gọn, ngắt dòng lại, hoặc có dòng đầu quá ngắn để dò tự động:
# (chương, đoạn văn bản có trong khối) -> [(kho, tệp, dấu hiệu, độ dời so với dòng chứa dấu hiệu)].
TAY = {
    (4, "BlobFeeCap *uint256.Int"): [("geth", "core/types/tx_blob.go", "type BlobTx struct", 0), ("geth", "core/types/tx_setcode.go", "type SetCodeTx struct", 0), ("geth", "core/types/tx_setcode.go", "type SetCodeAuthorization struct", 0)],
    (7, "success := call(gas(), token"): [("oz", "contracts/token/ERC20/utils/SafeERC20.sol", "function _safeTransfer(", 0)],
    (7, "address previousOwner = _update("): [("oz", "contracts/token/ERC721/ERC721.sol", "function transferFrom(", 0), ("oz", "contracts/token/ERC721/ERC721.sol", "function _update(", 0)],
    (8, "revert ERC2612InvalidSigner("): [("oz", "contracts/token/ERC20/extensions/ERC20Permit.sol", "function permit(", 0)],
    (12, "function checkField(v)"): [("snark", "templates/verifier_groth16_bn128.sol.ejs", "function checkField(v)", 0)],
    (11, "Accounts []*AccountData // dãy tài khoản liên tiếp"): [("geth", "eth/protocols/snap/protocol.go", "type GetAccountRangePacket struct", 0), ("geth", "eth/protocols/snap/protocol.go", "type AccountRangePacket struct", 0)],
    (9, "return getPooledEthByShares(_sharesOf(_account));"): [("lido", "contracts/0.4.24/StETH.sol", "function balanceOf(", 0), ("lido", "contracts/0.4.24/StETH.sol", "function getPooledEthByShares(", 0)],
    (9, "uint256 wstETHAmount = stETH.getSharesByPooledEth(_stETHAmount);"): [("lido", "contracts/0.6.12/WstETH.sol", "function wrap(", 0)],
    (8, "returns (uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound);"): [("chainlink", "contracts/src/v0.8/shared/interfaces/AggregatorV3Interface.sol", "interface AggregatorV3Interface", 0)],
    (8, "return assets.mulDiv(totalSupply() + 10 ** _decimalsOffset(), totalAssets() + 1, rounding);"): [("oz", "contracts/token/ERC20/extensions/ERC4626.sol", "function _convertToShares(", 0), ("oz", "contracts/token/ERC20/extensions/ERC4626.sol", "function _convertToAssets(", 0)],
    (9, "if err := complete.Recover(rawSigns, rawIDs); err != nil {"): [("charon", "tbls/herumi.go", "func (Herumi) ThresholdAggregate(", 0)],
    (6, "blockAccessList.Merge(PreExecution("): [("geth", "core/state_processor.go", "blockAccessList.Merge(PreExecution(", 0)],
    (12, "scaledExcess := parentBlobGasUsed"): [("geth", "consensus/misc/eip4844/eip4844.go", "excessBlobGas = parentExcessBlobGas + parentBlobGasUsed", -1)],
    (4, "func (tx *LegacyTx) sigHash("): [("geth", "core/types/tx_dynamic_fee.go", ") sigHash(", 0), ("geth", "core/types/tx_legacy.go", ") sigHash(", 0)],
    (7, "ret = append(ret, packNum("): [("geth", "accounts/abi/argument.go", "func (arguments Arguments) Pack(", 0)],
    (7, "case logs := <-matchedLogs:"): [("geth", "eth/filters/api.go", "func (api *FilterAPI) Logs(", 0)],
    (6, "gasLimit, gasBudget := systemCallGasBudget(evm)"): [("geth", "core/state_processor.go", "func ProcessBeaconBlockRoot(", 0)],
    (2, "func (d *state) padAndPermute() {"): [("geth", "crypto/keccak/sha3.go", "func (d *state) Write(p []byte)", 0),
                                              ("geth", "crypto/keccak/sha3.go", "func (d *state) padAndPermute() {", 0)],
    (2, "func (f *Fork) computeDomain("): [("geth", "beacon/types/header.go", "func (h *Header) Hash() common.Hash {", 0),
                                         ("geth", "beacon/params/config.go", "func (f *Fork) computeDomain(", 0)],
    (3, "Otherwise branch out at the index where they differ."): [("geth", "trie/trie.go", "matchlen := prefixLen(key, n.Key)", -1)],
    (3, "rn, err := t.resolveAndTrack(n, prefix)"): [("geth", "trie/trie.go", "dirty, nn, err := t.insert(n.Children[key[0]]", -1)],
    (3, "func (h *hasher) encodeShortNode("): [("geth", "trie/hasher.go", "func (h *hasher) encodeShortNode(", 0),
                                             ("geth", "trie/node_enc.go", "func (n *fullnodeEncoder) encode(", 0)],
    (6, "func (obj *Header) EncodeRLP("): [("geth", "core/types/gen_header_rlp.go", "func (obj *Header) EncodeRLP(", 0)],
    (6, "func NewEVMBlockContext("): [("geth", "core/evm.go", "func NewEVMBlockContext(", 0)],
    (6, "func (st *stateTransition) buyGas() error {"): [("geth", "core/state_transition.go", "func (st *stateTransition) buyGas() error {", 0)],
    (7, "function _doProxyCall() internal {"): [("op", "packages/contracts-bedrock/src/universal/Proxy.sol", "function _doProxyCall() internal {", 0)],
    (8, "// SimpleAccount.sol"): [("aa", "contracts/core/BaseAccount.sol", "function validateUserOp(", 0),
                                 ("aa", "contracts/accounts/SimpleAccount.sol", "function _validateSignature(", 0)],
    (11, "func (c *SimulatedBeacon) sealBlock("): [("geth", "eth/catalyst/simulated_beacon.go", "func (c *SimulatedBeacon) sealBlock(", 0)],
    (12, "func unmarshalDepositVersion0("): [("op", "op-node/rollup/derive/deposit_log.go", "func unmarshalDepositVersion0(", 0),
                                           ("op", "op-node/rollup/derive/deposit_source.go", "func (dep *UserDepositSource) SourceHash(", 0)],
    (1, "pool.newHeadSub = chain"): [("geth", "core/txpool/txpool.go", "pool.newHeadSub = chain", 0),
                                     ("geth", "core/blockchain.go", "chainHeadFeed.Send(ChainHeadEvent{Header: block", 0)],
    (2, "var DefaultBaseDerivationPath"): [("geth", "accounts/hd.go", "var DefaultBaseDerivationPath", 0)],
    (2, "msgdata   = (*C.uchar)"): [("geth", "crypto/secp256k1/secp256.go", "msgdata   = (*C.uchar)", -1)],
    (2, "case b < 0x80:"): [("geth", "rlp/decode.go", "case b < 0x80:", -1)],
    (3, "fullNode struct {"): [("geth", "trie/node.go", "fullNode struct {", -1)],
    (4, "func suitableCallbacks("): [("geth", "rpc/service.go", "func suitableCallbacks(", 0)],
    (4, "func (h *handler) handleCall("): [("geth", "rpc/handler.go", "func (h *handler) handleCall(", 0)],
    (4, "func (api *TransactionAPI) SendRawTransaction("): [("geth", "internal/ethapi/api.go", ") SendRawTransaction(ctx", 0)],
    (4, "data := hopdong.NewToken().PackTransfer("): [("sach", "ch04/namloai/main.go", "data := hopdong.NewToken().PackTransfer(", 0)],
    (4, "types.SignSetCode(bobKey"): [("sach", "ch04/uyquyen/main.go", "// Bob ký ủy quyền; Alice gửi", 0)],
    (5, "op = contract.GetOp(pc)"): [("geth", "core/vm/interpreter.go", "op = contract.GetOp(pc)", -7)],
    (5, "SstoreSentryGasEIP2200"): [("geth", "core/vm/operations_acl.go", "func makeGasSStoreFunc(", 2)],
    (6, "func bloomFilter("): [("geth", "eth/filters/filter.go", "func bloomFilter(", 0)],
    (7, "contract BoDem {"): [("sach", "hopdong/UyNhiem.sol", "contract BoDem {", 0)],
    (7, "uint64 constant E = 7;"): [("sach", "hopdong/BoTri.sol", "uint8 a = 0x11;", 0)],
    (7, "contract Cuoi is Trai, Phai"): [("sach", "hopdong/KeThua.sol", "contract Goc", 0)],
    (7, "contract Shop is Owned {"): [("sach", "hopdong/Shop.sol", "contract Shop is Owned {", 0)],
    (7, "event Listed(uint256 indexed id, address indexed seller,\n"): [("sach", "hopdong/Shop.sol", "event Listed(", 0)],
    (7, "basefeeWiggleMultiplier"): [("geth", "accounts/abi/bind/v2/base.go", "func (c *BoundContract) createDynamicTx(", 0)],
    (7, "case ev := <-es.logsCh:"): [("geth", "eth/filters/filter_system.go", "case ev := <-es.txsCh:", -2)],
    (7, "alice := bind.NewKeyedTransactor("): [("sach", "ch07/cuahang/main.go", "bind.NewKeyedTransactor(mang.AliceKey", 0)],
    (7, "bind.FilterEvents(shop"): [("sach", "ch07/cuahang/main.go", "bind.FilterEvents(shop", 0)],
    (7, "prep  func(e *env)"): [("sach", "ch07/kiemthu/shop_test.go", "range []struct {", 0)],
    (8, "func (t *callTracer) OnEnter("): [("geth", "eth/tracers/native/call.go", "func (t *callTracer) OnEnter(", 0)],
    (8, "func (e *E) Call(from"): [("sach", "ch08/thu/thu.go", "func (e *E) Call(from", 0)],
    (8, 'typedData.HashStruct("EIP712Domain"'): [("geth", "signer/core/apitypes/types.go", 'typedData.HashStruct("EIP712Domain"', 0)],
    (8, "struct Phien {"): [("sach", "hopdong/DauGia.sol", "struct Phien {", 0)],
    (8, "_iterateValidationPhase(ops, opInfos"): [("aa", "contracts/core/EntryPoint.sol", "function handleOps(", 0)],
    (8, "func (t *erc7562Tracer) storeUsedOpcode("): [("geth", "eth/tracers/native/erc7562.go", ") handleGasObserved(", 0)],
    (9, "relay.PublicKey.String() != bidInfo.pubkey"): [("boost", "server/get_header.go", "if relay.PublicKey.String() != bidInfo.pubkey", 0)],
    (11, "maxReplacements = 10"): [("geth", "p2p/discover/table.go", "bucketSize      = 16", -1)],
    (12, "func BlobToCommitment("): [("geth", "crypto/kzg4844/kzg4844.go", "func BlobToCommitment(", 0)],
    (12, "func Step("): [("sach", "ch12/rollup/main.go", "func Step(", 0)],
    (12, "function submit("): [("sach", "hopdong/RollupNho.sol", "function submit(", 0)],
    (12, "Filter out batches that were included too late"): [("op", "op-node/rollup/derive/batches.go", "Filter out batches that were included too late", 0)],
    (12, "outputRootClaim.raw() != Hashing.hashOutputRootProof"): [("op", "packages/contracts-bedrock/src/L1/OptimismPortal2.sol", "outputRootClaim.raw() != Hashing.hashOutputRootProof", 0)],
    (13, "func (c *ChainConfig) IsAmsterdam("): [("geth", "params/config.go", "func (c *ChainConfig) IsAmsterdam(", 0)],
    (13, "def count_leading_zeros("): [("exec", "src/ethereum/forks/osaka/vm/instructions/bitwise.py", "def count_leading_zeros(", 0)],
    (13, "type AccountAccess struct"): [("geth", "core/types/bal/bal_encoding.go", "type AccountAccess struct", 0)],
}
da_dung = set()


def manual(ch, block):
    text = "\n".join(block)
    for (c, mark), srcs in TAY.items():
        if c != ch or mark not in text:
            continue
        da_dung.add((c, mark))
        res = []
        for repo, f, m, d in srcs:
            for n, line in enumerate(open(f"{REPOS[repo][0] if repo in REPOS else KHAC[repo]}/{f}", encoding="utf8"), 1):
                if m in line:
                    res.append((repo, f, n + d))
                    break
            else:
                print(f"không tìm được dấu hiệu: ch{ch} {f} {m}", file=sys.stderr)
        return res
    return None


begin = re.compile(r"\\begin\{minted\}(?:\[[^\]]*\])?\{(\w+)\}")
tag = re.compile(r"^\\nguonma(?:tiep)?\{[^}]*\}\{[^}]*\}\{\d+\}\n", re.M)
total = found = 0
missing = []
for ch in range(1, 14):
    path = f"chapters/ch{ch}/main.tex"
    text = tag.sub("", open(path, encoding="utf8").read())
    lines = text.split("\n")
    out, i = [], 0
    while i < len(lines):
        m = begin.search(lines[i])
        out.append(lines[i])
        if not m or m.group(1) not in LANG_REPOS:
            i += 1
            continue
        j = i + 1
        while "\\end{minted}" not in lines[j]:
            out.append(lines[j])
            j += 1
        out.append(lines[j])
        total += 1
        tay = manual(ch, lines[i + 1:j])
        if tay:
            found += 1
            for thu_tu, (repo, f, start) in enumerate(tay):
                lenh = "nguonmatiep" if thu_tu else "nguonma"
                out.append(f"\\{lenh}{{{repo}}}{{{f}}}{{{start}}}")
                if CHECK:
                    print(f"ch{ch}:{i + 1:5d} {repo:4} {f}:{start}  (ánh xạ tay)")
            i = j + 1
            continue
        loc, sig = locate(lines[i + 1:j], m.group(1))
        if loc:
            found += 1
            repo, f, start, score, n = loc
            out.append(f"\\nguonma{{{repo}}}{{{f}}}{{{start}}}")
            if CHECK:
                print(f"ch{ch}:{i + 1:5d} {repo:4} {f}:{start}  ({score}/{n} dòng khớp)")
        else:
            missing.append((ch, i + 1, m.group(1), sig[0] if sig else "(khối quá ngắn)"))
        i = j + 1
    if not CHECK:
        open(path, "w", encoding="utf8").write("\n".join(out))
# Giả mã: \nguonalg{kho}{tệp}{dấu hiệu}{dòng}. Tìm lại dòng đầu tiên chứa dấu hiệu và cập nhật số dòng.
ROOTS = {k: v[0] for k, v in REPOS.items()}
ROOTS["eips"] = f"{E}/EIPs"
ROOTS["ssz"] = f"{E}/ssz-specs"
ROOTS.update(KHAC)
for k in TAY:
    if k not in da_dung:
        print(f"ánh xạ tay không dùng tới: {k}", file=sys.stderr)
alg = re.compile(r"\\(nguonalg|nguondn)\{(\w+)\}\{([^}]*)\}\{([^}]*)\}\{(\d+)\}")
nalg = 0
for ch in range(1, 14):
    path = f"chapters/ch{ch}/main.tex"
    text = open(path, encoding="utf8").read()

    def fix(m):
        global nalg
        cmd, repo, f, mark, old = m.groups()
        key = mark.replace("\\_", "_")
        for n, line in enumerate(open(f"{ROOTS[repo]}/{f}", encoding="utf8"), 1):
            if key in line:
                nalg += 1
                if str(n) != old:
                    print(f"ch{ch}: {f} {mark}: dòng {old} -> {n}", file=sys.stderr)
                return "\\" + cmd + "{" + repo + "}{" + f + "}{" + mark + "}{" + str(n) + "}"
        print(f"không tìm được dấu hiệu: ch{ch} {f} {mark}", file=sys.stderr)
        return m.group(0)

    new = alg.sub(fix, text)
    if new != text and not CHECK:
        open(path, "w", encoding="utf8").write(new)
print(f"{nalg} giả mã có dòng nguồn", file=sys.stderr)
print(f"{found}/{total} khối có nguồn", file=sys.stderr)
for ch, n, lang, first in missing:
    print(f"không tìm được: ch{ch}:{n} ({lang}) {first[:70]}", file=sys.stderr)
