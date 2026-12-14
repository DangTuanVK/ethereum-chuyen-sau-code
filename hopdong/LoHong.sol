// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

// CÁC HỢP ĐỒNG TRONG TỆP NÀY CỐ Ý CÓ LỖI ĐỂ HỌC. KHÔNG TRIỂN KHAI LÊN MẠNG THẬT.

/// LỖI: xác thực bằng tx.origin.
contract ViOrigin {
    address public owner = msg.sender;

    function pay(address payable to, uint256 v) external {
        require(tx.origin == owner, "not owner");
        (bool ok, ) = to.call{value: v}("");
        require(ok);
    }

    receive() external payable {}
}

/// Trang lừa đảo: chủ ví gọi claim, hợp đồng gọi ngược lại ví.
contract LuaDao {
    function claim(ViOrigin vi) external { vi.pay(payable(address(this)), address(vi).balance); }
    receive() external payable {}
}

/// LỖI: phép nhân không kiểm tra tràn, cùng dạng với CVE-2018-10299.
contract TokenTran {
    mapping(address => uint256) public balanceOf;

    constructor() { balanceOf[msg.sender] = 1000; }

    function batchTransfer(address[] calldata to, uint256 v) external {
        unchecked {
            uint256 sum = to.length * v;
            require(balanceOf[msg.sender] >= sum);
            balanceOf[msg.sender] -= sum;
            for (uint256 i = 0; i < to.length; i++) balanceOf[to[i]] += v;
        }
    }
}

/// LỖI: trả thưởng cho mọi người trong một vòng lặp.
contract ChiaThuong {
    address[] public holders;

    function join() external { holders.push(msg.sender); }
    function joinMany(uint256 n) external { for (uint256 i = 0; i < n; i++) holders.push(address(uint160(0x1000000 + holders.length))); }

    function payAll() external payable {
        uint256 share = msg.value / holders.length;
        for (uint256 i = 0; i < holders.length; i++) {
            (bool ok, ) = holders[i].call{value: share}("");
            require(ok); // một người từ chối nhận là cả vòng lặp thất bại
        }
    }
}

/// Quỹ góp vốn: phần của mỗi người tỷ lệ với số cổ phần.
contract QuyCoPhan {
    mapping(address => uint256) public shares;
    uint256 public totalShares;
    uint256 immutable virtualShares; // 0: có lỗi làm tròn; > 0: có phần ảo

    constructor(uint256 v) { virtualShares = v; }

    function deposit() external payable returns (uint256 s) {
        uint256 assets = address(this).balance - msg.value;
        uint256 supply = totalShares + virtualShares;
        s = supply == 0 ? msg.value : (msg.value * supply) / (assets + (virtualShares > 0 ? 1 : 0));
        shares[msg.sender] += s;
        totalShares += s;
    }

    function withdraw() external {
        uint256 s = shares[msg.sender];
        uint256 v = (s * (address(this).balance + (virtualShares > 0 ? 1 : 0))) / (totalShares + virtualShares);
        shares[msg.sender] = 0;
        totalShares -= s;
        (bool ok, ) = msg.sender.call{value: v}("");
        require(ok);
    }

    receive() external payable {} // nhận ETH gửi thẳng
}
