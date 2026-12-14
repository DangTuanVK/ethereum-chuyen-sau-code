// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Minh họa bố trí biến trong lưu trữ.
contract BoTri {
    struct Point {
        uint64 x;
        uint64 y;
        uint256 w;
    }

    uint8 a = 0x11; //                                        slot 0, byte 0
    bool b = true; //                                         slot 0, byte 1
    address c = 0x3535353535353535353535353535353535353535; // slot 0, byte 2 tới 21
    uint128 d = 0xdddd; //                                    slot 1 (không vừa slot 0)
    uint64 constant E = 7; //                                 không chiếm slot
    uint64[] list; //                                         slot 2: độ dài
    mapping(address => mapping(address => uint256)) nested; // slot 3: luôn bằng 0
    string short = "Token Sach"; //                           slot 4
    string long = "Ethereum chuyen sau: tu giao dich den dong thuan"; // slot 5
    Point p = Point(1, 2, 3); //                              slot 6 và 7
    uint8 f = 0xff; //                                        slot 8
    uint256 transient t; //                                   slot 0 của lưu trữ tạm

    constructor(address alice, address bob) {
        for (uint64 i = 1; i <= 5; i++) list.push(i * 16);
        nested[alice][bob] = 70;
        t = 9;
    }
}
