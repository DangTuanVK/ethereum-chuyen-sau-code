// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Rollup thu nhỏ để học: nhận gốc trạng thái kèm blob, có thời gian phản đối, rút tiền bằng bằng chứng Merkle.
/// Phần giải quyết tranh chấp được lược bỏ; owner đóng vai trò chơi chia đôi.
contract RollupNho {
    struct Lo {
        bytes32 root;      // gốc trạng thái sau lô
        bytes32 blobHash;  // versioned hash của dữ liệu lô
        uint64 time;
    }

    address immutable owner = msg.sender;
    uint64 public constant PERIOD = 7 days;
    uint256 constant R = 0x73eda753299d7d483339d80809a1d80553bda402fffe5bfeffffffff00000001; // cấp của F_r
    Lo[] public lo;
    mapping(uint256 => mapping(uint256 => bool)) public withdrawn;

    event Batch(uint256 indexed id, bytes32 root, bytes32 blobHash);

    error NoBlob();
    error BadProof();
    error TooEarly();
    error Done();

    function deposit() external payable {}

    /// Nộp một lô: giao dịch phải mang đúng một blob. (z, y) được chứng minh là P(z) = y.
    function submit(bytes32 root, bytes32 y, bytes calldata commitment, bytes calldata proof) external {
        bytes32 vh = blobhash(0);
        if (vh == 0) revert NoBlob();
        // z phụ thuộc cả dữ liệu blob và gốc mới, nên bên nộp không chọn trước được.
        bytes32 z = bytes32(uint256(keccak256(abi.encode(vh, root))) % R);
        (bool ok, ) = address(0x0a).staticcall(abi.encodePacked(vh, z, y, commitment, proof));
        if (!ok) revert BadProof();
        lo.push(Lo(root, vh, uint64(block.timestamp)));
        emit Batch(lo.length - 1, root, vh);
    }

    /// Hủy mọi lô từ id trở đi, khi bên phản đối thắng.
    function reject(uint256 id) external {
        require(msg.sender == owner && block.timestamp < lo[id].time + PERIOD);
        while (lo.length > id) lo.pop();
    }

    /// Rút toàn bộ số dư của lá thứ i theo lô id.
    function withdraw(uint256 id, uint256 i, address payable to, uint256 amount, bytes32[] calldata path) external {
        if (block.timestamp < lo[id].time + PERIOD) revert TooEarly();
        if (withdrawn[id][i]) revert Done();
        bytes32 h = keccak256(abi.encode(i, to, amount));
        for (uint256 d = 0; d < path.length; d++) {
            h = (i >> d) & 1 == 0 ? keccak256(abi.encode(h, path[d])) : keccak256(abi.encode(path[d], h));
        }
        if (h != lo[id].root) revert BadProof();
        withdrawn[id][i] = true;
        (bool ok, ) = to.call{value: amount}("");
        require(ok);
    }
}
