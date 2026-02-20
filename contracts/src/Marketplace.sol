// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Ownable} from "openzeppelin-contracts/contracts/access/Ownable.sol";
import {
    ReentrancyGuard
} from "openzeppelin-contracts/contracts/utils/ReentrancyGuard.sol";
import {IERC20} from "openzeppelin-contracts/contracts/token/ERC20/IERC20.sol";
import {
    IERC721
} from "openzeppelin-contracts/contracts/token/ERC721/IERC721.sol";
import {
    IERC721Receiver
} from "openzeppelin-contracts/contracts/token/ERC721/IERC721Receiver.sol";

interface IComplianceRegistry {
    function isAllowed(address account) external view returns (bool);
}

interface IOracle {
    /// @notice Returns the TWAP price of 1 WAT (1e18) in USDC units (6 decimals).
    /// @dev Must be manipulation-resistant (Uniswap v3 TWAP under the hood).
    function watPriceUsdcE6(
        address wat,
        address usdc
    ) external view returns (uint256);
}

/// @title Marketplace
/// @notice Fixed-price marketplace for NFTs paid in WAT (ERC20).
///         Uses escrow: NFT is transferred to the marketplace on listing.
contract Marketplace is Ownable, ReentrancyGuard, IERC721Receiver {
    // --- Errors ---
    error ZeroAddress();
    error PriceZero();
    error NotAllowed(address account);
    error NotTokenOwner();
    error NotSeller();
    error ListingNotActive();
    error TransferFailed();
    error NotApproved();
    error InvalidListing();
    error ListingBelowMinValue(uint256 valueUsdcE6, uint256 minUsdcE6);

    // --- Types ---
    struct Listing {
        address seller;
        uint256 tokenId;
        uint256 priceWat; // 18 decimals
        bool active;
    }

    // --- Storage ---
    IComplianceRegistry public immutable REGISTRY;
    IERC20 public immutable WAT;
    IOracle public immutable ORACLE;
    address public immutable USDC;
    IERC721 public immutable MINIATURE_NFT;

    // Minimum listing value expressed in USDC (6 decimals). 0 disables the check.
    uint256 public minListingValueUsdcE6;

    uint256 public nextListingId = 1;
    mapping(uint256 => Listing) public listings;

    // --- Events ---
    event ListingCreated(
        uint256 indexed listingId,
        address indexed seller,
        address indexed nft,
        uint256 tokenId,
        uint256 priceWat
    );
    event ListingCancelled(uint256 indexed listingId);
    event Sale(uint256 indexed listingId, address indexed buyer);
    event MinListingValueUpdated(uint256 minListingValueUsdcE6);

    constructor(
        address initialOwner,
        address complianceRegistry,
        address wat,
        address oracle,
        address usdc,
        address miniatureNft
    ) Ownable(initialOwner) {
        if (
            complianceRegistry == address(0) ||
            wat == address(0) ||
            oracle == address(0) ||
            usdc == address(0) ||
            miniatureNft == address(0)
        ) {
            revert ZeroAddress();
        }
        REGISTRY = IComplianceRegistry(complianceRegistry);
        WAT = IERC20(wat);
        ORACLE = IOracle(oracle);
        USDC = usdc;
        MINIATURE_NFT = IERC721(miniatureNft);
    }

    // --- Core methods ---

    function createListing(
        uint256 tokenId,
        uint256 priceWat
    ) external nonReentrant returns (uint256 listingId) {
        if (priceWat == 0) revert PriceZero();

        // oracle-backed minimum listing value guard.
        // Converts the listing price in WAT (18d) to a USDC value (6d) using a TWAP oracle.
        if (minListingValueUsdcE6 != 0) {
            uint256 usdcPerWatE6 = ORACLE.watPriceUsdcE6(address(WAT), USDC);
            // valueUsdcE6 = priceWat * usdcPerWatE6 / 1e18
            uint256 valueUsdcE6 = (priceWat * usdcPerWatE6) / 1e18;
            if (valueUsdcE6 < minListingValueUsdcE6) {
                revert ListingBelowMinValue(valueUsdcE6, minListingValueUsdcE6);
            }
        }

        // Compliance checks
        _requireAllowed(msg.sender);
        _requireAllowed(address(this)); // escrow transfer requires marketplace to be allowed

        // Ownership check
        if (MINIATURE_NFT.ownerOf(tokenId) != msg.sender)
            revert NotTokenOwner();

        // Approval check (otherwise transferFrom reverts with unclear reason)
        if (
            !MINIATURE_NFT.isApprovedForAll(msg.sender, address(this)) &&
            MINIATURE_NFT.getApproved(tokenId) != address(this)
        ) {
            revert NotApproved();
        }

        // Transfer NFT into escrow
        MINIATURE_NFT.safeTransferFrom(msg.sender, address(this), tokenId);

        listingId = nextListingId++;
        listings[listingId] = Listing({
            seller: msg.sender,
            tokenId: tokenId,
            priceWat: priceWat,
            active: true
        });

        emit ListingCreated(
            listingId,
            msg.sender,
            address(MINIATURE_NFT),
            tokenId,
            priceWat
        );
    }

    function cancelListing(uint256 listingId) external nonReentrant {
        Listing storage l = listings[listingId];
        if (l.seller == address(0)) revert InvalidListing();
        if (!l.active) revert ListingNotActive();
        if (msg.sender != l.seller) revert NotSeller();

        _requireAllowed(msg.sender);
        _requireAllowed(address(this)); // marketplace is the current holder

        l.active = false;

        // Return escrowed NFT to seller
        MINIATURE_NFT.safeTransferFrom(address(this), l.seller, l.tokenId);

        emit ListingCancelled(listingId);
    }

    function buy(uint256 listingId) external nonReentrant {
        Listing storage l = listings[listingId];
        if (l.seller == address(0)) revert InvalidListing();
        if (!l.active) revert ListingNotActive();

        _requireAllowed(msg.sender);
        _requireAllowed(l.seller);
        _requireAllowed(address(this));

        l.active = false;

        // Pay seller in WAT
        bool ok = WAT.transferFrom(msg.sender, l.seller, l.priceWat);
        if (!ok) revert TransferFailed();

        // Transfer NFT to buyer
        MINIATURE_NFT.safeTransferFrom(address(this), msg.sender, l.tokenId);

        emit Sale(listingId, msg.sender);
    }

    /// @notice Sets a minimum listing value in USDC (6 decimals). Set to 0 to disable.
    function setMinListingValueUsdcE6(
        uint256 minValueUsdcE6
    ) external onlyOwner {
        minListingValueUsdcE6 = minValueUsdcE6;
        emit MinListingValueUpdated(minValueUsdcE6);
    }

    /// @notice Returns the oracle-implied USDC value (6 decimals) of a listing price.
    /// @dev Reverts if the listing does not exist.
    function listingValueUsdcE6(
        uint256 listingId
    ) external view returns (uint256) {
        Listing storage l = listings[listingId];
        if (l.seller == address(0)) revert InvalidListing();
        uint256 usdcPerWatE6 = ORACLE.watPriceUsdcE6(address(WAT), USDC);
        return (l.priceWat * usdcPerWatE6) / 1e18;
    }

    // --- Compliance helpers ---
    function _requireAllowed(address a) internal view {
        if (!REGISTRY.isAllowed(a)) revert NotAllowed(a);
    }

    // --- IERC721Receiver ---
    function onERC721Received(
        address,
        address,
        uint256,
        bytes calldata
    ) external pure override returns (bytes4) {
        return IERC721Receiver.onERC721Received.selector;
    }
}
