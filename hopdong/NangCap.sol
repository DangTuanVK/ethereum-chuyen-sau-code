// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

// CÁC HỢP ĐỒNG TRONG TỆP NÀY CỐ Ý CÓ LỖI ĐỂ HỌC. KHÔNG TRIỂN KHAI LÊN MẠNG THẬT.

/// LỖI: hợp đồng ủy nhiệm giữ địa chỉ logic và quản trị ở slot 0 và 1.
contract UyNhiemLoi {
    address public impl;
    address public admin;

    constructor(address i) { impl = i; admin = msg.sender; }

    fallback() external payable {
        address i = impl;
        assembly {
            calldatacopy(0, 0, calldatasize())
            let ok := delegatecall(gas(), i, 0, calldatasize(), 0, 0)
            returndatacopy(0, 0, returndatasize())
            switch ok
            case 0 { revert(0, returndatasize()) }
            default { return(0, returndatasize()) }
        }
    }
}

/// Logic có biến riêng ở slot 0 và 1.
contract LogicSo {
    uint256 public limit;
    uint256 public used;

    function setLimit(uint256 x) external { limit = x; }
}

/// Phiên bản 1 và 2 của một logic; phiên bản 2 chèn biến vào đầu.
contract LogicV1 {
    uint256 public total;
    address public owner;

    function init(address o) external { owner = o; } // LỖI: gọi được nhiều lần
    function add(uint256 x) external { total += x; }
}
contract LogicV2 {
    bool public paused; // LỖI: đẩy các biến cũ lùi lại một slot
    uint256 public total;
    address public owner;
}
contract LogicV2Dung {
    uint256 public total;
    address public owner;
    bool public paused; // thêm ở cuối
}

/// Mã ví cho EIP-7702. LỖI: ai cũng khởi tạo được, và phải khởi tạo sau khi ủy quyền.
contract ViUyQuyen {
    address public owner;

    function init(address o) external { require(owner == address(0)); owner = o; }

    function run(address payable to, uint256 v, bytes calldata d) external {
        require(msg.sender == owner, "not owner");
        (bool ok, ) = to.call{value: v}(d);
        require(ok);
    }

    receive() external payable {}
}
