// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Hai tài khoản và tổng cung, đủ nhỏ để chứng minh tự động.
contract HaiSoDu {
    uint256 a;
    uint256 b;
    uint256 immutable total;

    constructor(uint256 t) { total = t; a = t; }

    function chuyenAB(uint256 v) external { a -= v; b += v; }
    function chuyenBA(uint256 v) external { b -= v; a += v; }
    function batBien() external view { assert(a + b == total); }
}

/// LỖI: phép cộng bị viết nhầm thứ tự kiểm tra, cho phép b tăng mà a không giảm.
contract HaiSoDuLoi {
    uint256 a;
    uint256 b;
    uint256 immutable total;

    constructor(uint256 t) { total = t; a = t; }

    function chuyenAB(uint256 v) external { if (v <= a) a -= v; b += v; }
    function batBien() external view { assert(a + b == total); }
}
