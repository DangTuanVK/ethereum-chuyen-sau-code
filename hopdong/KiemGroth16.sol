// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Kiểm tra bằng chứng Groth16 trên đường cong BN254, mạch có một đầu vào công khai.
/// Khóa kiểm tra được ghi vào bytecode lúc triển khai (immutable), nên không tốn SLOAD.
contract KiemGroth16 {
    // p: modulus của trường tọa độ; r: cấp của nhóm, cũng là modulus của trường vô hướng.
    uint256 constant P = 21888242871839275222246405745257275088696311157297823662689037894645226208583;
    uint256 constant R = 21888242871839275222246405745257275088548364400416034343698204186575808495617;

    uint256 immutable alphaX; uint256 immutable alphaY;
    uint256 immutable betaX1; uint256 immutable betaX0; uint256 immutable betaY1; uint256 immutable betaY0;
    uint256 immutable gammaX1; uint256 immutable gammaX0; uint256 immutable gammaY1; uint256 immutable gammaY0;
    uint256 immutable deltaX1; uint256 immutable deltaX0; uint256 immutable deltaY1; uint256 immutable deltaY0;
    uint256 immutable ic0X; uint256 immutable ic0Y; uint256 immutable ic1X; uint256 immutable ic1Y;

    constructor(uint256[18] memory k) {
        alphaX = k[0]; alphaY = k[1];
        betaX1 = k[2]; betaX0 = k[3]; betaY1 = k[4]; betaY0 = k[5];
        gammaX1 = k[6]; gammaX0 = k[7]; gammaY1 = k[8]; gammaY0 = k[9];
        deltaX1 = k[10]; deltaX0 = k[11]; deltaY1 = k[12]; deltaY0 = k[13];
        ic0X = k[14]; ic0Y = k[15]; ic1X = k[16]; ic1Y = k[17];
    }

    /// a, c thuộc G1 (x, y); b thuộc G2 (x1, x0, y1, y0); x là đầu vào công khai.
    function verify(uint256[2] calldata a, uint256[4] calldata b, uint256[2] calldata c, uint256 x) external view returns (bool) {
        require(x < R, "input");
        // L = IC0 + x * IC1, bằng hai hợp đồng tiền biên dịch 0x07 (nhân) và 0x06 (cộng).
        (bool ok, bytes memory l) = address(7).staticcall(abi.encode(ic1X, ic1Y, x));
        require(ok, "mul");
        (ok, l) = address(6).staticcall(abi.encodePacked(ic0X, ic0Y, l));
        require(ok, "add");
        // e(-A, B) * e(alpha, beta) * e(L, gamma) * e(C, delta) == 1, bằng hợp đồng 0x08.
        bytes memory q = abi.encodePacked(a[0], (P - a[1]) % P, b);
        q = bytes.concat(q, abi.encodePacked(alphaX, alphaY, betaX1, betaX0, betaY1, betaY0));
        q = bytes.concat(q, l, abi.encodePacked(gammaX1, gammaX0, gammaY1, gammaY0));
        q = bytes.concat(q, abi.encodePacked(c, deltaX1, deltaX0, deltaY1, deltaY0));
        (ok, l) = address(8).staticcall(q);
        require(ok, "pairing");
        return abi.decode(l, (uint256)) == 1;
    }
}
