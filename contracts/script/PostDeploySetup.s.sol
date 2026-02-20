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

interface IOracle {
    function pool() external view returns (address);
    function setPool(address pool_) external;
}

contract PostDeploySetup is Script {
    using stdJson for string;

    // Uniswap v3 Base Sepolia factory
    address constant UNIV3_FACTORY_BASE_SEPOLIA =
        0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24;

    uint24 constant FEE = 3000;

    function run() external {
        uint256 pk = vm.envUint("PRIVATE_KEY");

        string memory root = vm.projectRoot();
        string memory path = string.concat(
            root,
            "/deployments/base-sepolia.json"
        );
        string memory raw = vm.readFile(path);

        address oracle = raw.readAddress(".oracle");
        address usdc = raw.readAddress(".mock_usdc");
        address wat = raw.readAddress(".wat");

        (address token0, address token1) = _sortTokens(usdc, wat);
        address pool = IUniswapV3Factory(UNIV3_FACTORY_BASE_SEPOLIA).getPool(
            token0,
            token1,
            FEE
        );
        require(pool != address(0), "POOL_NOT_FOUND");

        vm.startBroadcast(pk);
        if (IOracle(oracle).pool() != pool) {
            IOracle(oracle).setPool(pool);
        }
        vm.stopBroadcast();

        vm.writeJson(_jsonAddress(pool), path, ".univ3_pool_wat_usdc_3000");
        vm.writeJson(_jsonAddress(pool), path, ".oracle_pool");
    }

    function _sortTokens(
        address a,
        address b
    ) internal pure returns (address, address) {
        return (a < b) ? (a, b) : (b, a);
    }

    function _jsonAddress(address a) internal pure returns (string memory) {
        return string.concat('"', vm.toString(a), '"');
    }
}
