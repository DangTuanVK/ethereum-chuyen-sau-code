// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Token cho phép chi tiêu bằng chữ ký EIP-712 (theo mẫu của ERC-2612).
contract GiayPhep {
    string public constant name = "Token Sach";
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;
    mapping(address => uint256) public nonces;

    bytes32 public constant PERMIT_TYPEHASH =
        keccak256("Permit(address owner,address spender,uint256 value,uint256 nonce,uint256 deadline)");
    bytes32 constant DOMAIN_TYPEHASH =
        keccak256("EIP712Domain(string name,string version,uint256 chainId,address verifyingContract)");

    error Expired(uint256 deadline);
    error BadSignature();

    constructor() { balanceOf[msg.sender] = 1000; }

    function DOMAIN_SEPARATOR() public view returns (bytes32) {
        return keccak256(abi.encode(DOMAIN_TYPEHASH, keccak256(bytes(name)), keccak256("1"), block.chainid, address(this)));
    }

    function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) external {
        if (block.timestamp > deadline) revert Expired(deadline);
        bytes32 h = keccak256(abi.encode(PERMIT_TYPEHASH, owner, spender, value, nonces[owner]++, deadline));
        address who = ecrecover(keccak256(abi.encodePacked(hex"1901", DOMAIN_SEPARATOR(), h)), v, r, s);
        if (who == address(0) || who != owner) revert BadSignature();
        allowance[owner][spender] = value;
    }

    function transferFrom(address from, address to, uint256 v) external returns (bool) {
        allowance[from][msg.sender] -= v;
        balanceOf[from] -= v;
        balanceOf[to] += v;
        return true;
    }
}

/// LỖI: chữ ký không có nonce, hạn dùng, hợp đồng hay chuỗi; ai cũng phát lại được.
contract RutBangChuKy {
    mapping(address => uint256) public balanceOf;

    function deposit() external payable { balanceOf[msg.sender] += msg.value; }

    function withdrawFor(address owner, address to, uint256 value, uint8 v, bytes32 r, bytes32 s) external {
        bytes32 h = keccak256(abi.encode(owner, to, value));
        require(ecrecover(h, v, r, s) == owner, "bad signature"); // cũng thiếu kiểm tra owner khác 0
        balanceOf[owner] -= value;
        (bool ok, ) = to.call{value: value}("");
        require(ok);
    }
}
