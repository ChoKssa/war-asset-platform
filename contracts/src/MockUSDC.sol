// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {ERC20} from "openzeppelin-contracts/contracts/token/ERC20/ERC20.sol";
import {Ownable} from "openzeppelin-contracts/contracts/access/Ownable.sol";

/// @title MockUSDC
/// @notice Mintable ERC20 with 6 decimals.
contract MockUSDC is ERC20, Ownable {
    error ZeroAddress();

    constructor(address initialOwner) ERC20("Mock USD Coin", "USDC") Ownable(initialOwner) {}

    function decimals() public pure override returns (uint8) {
        return 6;
    }

    function mint(address to, uint256 amount) external onlyOwner {
        if (to == address(0)) revert ZeroAddress();
        _mint(to, amount);
    }
}
