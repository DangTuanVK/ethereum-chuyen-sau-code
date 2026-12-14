"""Thống kê loại, trạng thái của EIP trong kho và trạng thái các EIP thuộc Glamsterdam."""
import collections, glob, re, statistics, datetime
kho = "../code-ethereum/EIPs/EIPS"
def dau(p):
    t = open(p, encoding="utf8").read().split("---")[1]
    return dict(m.groups() for m in re.finditer(r"^([\w-]+): *(.*)$", t, re.M))
ds = {int(re.search(r"eip-(\d+)\.md", p)[1]): dau(p) for p in glob.glob(kho + "/eip-*.md")}
thieu = [s for s, d in ds.items() if "type" not in d]
print("không có trường type:", len(thieu), collections.Counter(ds[s].get("status") or ds[s].get("category") for s in thieu))
for s in thieu:
    ds[s].setdefault("type", "?")
print("số EIP trong kho:", len(ds))
bang = collections.Counter((d.get("category", d["type"]), d["status"]) for d in ds.values())
loai = sorted({k[0] for k in bang}); tt = ["Draft", "Review", "Last Call", "Final", "Living", "Stagnant", "Withdrawn", "Moved"]
print(f"{'':14}", *[f"{x:>9}" for x in tt])
for l in loai:
    print(f"{l:14}", *[f"{bang[l, x]:9}" for x in tt])
print(f"{'tổng':14}", *[f"{sum(bang[l, x] for l in loai):9}" for x in tt])
for so in (2780, 7495, 7688, 7708, 7732, 7778, 7843, 7916, 7928, 7954, 7976, 7981, 7997, 8024, 8037, 8038, 8045, 8061, 8246, 8282, 7975, 8070, 8136, 8159, 8189, 7904, 8261, 7805, 7864, 8141, 7939, 7773, 8081, 7723):
    d = ds[so]; print(so, "|", d["status"], "|", d["created"], "|", d["title"])
# Khoảng cách từ ngày tạo tới ngày kích hoạt trên mainnet của các EIP lớp lõi theo từng nâng cấp.
nc = {"London": ("2021-08-05", (1559, 3198, 3529, 3541, 3554)), "Cancun": ("2024-03-13", (1153, 4788, 4844, 5656, 6780, 7044, 7045, 7514, 7516)),
      "Prague": ("2025-05-07", (2537, 2935, 6110, 7002, 7251, 7549, 7623, 7685, 7691, 7702)), "Osaka": ("2025-12-03", (7594, 7823, 7825, 7883, 7917, 7918, 7934, 7939, 7951))}
for ten, (ngay, so) in nc.items():
    k = sorted((datetime.date.fromisoformat(ngay) - datetime.date.fromisoformat(ds[s]["created"])).days for s in so)
    print(f"{ten}: {len(so)} EIP, từ khi tạo tới khi kích hoạt: ngắn nhất {k[0]}, trung vị {statistics.median(k)}, dài nhất {k[-1]} ngày")
