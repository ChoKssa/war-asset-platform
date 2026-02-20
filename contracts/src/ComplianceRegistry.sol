// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Ownable} from "openzeppelin-contracts/contracts/access/Ownable.sol";

/// @title ComplianceRegistry
/// @notice On-chain compliance registry using whitelist + blacklist.
///         Operators can manage lists, owner manages operators.
contract ComplianceRegistry is Ownable {
    // --- Errors ---
    error NotOwnerOrOperator();
    error ZeroAddress();

    // --- Storage ---
    mapping(address => bool) private _operators;
    mapping(address => bool) private _whitelisted;
    mapping(address => bool) private _blacklisted;

    // --- Events ---
    event OperatorSet(address indexed operator, bool allowed);
    event WhitelistSet(address indexed account, bool allowed);
    event BlacklistSet(address indexed account, bool allowed);

    constructor(address initialOwner) Ownable(initialOwner) {}

    // --- Modifiers ---
    modifier onlyOwnerOrOperator() {
        _onlyOwnerOrOperator();
        _;
    }

    // --- Views ---
    function _onlyOwnerOrOperator() internal view {
        if (msg.sender != owner() && !_operators[msg.sender]) {
            revert NotOwnerOrOperator();
        }
    }

    function isOperator(address op) external view returns (bool) {
        return _operators[op];
    }

    function isWhitelisted(address account) external view returns (bool) {
        return _whitelisted[account];
    }

    function isBlacklisted(address account) external view returns (bool) {
        return _blacklisted[account];
    }

    /// @notice Account is allowed if whitelisted and not blacklisted.
    function isAllowed(address account) public view returns (bool) {
        return _whitelisted[account] && !_blacklisted[account];
    }

    // --- Admin: operators ---
    function setOperator(address op, bool allowed) external onlyOwner {
        if (op == address(0)) revert ZeroAddress();
        _operators[op] = allowed;
        emit OperatorSet(op, allowed);
    }

    function setOperators(address[] calldata ops, bool allowed) external onlyOwner {
        uint256 len = ops.length;
        for (uint256 i = 0; i < len; i++) {
            address op = ops[i];
            if (op == address(0)) revert ZeroAddress();
            _operators[op] = allowed;
            emit OperatorSet(op, allowed);
        }
    }

    // --- Admin: whitelist/blacklist ---
    function setWhitelisted(address account, bool allowed) external onlyOwnerOrOperator {
        if (account == address(0)) revert ZeroAddress();
        _whitelisted[account] = allowed;
        emit WhitelistSet(account, allowed);
    }

    function setBlacklisted(address account, bool allowed) external onlyOwnerOrOperator {
        if (account == address(0)) revert ZeroAddress();
        _blacklisted[account] = allowed;
        emit BlacklistSet(account, allowed);
    }

    function setWhitelistedBatch(address[] calldata accounts, bool allowed) external onlyOwnerOrOperator {
        uint256 len = accounts.length;
        for (uint256 i = 0; i < len; i++) {
            address a = accounts[i];
            if (a == address(0)) revert ZeroAddress();
            _whitelisted[a] = allowed;
            emit WhitelistSet(a, allowed);
        }
    }

    function setBlacklistedBatch(address[] calldata accounts, bool allowed) external onlyOwnerOrOperator {
        uint256 len = accounts.length;
        for (uint256 i = 0; i < len; i++) {
            address a = accounts[i];
            if (a == address(0)) revert ZeroAddress();
            _blacklisted[a] = allowed;
            emit BlacklistSet(a, allowed);
        }
    }
}
