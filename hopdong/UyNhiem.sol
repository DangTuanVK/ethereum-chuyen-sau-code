// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Hợp đồng ủy nhiệm tối giản theo quy ước slot của ERC-1967.
contract UyNhiem {
    // keccak256("eip1967.proxy.implementation") - 1
    bytes32 constant SLOT = 0x360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc;

    event Upgraded(address indexed implementation);

    constructor(address impl) {
        assembly { sstore(SLOT, impl) }
        emit Upgraded(impl);
    }

    fallback() external payable {
        assembly {
            calldatacopy(0, 0, calldatasize())
            let ok := delegatecall(gas(), sload(SLOT), 0, calldatasize(), 0, 0)
            returndatacopy(0, 0, returndatasize())
            switch ok
            case 0 { revert(0, returndatasize()) }
            default { return(0, returndatasize()) }
        }
    }
}

/// Bộ đếm dùng sau hợp đồng ủy nhiệm.
contract BoDem {
    uint256 public count;

    function increment() external returns (uint256) { return ++count; }
}
