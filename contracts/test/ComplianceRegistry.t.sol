// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Test} from "forge-std/Test.sol";
import {ComplianceRegistry} from "../src/ComplianceRegistry.sol";

contract ComplianceRegistryTest is Test {
    ComplianceRegistry registry;

    address owner = address(0xA11CE);
    address operator = address(0xB0B);
    address user1 = address(0x1111);
    address user2 = address(0x2222);

    function setUp() public {
        registry = new ComplianceRegistry(owner);
    }

    function testOwnerCanSetOperator() public {
        vm.prank(owner);
        registry.setOperator(operator, true);
        assertTrue(registry.isOperator(operator));
    }

    function testNonOwnerCannotSetOperator() public {
        vm.prank(user1);
        vm.expectRevert(); // Ownable: caller is not the owner (OZ revert)
        registry.setOperator(operator, true);
    }

    function testOperatorCanWhitelist() public {
        vm.prank(owner);
        registry.setOperator(operator, true);

        vm.prank(operator);
        registry.setWhitelisted(user1, true);

        assertTrue(registry.isWhitelisted(user1));
        assertTrue(registry.isAllowed(user1));
    }

    function testOperatorCanBlacklistOverridesWhitelist() public {
        vm.prank(owner);
        registry.setOperator(operator, true);

        vm.prank(operator);
        registry.setWhitelisted(user1, true);
        assertTrue(registry.isAllowed(user1));

        vm.prank(operator);
        registry.setBlacklisted(user1, true);

        assertTrue(registry.isBlacklisted(user1));
        assertFalse(registry.isAllowed(user1));
    }

    function testNonOwnerOrOperatorCannotWhitelist() public {
        vm.prank(user2);
        vm.expectRevert(ComplianceRegistry.NotOwnerOrOperator.selector);
        registry.setWhitelisted(user1, true);
    }

    function testBatchWhitelist() public {
        address[] memory users = new address[](2);
        users[0] = user1;
        users[1] = user2;

        vm.prank(owner);
        registry.setWhitelistedBatch(users, true);

        assertTrue(registry.isAllowed(user1));
        assertTrue(registry.isAllowed(user2));
    }

    function testZeroAddressReverts() public {
        vm.prank(owner);
        vm.expectRevert(ComplianceRegistry.ZeroAddress.selector);
        registry.setOperator(address(0), true);

        vm.prank(owner);
        vm.expectRevert(ComplianceRegistry.ZeroAddress.selector);
        registry.setWhitelisted(address(0), true);
    }
}
