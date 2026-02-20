// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {ERC721} from "openzeppelin-contracts/contracts/token/ERC721/ERC721.sol";
import {Ownable} from "openzeppelin-contracts/contracts/access/Ownable.sol";

interface IComplianceRegistry {
    function isAllowed(address account) external view returns (bool);
    function isOperator(address op) external view returns (bool);
}

/// @title MiniatureNFT
/// @notice ERC-721 token representing a physical miniature.
///         Enforces compliance checks (whitelist + not blacklisted) on transfers and mint.
///         Stores tokenURI on-chain.
contract MiniatureNFT is ERC721, Ownable {
    error ZeroAddress();
    error NotOwnerOrRegistryOperator();
    error ComplianceViolation(address account);
    error TokenDoesNotExist(uint256 tokenId);

    IComplianceRegistry public immutable REGISTRY;

    uint256 public nextTokenId = 1;

    // tokenId => tokenURI
    mapping(uint256 => string) private _tokenUrIs;

    constructor(address initialOwner, address complianceRegistry)
        ERC721("Miniature NFT", "MINI")
        Ownable(initialOwner)
    {
        if (complianceRegistry == address(0)) revert ZeroAddress();
        REGISTRY = IComplianceRegistry(complianceRegistry);
    }

    /// @notice Mint a new NFT to a whitelisted/allowed address with a given tokenURI.
    /// @dev Callable by token owner OR a registry operator.
    function mint(address to, string calldata uri) external returns (uint256 tokenId) {
        if (to == address(0)) revert ZeroAddress();
        if (msg.sender != owner() && !REGISTRY.isOperator(msg.sender)) {
            revert NotOwnerOrRegistryOperator();
        }

        // compliance for mint target
        if (!REGISTRY.isAllowed(to)) revert ComplianceViolation(to);

        tokenId = nextTokenId++;
        _safeMint(to, tokenId);
        _tokenUrIs[tokenId] = uri;
    }

    /// @notice Admin update tokenURI for a given tokenId.
    /// @dev Restricted to owner/operator. Token must exist.
    function setTokenURI(uint256 tokenId, string calldata uri) external {
        if (msg.sender != owner() && !REGISTRY.isOperator(msg.sender)) {
            revert NotOwnerOrRegistryOperator();
        }
        if (!_exists(tokenId)) revert TokenDoesNotExist(tokenId);
        _tokenUrIs[tokenId] = uri;
    }

    function tokenURI(uint256 tokenId) public view override returns (string memory) {
        if (!_exists(tokenId)) revert TokenDoesNotExist(tokenId);
        return _tokenUrIs[tokenId];
    }

    // --- Compliance enforcement ---

    /// @dev OZ ERC721 uses _update for mint/transfer/burn in recent versions.
    function _update(address to, uint256 tokenId, address auth) internal override returns (address from) {
        // Determine "from" by calling super first? In OZ v5, _update returns previous owner (from).
        from = super._update(to, tokenId, auth);

        // from == address(0) means mint (already checked in mint)
        // to == address(0) means burn; we enforce from allowed
        if (from == address(0)) {
            // mint already checked; optionally enforce again:
            if (!REGISTRY.isAllowed(to)) revert ComplianceViolation(to);
        } else if (to == address(0)) {
            if (!REGISTRY.isAllowed(from)) revert ComplianceViolation(from);
        } else {
            if (!REGISTRY.isAllowed(from)) revert ComplianceViolation(from);
            if (!REGISTRY.isAllowed(to)) revert ComplianceViolation(to);
        }
    }

    // --- Internal helpers ---
    function _exists(uint256 tokenId) internal view returns (bool) {
        return _ownerOf(tokenId) != address(0);
    }
}
