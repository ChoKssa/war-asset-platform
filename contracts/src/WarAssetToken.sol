// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {ERC20} from "openzeppelin-contracts/contracts/token/ERC20/ERC20.sol";
import {Ownable} from "openzeppelin-contracts/contracts/access/Ownable.sol";

interface IComplianceRegistry {
    function isAllowed(address account) external view returns (bool);
    function isOperator(address op) external view returns (bool);
}

/// @title WarAssetToken (WAT)
/// @notice ERC-20 token enforcing on-chain compliance via ComplianceRegistry.
///         - Transfers require both sender and receiver to be allowed.
///         - Mint is only allowed to whitelisted/allowed addresses.
///         - Mint can be executed by token owner or registry operators.
contract WarAssetToken is ERC20, Ownable {
    error ZeroAddress();
    error NotOwnerOrRegistryOperator();
    error ComplianceViolation(address account);

    IComplianceRegistry public immutable REGISTRY;

    constructor(address initialOwner, address complianceRegistry)
        ERC20("War Asset Token", "WAT")
        Ownable(initialOwner)
    {
        if (complianceRegistry == address(0)) revert ZeroAddress();
        REGISTRY = IComplianceRegistry(complianceRegistry);
    }

    // --- Mint/Burn API ---

    /// @notice Mint WAT to a whitelisted/allowed address.
    /// @dev Callable by token owner OR an operator in the ComplianceRegistry.
    function mint(address to, uint256 amount) external {
        if (to == address(0)) revert ZeroAddress();
        if (msg.sender != owner() && !REGISTRY.isOperator(msg.sender)) {
            revert NotOwnerOrRegistryOperator();
        }
        _mint(to, amount); // compliance check happens in _update (from=0)
    }

    /// @dev Restricting burn to owner keeps it simple; you can relax later if needed.
    function burn(address from, uint256 amount) external onlyOwner {
        if (from == address(0)) revert ZeroAddress();
        _burn(from, amount); // compliance check happens in _update (to=0)
    }

    // --- Compliance enforcement ---

    /// @dev OZ v5 ERC20 uses _update for transfer/mint/burn.
    function _update(address from, address to, uint256 value) internal override {
        // Mint: from == address(0)
        if (from == address(0)) {
            if (!REGISTRY.isAllowed(to)) revert ComplianceViolation(to);
        }
        // Burn: to == address(0)
        else if (to == address(0)) {
            if (!REGISTRY.isAllowed(from)) revert ComplianceViolation(from);
        }
        // Transfer: both ends must be allowed
        else {
            if (!REGISTRY.isAllowed(from)) revert ComplianceViolation(from);
            if (!REGISTRY.isAllowed(to)) revert ComplianceViolation(to);
        }

        super._update(from, to, value);
    }
}
