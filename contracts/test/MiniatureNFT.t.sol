// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {Test} from "forge-std/Test.sol";

import {ComplianceRegistry} from "../src/ComplianceRegistry.sol";
import {MiniatureNFT} from "../src/MiniatureNFT.sol";

contract MiniatureNFTTest is Test {
    ComplianceRegistry registry;
    MiniatureNFT nft;

    address owner = address(0xA11CE);
    address operator = address(0xB0B);
    address alice = address(0x1111);
    address bob = address(0x2222);
    address mallory = address(0x3333);

    function setUp() public {
        registry = new ComplianceRegistry(owner);

        vm.prank(owner);
        registry.setOperator(operator, true);

        vm.prank(owner);
        registry.setWhitelisted(alice, true);
        vm.prank(owner);
        registry.setWhitelisted(bob, true);

        nft = new MiniatureNFT(owner, address(registry));
    }

    function testMintByOwnerToWhitelistedStoresURI() public {
        string memory uri = "ipfs://bafy.../metadata.json";

        vm.prank(owner);
        uint256 tokenId = nft.mint(alice, uri);

        assertEq(nft.ownerOf(tokenId), alice);
        assertEq(nft.tokenURI(tokenId), uri);
    }

    function testMintByOperatorToWhitelistedWorks() public {
        vm.prank(operator);
        uint256 tokenId = nft.mint(alice, "ipfs://cid");
        assertEq(nft.ownerOf(tokenId), alice);
    }

    function testMintToNonWhitelistedReverts() public {
        vm.prank(owner);
        vm.expectRevert(abi.encodeWithSelector(MiniatureNFT.ComplianceViolation.selector, mallory));
        nft.mint(mallory, "ipfs://cid");
    }

    function testNonOwnerNonOperatorCannotMint() public {
        vm.prank(alice);
        vm.expectRevert(MiniatureNFT.NotOwnerOrRegistryOperator.selector);
        nft.mint(alice, "ipfs://cid");
    }

    function testTransferRequiresBothAllowed() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(alice, "ipfs://cid");

        // transfer to non-whitelisted => revert
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(MiniatureNFT.ComplianceViolation.selector, mallory));
        nft.safeTransferFrom(alice, mallory, tokenId);

        // transfer to whitelisted => ok
        vm.prank(alice);
        nft.safeTransferFrom(alice, bob, tokenId);
        assertEq(nft.ownerOf(tokenId), bob);
    }

    function testBlacklistOverridesWhitelist() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(alice, "ipfs://cid");

        vm.prank(owner);
        registry.setBlacklisted(alice, true);

        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(MiniatureNFT.ComplianceViolation.selector, alice));
        nft.safeTransferFrom(alice, bob, tokenId);
    }

    function testSetTokenURIAccessControl() public {
        vm.prank(owner);
        uint256 tokenId = nft.mint(alice, "ipfs://old");

        // non-owner/operator cannot update
        vm.prank(alice);
        vm.expectRevert(MiniatureNFT.NotOwnerOrRegistryOperator.selector);
        nft.setTokenURI(tokenId, "ipfs://new");

        // operator can update
        vm.prank(operator);
        nft.setTokenURI(tokenId, "ipfs://new");
        assertEq(nft.tokenURI(tokenId), "ipfs://new");
    }

    function testTokenURINonexistentReverts() public {
        vm.expectRevert(abi.encodeWithSelector(MiniatureNFT.TokenDoesNotExist.selector, 999));
        nft.tokenURI(999);
    }
}
