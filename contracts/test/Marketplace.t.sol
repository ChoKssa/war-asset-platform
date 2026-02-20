// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Test} from "forge-std/Test.sol";

import {ComplianceRegistry} from "../src/ComplianceRegistry.sol";
import {WarAssetToken} from "../src/WarAssetToken.sol";
import {MiniatureNFT} from "../src/MiniatureNFT.sol";
import {Marketplace} from "../src/Marketplace.sol";

interface IOracle {
    function watPriceUsdcE6(
        address wat,
        address usdc
    ) external view returns (uint256);
}

contract MockOracle is IOracle {
    uint256 public priceE6;

    constructor(uint256 initialPriceE6) {
        priceE6 = initialPriceE6;
    }

    function setPriceE6(uint256 newPriceE6) external {
        priceE6 = newPriceE6;
    }

    function watPriceUsdcE6(address, address) external view returns (uint256) {
        return priceE6;
    }
}

contract MarketplaceTest is Test {
    ComplianceRegistry registry;
    WarAssetToken wat;
    MiniatureNFT nft;
    Marketplace market;
    MockOracle oracle;
    address usdc;

    address owner = address(0xA11CE);
    address operator = address(0xB0B);

    address seller = address(0x1111);
    address buyer = address(0x2222);
    address other = address(0x3333);

    function setUp() public {
        registry = new ComplianceRegistry(owner);

        vm.prank(owner);
        registry.setOperator(operator, true);

        // whitelist users
        vm.prank(owner);
        registry.setWhitelisted(seller, true);
        vm.prank(owner);
        registry.setWhitelisted(buyer, true);

        wat = new WarAssetToken(owner, address(registry));
        nft = new MiniatureNFT(owner, address(registry));

        // Oracle is required by the Marketplace constructor. Use a simple mock.
        // Price unit: USDC with 6 decimals per 1 WAT (1e18).
        oracle = new MockOracle(2_000_000); // $2.000000 per WAT
        usdc = address(0x01); // any non-zero address is fine for these tests

        market = new Marketplace(
            owner,
            address(registry),
            address(wat),
            address(oracle),
            usdc,
            address(nft)
        );

        // IMPORTANT: whitelist marketplace contract itself
        vm.prank(owner);
        registry.setWhitelisted(address(market), true);
    }

    function testCreateListingEscrowsNFT() public {
        // mint NFT to seller
        vm.prank(owner);
        uint256 tokenId = nft.mint(seller, "ipfs://cid");

        // approve marketplace
        vm.prank(seller);
        nft.approve(address(market), tokenId);

        vm.prank(seller);
        uint256 listingId = market.createListing(tokenId, 10e18);

        // NFT is escrowed
        assertEq(nft.ownerOf(tokenId), address(market));

        // listing stored
        (address lSeller, uint256 lTokenId, uint256 price, bool active) = market
            .listings(listingId);
        assertEq(lSeller, seller);
        assertEq(lTokenId, tokenId);
        assertEq(price, 10e18);
        assertTrue(active);
    }

    function testBuyPaysSellerAndTransfersNFT() public {
        // mint NFT to seller
        vm.prank(owner);
        uint256 tokenId = nft.mint(seller, "ipfs://cid");

        // approve + list
        vm.prank(seller);
        nft.approve(address(market), tokenId);
        vm.prank(seller);
        uint256 listingId = market.createListing(tokenId, 10e18);

        // mint WAT to buyer (buyer must be whitelisted)
        vm.prank(owner);
        wat.mint(buyer, 100e18);

        // approve marketplace to spend buyer WAT
        vm.prank(buyer);
        wat.approve(address(market), 10e18);

        uint256 sellerBefore = wat.balanceOf(seller);
        uint256 buyerBefore = wat.balanceOf(buyer);

        vm.prank(buyer);
        market.buy(listingId);

        // NFT moved to buyer
        assertEq(nft.ownerOf(tokenId), buyer);

        // balances updated
        assertEq(wat.balanceOf(seller), sellerBefore + 10e18);
        assertEq(wat.balanceOf(buyer), buyerBefore - 10e18);

        // listing inactive
        (, , , bool active) = market.listings(listingId);
        assertFalse(active);
    }

    function testCancelReturnsNFT() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(seller, "ipfs://cid");

        vm.prank(seller);
        nft.approve(address(market), tokenId);

        vm.prank(seller);
        uint256 listingId = market.createListing(tokenId, 10e18);

        assertEq(nft.ownerOf(tokenId), address(market));

        vm.prank(seller);
        market.cancelListing(listingId);

        assertEq(nft.ownerOf(tokenId), seller);

        (, , , bool active) = market.listings(listingId);
        assertFalse(active);
    }

    function testOnlySellerCanCancel() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(seller, "ipfs://cid");

        vm.prank(seller);
        nft.approve(address(market), tokenId);

        vm.prank(seller);
        uint256 listingId = market.createListing(tokenId, 10e18);

        vm.prank(other);
        vm.expectRevert(Marketplace.NotSeller.selector);
        market.cancelListing(listingId);
    }

    function testCannotListIfNotApproved() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(seller, "ipfs://cid");

        vm.prank(seller);
        vm.expectRevert(Marketplace.NotApproved.selector);
        market.createListing(tokenId, 10e18);
    }

    function testCannotBuyInactiveListing() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(seller, "ipfs://cid");

        vm.prank(seller);
        nft.approve(address(market), tokenId);

        vm.prank(seller);
        uint256 listingId = market.createListing(tokenId, 10e18);

        vm.prank(seller);
        market.cancelListing(listingId);

        vm.prank(buyer);
        vm.expectRevert(Marketplace.ListingNotActive.selector);
        market.buy(listingId);
    }
}
