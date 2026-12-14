// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Mã đích cho EIP-7702: chủ tài khoản gộp nhiều lời gọi vào một giao dịch.
contract GoiNhieu {
    struct Call {
        address to;
        uint256 value;
        bytes data;
    }

    error NotSelf();

    function execute(Call[] calldata calls) external payable {
        if (msg.sender != address(this)) revert NotSelf();
        for (uint256 i = 0; i < calls.length; i++) {
            (bool ok, bytes memory ret) = calls[i].to.call{value: calls[i].value}(calls[i].data);
            if (!ok) {
                assembly {
                    revert(add(ret, 32), mload(ret))
                }
            }
        }
    }

    receive() external payable {}
}
