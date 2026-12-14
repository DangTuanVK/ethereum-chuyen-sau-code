"""PTC 512 chỗ: xác suất bên tấn công giữ quá nửa, và mốc thời gian của slot trước và sau EIP-7732."""
from fractions import Fraction
from math import comb, log2, sqrt
N = 512
def duoi(p, k):                        # P[X >= k], X ~ Bin(N, p)
    p = Fraction(p).limit_denominator(1000)
    return sum(comb(N, i) * p**i * (1 - p)**(N - i) for i in range(k, N + 1))
for p in ("0.2", "0.25", "0.33", "1/3", "0.4", "0.45"):
    a = duoi(p, 257)
    print(f"tỷ lệ stake {p}: P[quá nửa PTC] = 2^{log2(a):.1f}; cần giữ thêm để chặn (>=256 im lặng) 2^{log2(duoi(p, 256)):.1f}")
for ten, b in (("ATTESTATION cũ", 3333), ("AGGREGATE cũ", 6667), ("ATTESTATION mới", 2500), ("AGGREGATE mới", 5000), ("PAYLOAD_DUE", 5000), ("PAYLOAD_ATTESTATION_DUE", 7500)):
    print(f"{ten}: {12 * b / 10000:.3f} s")
