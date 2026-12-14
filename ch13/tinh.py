"""Các phép tính trong bài toán của chương 13."""
CPSB = 1530
print("hợp đồng tối đa 64 KiB:", (65536 + 120) * CPSB, "gas trạng thái; 60 triệu gas chứa", 60_000_000 // CPSB, "byte")
khoi_nam = 365 * 86400 // 12
for gl in (60, 150, 200):
    b = gl * 10**6 / 2 / CPSB * khoi_nam
    print(f"giới hạn {gl} triệu: ở mục tiêu {gl * 10**6 / 2 / CPSB:.0f} byte mỗi khối, {b / 2**30:.1f} GiB mỗi năm")
print("DoS: gas một byte: mã 200; slot 20000/64 =", 20000 / 64, "; tài khoản 25000/120 =", round(25000 / 120, 1))
T = 44_372_860  # tổng số dư hiệu dụng dùng ở chương 9
for ten, han in (("hiện nay", min(256, T // 2**16)), ("EIP-8061", T // 2**15)):
    e = T / 3 / han
    print(f"{ten}: hạn mức rút {han} ETH mỗi epoch, 1/3 stake mất {e:.0f} epoch = {e * 384 / 86400:.0f} ngày")
for p, s in ((2, 207.43), (4, 104.55), (8, 61.55), (16, 37.21)):
    S = 412.31 / s; f = (p / S - 1) / (p - 1)
    print(f"{p} luồng: tăng tốc {S:.2f}, phần tuần tự theo Amdahl {100 * f:.1f}%")
print("nhánh cây 2^32 khóa: lục phân", 15 * 32 * 8, "byte, nhị phân", 32 * 32, "byte")
print("token tới người đã có: chênh", 42798 - 34398, "= 2 *", 10000 + 100 - 2900, "- 6000")
print("triển khai:", 120 + 1308 + 2 * 64, "byte =", (120 + 1308 + 128) * CPSB)
print("BAL: trần", 60_000_000 // 2000, "mục; cold sload rẻ nhất 2100 gas:", 60_000_000 // 2100)
