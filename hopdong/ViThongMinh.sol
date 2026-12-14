// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Thao tác người dùng ở dạng đóng gói của ERC-4337.
struct PackedUserOperation {
    address sender;
    uint256 nonce;
    bytes initCode;
    bytes callData;
    bytes32 accountGasLimits;
    uint256 preVerificationGas;
    bytes32 gasFees;
    bytes paymasterAndData;
    bytes signature;
}

/// Phần giao diện của EntryPoint mà sách dùng tới.
interface IEntryPoint {
    function handleOps(PackedUserOperation[] calldata ops, address payable beneficiary) external;
    function getUserOpHash(PackedUserOperation calldata op) external view returns (bytes32);
    function getNonce(address sender, uint192 key) external view returns (uint256);
    function depositTo(address account) external payable;
    function balanceOf(address account) external view returns (uint256);
    event UserOperationEvent(bytes32 indexed userOpHash, address indexed sender, address indexed paymaster,
        uint256 nonce, bool success, uint256 actualGasCost, uint256 actualGasUsed);
    error FailedOp(uint256 opIndex, string reason);
    error FailedOpWithRevert(uint256 opIndex, string reason, bytes inner);
}

/// Ví hợp đồng tối giản: khóa chủ, khóa phiên có hạn mức, chữ ký ERC-1271.
contract ViThongMinh {
    struct Session { address target; uint48 until; uint256 limit; }

    IEntryPoint immutable entryPoint;
    address public owner;
    mapping(address => Session) public sessions;

    bytes32 constant DOMAIN_TYPEHASH = keccak256("EIP712Domain(uint256 chainId,address verifyingContract)");
    bytes32 constant WRAP_TYPEHASH = keccak256("ViThongMinh(bytes32 hash)");

    error NotAllowed();

    modifier onlyTrusted() {
        if (msg.sender != address(entryPoint) && msg.sender != owner && msg.sender != address(this)) revert NotAllowed();
        _;
    }

    constructor(IEntryPoint ep, address o) { (entryPoint, owner) = (ep, o); }

    receive() external payable {}

    /// Trả về 0: hợp lệ; 1: sai chữ ký; khác: kèm hạn dùng của khóa phiên ở bit 160..207.
    function validateUserOp(PackedUserOperation calldata op, bytes32 opHash, uint256 missing)
        external returns (uint256 data)
    {
        if (msg.sender != address(entryPoint)) revert NotAllowed();
        address signer = recover(opHash, op.signature);
        if (signer != owner) data = checkSession(signer, op.callData);
        if (missing > 0) {
            (bool ok, ) = msg.sender.call{value: missing}("");
            ok; // EntryPoint tự kiểm tra số dư đặt cọc
        }
    }

    /// Khóa phiên chỉ được gọi execute tới một hợp đồng, với giá trị không vượt hạn mức.
    function checkSession(address signer, bytes calldata cd) internal view returns (uint256) {
        Session storage s = sessions[signer];
        if (signer == address(0) || s.target == address(0)) return 1;
        if (bytes4(cd) != this.execute.selector) return 1;
        (address to, uint256 value, ) = abi.decode(cd[4:], (address, uint256, bytes));
        if (to != s.target || value > s.limit) return 1;
        return uint256(s.until) << 160;
    }

    function execute(address to, uint256 value, bytes calldata data) external onlyTrusted { run(to, value, data); }

    function executeBatch(address[] calldata to, uint256[] calldata value, bytes[] calldata data) external onlyTrusted {
        for (uint256 i = 0; i < to.length; i++) run(to[i], value[i], data[i]);
    }

    function setSession(address key, Session calldata s) external onlyTrusted { sessions[key] = s; }

    /// ERC-1271: chữ ký phải gắn với ví này, vì một chủ có thể có nhiều ví.
    function isValidSignature(bytes32 h, bytes calldata sig) external view returns (bytes4) {
        bytes32 domain = keccak256(abi.encode(DOMAIN_TYPEHASH, block.chainid, address(this)));
        bytes32 wrapped = keccak256(abi.encodePacked(hex"1901", domain, keccak256(abi.encode(WRAP_TYPEHASH, h))));
        return recover(wrapped, sig) == owner ? this.isValidSignature.selector : bytes4(0xffffffff);
    }

    function run(address to, uint256 value, bytes calldata data) internal {
        (bool ok, bytes memory ret) = to.call{value: value}(data);
        if (!ok) assembly { revert(add(ret, 32), mload(ret)) }
    }

    function recover(bytes32 h, bytes calldata sig) internal pure returns (address) {
        if (sig.length != 65) return address(0);
        return ecrecover(h, uint8(sig[64]), bytes32(sig[:32]), bytes32(sig[32:64]));
    }
}

/// Nhà máy tạo ví tại địa chỉ xác định trước bằng CREATE2.
contract NhaMayVi {
    IEntryPoint immutable entryPoint;

    constructor(IEntryPoint ep) { entryPoint = ep; }

    function create(address owner, uint256 salt) external returns (address a) {
        a = predict(owner, salt);
        if (a.code.length == 0) new ViThongMinh{salt: bytes32(salt)}(entryPoint, owner);
    }

    function predict(address owner, uint256 salt) public view returns (address) {
        bytes32 h = keccak256(abi.encodePacked(type(ViThongMinh).creationCode, abi.encode(entryPoint, owner)));
        return address(uint160(uint256(keccak256(abi.encodePacked(hex"ff", address(this), salt, h)))));
    }
}

interface ITokenTra {
    function transferFrom(address from, address to, uint256 v) external returns (bool);
}

/// Bên trả phí hộ: ứng ETH cho EntryPoint và thu lại bằng token theo tỉ giá cố định.
contract TraBangToken {
    IEntryPoint immutable entryPoint;
    ITokenTra immutable token;
    uint256 public constant WEI_PER_TOKEN = 1e12;
    uint256 constant POST_GAS = 45000; // gas ước tính của chính postOp

    constructor(IEntryPoint ep, ITokenTra t) { (entryPoint, token) = (ep, t); }

    modifier onlyEntryPoint() { require(msg.sender == address(entryPoint)); _; }

    /// Thu trước theo chi phí tối đa; context giữ người trả và số đã thu.
    function validatePaymasterUserOp(PackedUserOperation calldata op, bytes32, uint256 maxCost)
        external onlyEntryPoint returns (bytes memory context, uint256 validationData)
    {
        uint256 charged = units(maxCost);
        require(token.transferFrom(op.sender, address(this), charged));
        return (abi.encode(op.sender, charged), 0);
    }

    /// Chạy sau thao tác, kể cả khi thao tác hoàn tác: trả lại phần thu thừa.
    function postOp(uint8, bytes calldata context, uint256 actualGasCost, uint256 feePerGas) external onlyEntryPoint {
        (address payer, uint256 charged) = abi.decode(context, (address, uint256));
        uint256 due = units(actualGasCost + POST_GAS * feePerGas);
        if (due < charged) TokenTra(address(token)).transfer(payer, charged - due);
    }

    function units(uint256 v) internal pure returns (uint256) { return (v + WEI_PER_TOKEN - 1) / WEI_PER_TOKEN; }
}

/// Token dùng để trả phí.
contract TokenTra {
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;

    function mint(address to, uint256 v) external { balanceOf[to] += v; }
    function approve(address s, uint256 v) external returns (bool) { allowance[msg.sender][s] = v; return true; }
    function transfer(address to, uint256 v) external returns (bool) { return move(msg.sender, to, v); }
    function transferFrom(address from, address to, uint256 v) external returns (bool) {
        allowance[from][msg.sender] -= v;
        return move(from, to, v);
    }
    function move(address from, address to, uint256 v) internal returns (bool) {
        balanceOf[from] -= v;
        balanceOf[to] += v;
        return true;
    }
}

/// LỖI: kiểm tra thời điểm ngay trong bước xác minh; bên gom thao tác từ chối theo ERC-7562.
contract ViDocGio {
    uint256 until = type(uint256).max;

    function validateUserOp(PackedUserOperation calldata, bytes32, uint256) external view returns (uint256) {
        require(block.timestamp < until);
        return 0;
    }
}
