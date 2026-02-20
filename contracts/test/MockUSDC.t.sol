// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Test} from "forge-std/Test.sol";
import {MockUSDC} from "../src/MockUSDC.sol";

contract MockUSDCTest is Test {
    MockUSDC usdc;

    address owner = address(0xA11CE);
    address user = address(0xB0B);

    function setUp() public {
        usdc = new MockUSDC(owner);
    }

    function testDecimalsIsSix() public view {
        assertEq(usdc.decimals(), 6);
    }

    function testOwnerCanMint() public {
        vm.prank(owner);
        usdc.mint(user, 123_456); // 0.123456 USDC

        assertEq(usdc.balanceOf(user), 123_456);
        assertEq(usdc.totalSupply(), 123_456);
    }

    function testNonOwnerCannotMint() public {
        vm.prank(user);
        vm.expectRevert(); // Ownable revert
        usdc.mint(user, 1);
    }

    function testMintZeroAddressReverts() public {
        vm.prank(owner);
        vm.expectRevert(MockUSDC.ZeroAddress.selector);
        usdc.mint(address(0), 1);
    }
}
