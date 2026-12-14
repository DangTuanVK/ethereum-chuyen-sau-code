// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

interface IToken20 {
    function transfer(address, uint256) external returns (bool);
    function transferFrom(address, address, uint256) external returns (bool);
    function balanceOf(address) external view returns (uint256);
}

/// Sàn đổi ETH lấy token theo công thức tích không đổi, phí 0,3%.
contract San {
    IToken20 public immutable token;

    error TooLittle(uint256 got, uint256 want);

    constructor(IToken20 t) payable { token = t; }

    function reserves() public view returns (uint256 eth, uint256 tok) {
        return (address(this).balance, token.balanceOf(address(this)));
    }

    function buy(uint256 minOut) external payable returns (uint256 out) {
        (uint256 eth, uint256 tok) = reserves();
        eth -= msg.value;
        uint256 a = msg.value * 997;
        out = (tok * a) / (eth * 1000 + a);
        if (out < minOut) revert TooLittle(out, minOut);
        require(token.transfer(msg.sender, out));
    }

    function sell(uint256 amount, uint256 minOut) external returns (uint256 out) {
        (uint256 eth, uint256 tok) = reserves();
        uint256 a = amount * 997;
        out = (eth * a) / (tok * 1000 + a);
        if (out < minOut) revert TooLittle(out, minOut);
        require(token.transferFrom(msg.sender, address(this), amount));
        (bool ok, ) = msg.sender.call{value: out}("");
        require(ok);
    }
}
