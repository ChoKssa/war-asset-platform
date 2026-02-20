// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Script} from "forge-std/Script.sol";
import {stdJson} from "forge-std/StdJson.sol";

interface IUniswapV3Factory {
    function getPool(
        address tokenA,
        address tokenB,
        uint24 fee
    ) external view returns (address pool);
}

contract WritePoolToDeployments is Script {
    using stdJson for string;

    // Uniswap v3 Base Sepolia factory
    address constant UNIV3_FACTORY_BASE_SEPOLIA =
        0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24;

    uint24 constant FEE = 3000;

    function run() external {
        string memory root = vm.projectRoot();
        string memory path = string.concat(
            root,
            "/deployments/base-sepolia.json"
        );

        string memory raw = vm.readFile(path);

        uint256 chainId = raw.readUint(".chain_id");

        address mockUsdc = raw.readAddress(".mock_usdc");
        address wat = raw.readAddress(".wat");

        address npm = raw.readAddress(".univ3_nonfungible_position_manager");
        address router02 = raw.readAddress(".univ3_swap_router02");

        address pool = _resolvePool(raw, mockUsdc, wat);
        require(pool != address(0), "POOL_NOT_FOUND");

        uint256 lpTokenId = raw.readUintOr(
            ".univ3_lp_position_token_id",
            vm.envOr("UNIV3_LP_TOKEN_ID", uint256(0))
        );

        string memory obj = "deploy";

        vm.serializeUint(obj, "chain_id", chainId);

        vm.serializeAddress(obj, "deployer", raw.readAddress(".deployer"));
        vm.serializeAddress(
            obj,
            "compliance_registry",
            raw.readAddress(".compliance_registry")
        );
        vm.serializeAddress(obj, "mock_usdc", mockUsdc);
        vm.serializeAddress(obj, "wat", wat);
        vm.serializeAddress(
            obj,
            "miniature_nft",
            raw.readAddress(".miniature_nft")
        );
        vm.serializeAddress(
            obj,
            "marketplace",
            raw.readAddress(".marketplace")
        );
        vm.serializeAddress(obj, "oracle", raw.readAddress(".oracle"));

        vm.serializeAddress(obj, "univ3_factory", UNIV3_FACTORY_BASE_SEPOLIA);
        vm.serializeUint(obj, "univ3_fee_wat_usdc", FEE);
        vm.serializeAddress(obj, "univ3_nonfungible_position_manager", npm);
        vm.serializeAddress(obj, "univ3_swap_router02", router02);

        vm.serializeAddress(obj, "univ3_pool_wat_usdc_3000", pool);

        string memory out;
        if (lpTokenId != 0) {
            out = vm.serializeUint(
                obj,
                "univ3_lp_position_token_id",
                lpTokenId
            );
        } else {
            out = vm.serializeAddress(obj, "univ3_pool_wat_usdc_3000", pool);
        }

        vm.writeJson(out, path);
    }

    function _sortTokens(
        address a,
        address b
    ) internal pure returns (address, address) {
        return (a < b) ? (a, b) : (b, a);
    }

    function _resolvePool(
        string memory raw,
        address mockUsdc,
        address wat
    ) internal view returns (address) {
        address existingPool = raw.readAddressOr(
            ".univ3_pool_wat_usdc_3000",
            address(0)
        );

        (address token0, address token1) = _sortTokens(mockUsdc, wat);
        address poolFromFactory = IUniswapV3Factory(UNIV3_FACTORY_BASE_SEPOLIA)
            .getPool(token0, token1, FEE);

        return poolFromFactory != address(0) ? poolFromFactory : existingPool;
    }
}
