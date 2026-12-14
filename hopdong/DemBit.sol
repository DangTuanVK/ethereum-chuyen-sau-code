// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Đếm số bit 0 đứng đầu của một từ 256 bit theo ba cách.
contract DemBit {
    /// Tìm nhị phân: thử dịch 128, 64, ..., 1 bit.
    function timNhiPhan(uint256 x) external pure returns (uint256 r) {
        unchecked {
            if (x == 0) return 256;
            r = 255;
            for (uint256 s = 128; s != 0; s >>= 1) {
                if (x >> s != 0) {
                    x >>= s;
                    r -= s;
                }
            }
        }
    }

    /// Phiên bản trong văn bản EIP-7939: năm phép dịch và một bảng tra 32 byte.
    function bangTra(uint256 x) external pure returns (uint256 r) {
        assembly ("memory-safe") {
            r := shl(7, lt(0xffffffffffffffffffffffffffffffff, x))
            r := or(r, shl(6, lt(0xffffffffffffffff, shr(r, x))))
            r := or(r, shl(5, lt(0xffffffff, shr(r, x))))
            r := or(r, shl(4, lt(0xffff, shr(r, x))))
            r := or(r, shl(3, lt(0xff, shr(r, x))))
            r := add(xor(r, byte(and(0x1f, shr(shr(r, x), 0x8421084210842108cc6318c6db6d54be)),
                0xf8f9f9faf9fdfafbf9fdfcfdfafbfcfef9fafdfafcfcfbfefafafcfbffffffff)), iszero(x))
        }
    }

    /// Lệnh CLZ, có từ nâng cấp Osaka.
    function lenhClz(uint256 x) external pure returns (uint256 r) {
        assembly ("memory-safe") {
            r := clz(x)
        }
    }

    /// Hàm rỗng cùng chữ ký, dùng để trừ chi phí điều phối.
    function rong(uint256 x) external pure returns (uint256 r) {
        r = x;
    }
}
