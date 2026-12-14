// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Phần của ERC-20 mà cửa hàng cần dùng.
interface IERC20 {
    function transfer(address to, uint256 value) external returns (bool);
    function transferFrom(address from, address to, uint256 value) external returns (bool);
}

/// Hợp đồng cơ sở: chỉ chủ sở hữu được gọi một số hàm.
abstract contract Owned {
    address public immutable owner;

    error NotOwner(address caller);

    constructor() {
        owner = msg.sender;
    }

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner(msg.sender);
        _;
    }
}

/// Cửa hàng giữ token của người bán và giao cho người trả đủ ETH.
contract Shop is Owned {
    struct Order {
        address seller; // slot 0 của đơn, 20 byte
        uint96 price; //   slot 0 của đơn, 12 byte; giá cả lô, tính bằng wei
        address token; //  slot 1 của đơn
        uint96 amount; //  slot 1 của đơn
    }

    uint256 public constant FEE_PERCENT = 1;

    Order[] public orders;
    mapping(address => uint256) public pending; // ETH chờ rút
    bool public paused;

    event Listed(uint256 indexed id, address indexed seller, address token, uint96 amount, uint96 price);
    event Sold(uint256 indexed id, address indexed buyer);

    error Paused();
    error WrongPayment(uint256 sent, uint256 price);
    error NotForSale(uint256 id);
    error TransferFailed();

    modifier whenOpen() {
        if (paused) revert Paused();
        _;
    }

    function list(address token, uint96 amount, uint96 price) external whenOpen returns (uint256 id) {
        id = orders.length;
        orders.push(Order({seller: msg.sender, price: price, token: token, amount: amount}));
        emit Listed(id, msg.sender, token, amount, price);
        if (!IERC20(token).transferFrom(msg.sender, address(this), amount)) revert TransferFailed();
    }

    function buy(uint256 id) external payable whenOpen {
        Order memory o = orders[id];
        if (o.seller == address(0)) revert NotForSale(id);
        if (msg.value != o.price) revert WrongPayment(msg.value, o.price);
        delete orders[id];
        uint256 fee = (msg.value * FEE_PERCENT) / 100;
        pending[owner] += fee;
        pending[o.seller] += msg.value - fee;
        emit Sold(id, msg.sender);
        if (!IERC20(o.token).transfer(msg.sender, o.amount)) revert TransferFailed();
    }

    function withdraw() external {
        uint256 amount = pending[msg.sender];
        pending[msg.sender] = 0;
        (bool ok, ) = msg.sender.call{value: amount}("");
        if (!ok) revert TransferFailed();
    }

    function setPaused(bool p) external onlyOwner {
        paused = p;
    }
}
