// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Phần lõi của ERC-721, dùng để học.
contract Nft {
    mapping(uint256 => address) public ownerOf;
    mapping(address => uint256) public balanceOf;
    mapping(uint256 => address) public getApproved;

    event Transfer(address indexed from, address indexed to, uint256 indexed tokenId);
    event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId);

    error NotAllowed();

    function mint(uint256 id) external {
        if (ownerOf[id] != address(0)) revert NotAllowed();
        ownerOf[id] = msg.sender;
        balanceOf[msg.sender] += 1;
        emit Transfer(address(0), msg.sender, id);
    }

    function approve(address to, uint256 id) external {
        if (ownerOf[id] != msg.sender) revert NotAllowed();
        getApproved[id] = to;
        emit Approval(msg.sender, to, id);
    }

    function transferFrom(address from, address to, uint256 id) external {
        address owner = ownerOf[id];
        if (owner != from || to == address(0)) revert NotAllowed();
        if (msg.sender != owner && msg.sender != getApproved[id]) revert NotAllowed();
        delete getApproved[id];
        balanceOf[from] -= 1;
        balanceOf[to] += 1;
        ownerOf[id] = to;
        emit Transfer(from, to, id);
    }
}
