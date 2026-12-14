// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

interface IToken {
    function transfer(address to, uint256 value) external returns (bool);
}

/// Chuyển token bằng hai cách: tin vào chữ ký hàm chuẩn, và kiểm tra dữ liệu trả về thô.
contract ChuyenAnToan {
    error CallFailed();

    function direct(address token, address to, uint256 v) external returns (bool) {
        return IToken(token).transfer(to, v);
    }

    function safe(address token, address to, uint256 v) external {
        (bool ok, bytes memory ret) = token.call(abi.encodeCall(IToken.transfer, (to, v)));
        if (!ok) revert CallFailed();
        if (ret.length == 0) {
            if (token.code.length == 0) revert CallFailed();
        } else if (!abi.decode(ret, (bool))) {
            revert CallFailed();
        }
    }
}

/// Token không trả về gì khi thành công.
contract TokenKhongTra {
    function transfer(address, uint256) external {}
}

/// Token trả về false thay cho hoàn tác.
contract TokenTraFalse {
    function transfer(address, uint256) external pure returns (bool) { return false; }
}

/// Token đúng chuẩn.
contract TokenDung {
    function transfer(address, uint256) external pure returns (bool) { return true; }
}
