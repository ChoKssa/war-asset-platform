// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Test} from "forge-std/Test.sol";

import {ComplianceRegistry} from "../src/ComplianceRegistry.sol";
import {WarAssetToken} from "../src/WarAssetToken.sol";

contract WarAssetTokenTest is Test {
    ComplianceRegistry registry;
    WarAssetToken wat;

    address owner = address(0xA11CE);
    address operator = address(0xB0B);
    address alice = address(0x1111);
    address bob = address(0x2222);
    address mallory = address(0x3333);

    function setUp() public {
        registry = new ComplianceRegistry(owner);

        // owner sets operator
        vm.prank(owner);
        registry.setOperator(operator, true);

        // whitelist alice + bob
        vm.prank(owner);
        registry.setWhitelisted(alice, true);
        vm.prank(owner);
        registry.setWhitelisted(bob, true);

        // deploy WAT
        wat = new WarAssetToken(owner, address(registry));
    }

    function testMintByOwnerToWhitelistedWorks() public {
        vm.prank(owner);
        wat.mint(alice, 100e18);
        assertEq(wat.balanceOf(alice), 100e18);
    }

    function testMintByRegistryOperatorToWhitelistedWorks() public {
        vm.prank(operator);
        wat.mint(alice, 50e18);
        assertEq(wat.balanceOf(alice), 50e18);
    }

    function testMintToNonWhitelistedReverts() public {
        vm.prank(owner);
        vm.expectRevert(abi.encodeWithSelector(WarAssetToken.ComplianceViolation.selector, mallory));
        wat.mint(mallory, 1e18);
    }

    function testNonOwnerNonOperatorCannotMint() public {
        vm.prank(alice);
        vm.expectRevert(WarAssetToken.NotOwnerOrRegistryOperator.selector);
        wat.mint(alice, 1e18);
    }

    function testTransferRequiresBothAllowed() public {
        vm.prank(owner);
        wat.mint(alice, 10e18);

        // mallory is not whitelisted => transfer should revert
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(WarAssetToken.ComplianceViolation.selector, mallory));
        assertFalse(wat.transfer(mallory, 1e18));

        // bob is whitelisted => should succeed
        vm.prank(alice);
        assertTrue(wat.transfer(bob, 2e18));
        assertEq(wat.balanceOf(bob), 2e18);
    }

    function testBlacklistOverridesWhitelist() public {
        // mint to alice
        vm.prank(owner);
        wat.mint(alice, 10e18);

        // alice gets blacklisted
        vm.prank(owner);
        registry.setBlacklisted(alice, true);

        // alice cannot transfer anymore
        vm.prank(alice);
        vm.expectRevert(abi.encodeWithSelector(WarAssetToken.ComplianceViolation.selector, alice));
        assertFalse(wat.transfer(bob, 1e18));
    }

    function testBurnRequiresFromAllowed() public {
        vm.prank(owner);
        wat.mint(alice, 10e18);

        // if alice becomes blacklisted, burn should revert (by owner) because from is not allowed
        vm.prank(owner);
        registry.setBlacklisted(alice, true);

        vm.prank(owner);
        vm.expectRevert(abi.encodeWithSelector(WarAssetToken.ComplianceViolation.selector, alice));
        wat.burn(alice, 1e18);
    }
}
