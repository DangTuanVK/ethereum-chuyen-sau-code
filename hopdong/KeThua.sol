// SPDX-License-Identifier: MIT
pragma solidity ^0.9.0;

/// Thứ tự gọi super trong kế thừa hình thoi.
contract Goc {
    function path() public pure virtual returns (string memory) { return "Goc"; }
}
contract Trai is Goc {
    function path() public pure virtual override returns (string memory) { return string.concat("Trai > ", super.path()); }
}
contract Phai is Goc {
    function path() public pure virtual override returns (string memory) { return string.concat("Phai > ", super.path()); }
}
contract Cuoi is Trai, Phai {
    function path() public pure override(Trai, Phai) returns (string memory) { return string.concat("Cuoi > ", super.path()); }
}
