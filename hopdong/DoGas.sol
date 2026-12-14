// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Các cặp cách viết để so sánh gas.
contract DoGas {
    uint128 p1;
    uint128 p2; // cùng slot với p1
    uint128 q1;
    uint256 sep;
    uint128 q2; // khác slot với q1
    uint256 public total;

    error TooSmall(uint256 x);

    function packed(uint128 x) external { p1 = x; p2 = x; }
    function unpacked(uint128 x) external { q1 = x; q2 = x; }

    function sumMemory(uint256[] memory v) external pure returns (uint256 s) {
        for (uint256 i = 0; i < v.length; i++) s += v[i];
    }
    function sumCalldata(uint256[] calldata v) external pure returns (uint256 s) {
        for (uint256 i = 0; i < v.length; i++) s += v[i];
    }
    function sumUnchecked(uint256[] calldata v) external pure returns (uint256 s) {
        unchecked { for (uint256 i = 0; i < v.length; i++) s += v[i]; }
    }
    function addEach(uint256[] calldata v) external {
        for (uint256 i = 0; i < v.length; i++) total += v[i];
    }
    function addOnce(uint256[] calldata v) external {
        uint256 s = total;
        for (uint256 i = 0; i < v.length; i++) s += v[i];
        total = s;
    }

    function failString(uint256 x) external pure { require(x > 100, "x must be greater than one hundred"); }
    function failCustom(uint256 x) external pure { require(x > 100, TooSmall(x)); }
    function failAssert(uint256 x) external pure { assert(x > 100); }
    function failSub(uint256 x) external pure returns (uint256) { return x - 100; }
    function failIndex(uint256 x) external pure returns (uint256) { uint256[] memory v = new uint256[](3); return v[x]; }
    function failEmpty(uint256 x) external pure { require(x > 100); }
}
