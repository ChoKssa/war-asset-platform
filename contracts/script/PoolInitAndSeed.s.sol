// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Script} from "forge-std/Script.sol";

interface IERC20 {
    function approve(address spender, uint256 amount) external returns (bool);
}

interface IWarAssetToken {
    function mint(address to, uint256 amount) external;
}

interface IMockUSDC {
    function mint(address to, uint256 amount) external;
}

interface IUniswapV3Factory {
    function getPool(
        address tokenA,
        address tokenB,
        uint24 fee
    ) external view returns (address pool);
}

interface IComplianceRegistry {
    function isAllowed(address account) external view returns (bool);
    function setWhitelisted(address account, bool allowed) external;
}

interface INonfungiblePositionManager {
    struct MintParams {
        address token0;
        address token1;
        uint24 fee;
        int24 tickLower;
        int24 tickUpper;
        uint256 amount0Desired;
        uint256 amount1Desired;
        uint256 amount0Min;
        uint256 amount1Min;
        address recipient;
        uint256 deadline;
    }

    function createAndInitializePoolIfNecessary(
        address token0,
        address token1,
        uint24 fee,
        uint160 sqrtPriceX96
    ) external returns (address pool);

    function mint(
        MintParams calldata params
    )
        external
        payable
        returns (
            uint256 tokenId,
            uint128 liquidity,
            uint256 amount0,
            uint256 amount1
        );
}

contract PoolInitAndSeed is Script {
    // Uniswap v3 Base Sepolia (official docs)
    address constant UNIV3_FACTORY_BASE_SEPOLIA =
        0x4752ba5DBc23f44D87826276BF6Fd6b1C372aD24;
    address constant UNIV3_NPM_BASE_SEPOLIA =
        0x27F971cb582BF9E50F397e4d29a5C7A34f11faA2;

    uint24 constant FEE = 3000; // 0.3%

    // Tick spacing for fee=3000 is 60 on Uniswap v3.
    // Use widest possible bounds (must be multiples of tickSpacing).
    int24 constant TICK_LOWER = -887220;
    int24 constant TICK_UPPER = 887220;

    function run() external {
        uint256 pk = vm.envUint("PRIVATE_KEY");
        address deployer = vm.addr(pk);

        address wat = vm.envAddress("WAT_ADDRESS");
        address usdc = vm.envAddress("USDC_ADDRESS");
        address registry = vm.envAddress("REGISTRY_ADDRESS");

        uint256 watAmount = 100_000 * 1e18;
        uint256 usdcAmount = 1_000 * 1e6;

        vm.startBroadcast(pk);

        IWarAssetToken(wat).mint(deployer, watAmount);
        IMockUSDC(usdc).mint(deployer, usdcAmount);

        (
            address token0,
            address token1,
            uint256 amount0Desired,
            uint256 amount1Desired,
            uint160 sqrtPriceX96
        ) = _computePoolParams(wat, usdc, watAmount, usdcAmount);

        IERC20(token0).approve(UNIV3_NPM_BASE_SEPOLIA, amount0Desired);
        IERC20(token1).approve(UNIV3_NPM_BASE_SEPOLIA, amount1Desired);

        address pool = INonfungiblePositionManager(UNIV3_NPM_BASE_SEPOLIA)
            .createAndInitializePoolIfNecessary(
                token0,
                token1,
                FEE,
                sqrtPriceX96
            );

        if (!IComplianceRegistry(registry).isAllowed(pool)) {
            IComplianceRegistry(registry).setWhitelisted(pool, true);
        }

        INonfungiblePositionManager.MintParams
            memory mp = INonfungiblePositionManager.MintParams({
                token0: token0,
                token1: token1,
                fee: FEE,
                tickLower: TICK_LOWER,
                tickUpper: TICK_UPPER,
                amount0Desired: amount0Desired,
                amount1Desired: amount1Desired,
                amount0Min: 0,
                amount1Min: 0,
                recipient: deployer,
                deadline: block.timestamp + 30 minutes
            });

        (uint256 lpTokenId, , , ) = INonfungiblePositionManager(
            UNIV3_NPM_BASE_SEPOLIA
        ).mint(mp);

        address factoryPool = IUniswapV3Factory(UNIV3_FACTORY_BASE_SEPOLIA)
            .getPool(token0, token1, FEE);
        require(factoryPool == pool && pool != address(0), "POOL_NOT_CREATED");

        string memory root = vm.projectRoot();
        string memory path = string.concat(
            root,
            "/deployments/base-sepolia.json"
        );
        vm.writeJson(
            vm.toString(lpTokenId),
            path,
            ".univ3_lp_position_token_id"
        );
        vm.writeJson(_jsonAddress(pool), path, ".univ3_pool_wat_usdc_3000");

        vm.stopBroadcast();
    }

    function _jsonAddress(address a) internal pure returns (string memory) {
        return string.concat('"', vm.toString(a), '"');
    }

    /// @dev Builds:
    /// - token0/token1 order
    /// - amount0/amount1 aligned to token order
    /// - sqrtPriceX96 for initial price = 1 WAT = 0.01 USDC
    function _computePoolParams(
        address wat,
        address usdc,
        uint256 watAmount,
        uint256 usdcAmount
    )
        internal
        pure
        returns (
            address token0,
            address token1,
            uint256 amount0Desired,
            uint256 amount1Desired,
            uint160 sqrtPriceX96
        )
    {
        if (wat < usdc) {
            token0 = wat;
            token1 = usdc;
            amount0Desired = watAmount;
            amount1Desired = usdcAmount;

            // price = 10_000 / 1e18
            sqrtPriceX96 = _sqrtPriceX96(10_000, 1e18);
        } else {
            token0 = usdc;
            token1 = wat;
            amount0Desired = usdcAmount;
            amount1Desired = watAmount;

            // price = 100e18 / 1e6  (because 1 USDC = 100 WAT)
            sqrtPriceX96 = _sqrtPriceX96(100 * 1e18, 1e6);
        }
    }

    /// @dev Returns sqrt(price) * 2^96 where price = numerator/denominator.
    function _sqrtPriceX96(
        uint256 numerator,
        uint256 denominator
    ) internal pure returns (uint160) {
        // priceX192 = (numerator << 192) / denominator
        uint256 priceX192 = (numerator << 192) / denominator;
        uint256 sqrtX96 = _sqrt(priceX192); // result is Q96
        require(sqrtX96 <= type(uint160).max, "SQRT_OVERFLOW");
        return uint160(sqrtX96);
    }

    /// @dev Integer sqrt (Babylonian method)
    function _sqrt(uint256 x) internal pure returns (uint256 y) {
        if (x == 0) return 0;
        uint256 z = (x + 1) / 2;
        y = x;
        while (z < y) {
            y = z;
            z = (x / z + z) / 2;
        }
    }
}
