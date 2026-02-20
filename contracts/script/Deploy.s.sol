// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Script} from "forge-std/Script.sol";

import {ComplianceRegistry} from "../src/ComplianceRegistry.sol";
import {MockUSDC} from "../src/MockUSDC.sol";
import {WarAssetToken} from "../src/WarAssetToken.sol";
import {MiniatureNFT} from "../src/MiniatureNFT.sol";
import {Marketplace} from "../src/Marketplace.sol";
import {Oracle} from "../src/Oracle.sol";

contract Deploy is Script {
    // Uniswap v3 Base Sepolia addresses
    // - NonfungiblePositionManager: 0x27F971cb582BF9E50F397e4d29a5C7A34f11faA2
    // - SwapRouter02:              0x94cC0AaC535CCDB3C01d6787D6413C739ae12bc4
    address constant UNIV3_NPM_BASE_SEPOLIA =
        0x27F971cb582BF9E50F397e4d29a5C7A34f11faA2;
    address constant UNIV3_ROUTER02_BASE_SEPOLIA =
        0x94cC0AaC535CCDB3C01d6787D6413C739ae12bc4;

    uint32 constant ORACLE_TWAP_WINDOW = 1800; // 30 minutes

    function run() external {
        uint256 pk = vm.envUint("PRIVATE_KEY");
        address deployer = vm.addr(pk);

        vm.startBroadcast(pk);

        ComplianceRegistry registry = new ComplianceRegistry(deployer);
        MockUSDC usdc = new MockUSDC(deployer);
        WarAssetToken wat = new WarAssetToken(deployer, address(registry));
        MiniatureNFT nft = new MiniatureNFT(deployer, address(registry));
        Oracle oracle = new Oracle(
            deployer,
            address(registry),
            ORACLE_TWAP_WINDOW
        );
        Marketplace market = new Marketplace(
            deployer,
            address(registry),
            address(wat),
            address(oracle),
            address(usdc),
            address(nft)
        );

        registry.setOperator(deployer, true);

        registry.setWhitelisted(deployer, true);
        registry.setWhitelisted(address(market), true);

        registry.setWhitelisted(UNIV3_NPM_BASE_SEPOLIA, true);
        registry.setWhitelisted(UNIV3_ROUTER02_BASE_SEPOLIA, true);

        vm.stopBroadcast();

        string memory root = vm.projectRoot();
        string memory path = string.concat(
            root,
            "/deployments/base-sepolia.json"
        );

        string memory obj = "deploy";

        vm.serializeUint(obj, "chain_id", 84532);
        vm.serializeAddress(obj, "deployer", deployer);

        vm.serializeAddress(obj, "compliance_registry", address(registry));
        vm.serializeAddress(obj, "mock_usdc", address(usdc));
        vm.serializeAddress(obj, "wat", address(wat));
        vm.serializeAddress(obj, "miniature_nft", address(nft));
        vm.serializeAddress(obj, "marketplace", address(market));
        vm.serializeAddress(obj, "oracle", address(oracle));

        vm.serializeAddress(
            obj,
            "univ3_nonfungible_position_manager",
            UNIV3_NPM_BASE_SEPOLIA
        );
        string memory out = vm.serializeAddress(
            obj,
            "univ3_swap_router02",
            UNIV3_ROUTER02_BASE_SEPOLIA
        );

        vm.writeJson(out, path);
    }
}
