// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Ownable} from "openzeppelin-contracts/contracts/access/Ownable.sol";

// Uniswap V3
import {IUniswapV3Pool} from "./uniswap/IUniswapV3Pool.sol";
import {OracleLibrary} from "./uniswap/OracleLibrary.sol";

interface IComplianceRegistry {
    function isOperator(address op) external view returns (bool);
}

/// @title Oracle (Uniswap V3 TWAP)
/// @notice Computes on-chain TWAP quotes from a Uniswap V3 pool.
///         Typical usage: get WAT price in USDC using a WAT/USDC pool.
contract Oracle is Ownable {
    error ZeroAddress();
    error NotOwnerOrRegistryOperator();
    error PoolNotSet();
    error InvalidTwapWindow();
    error PoolTokenMismatch();

    IComplianceRegistry public immutable REGISTRY;

    /// @notice Uniswap V3 pool used as price source.
    IUniswapV3Pool public pool;

    /// @notice TWAP window in seconds (e.g. 300, 900, 1800).
    uint32 public twapWindow;

    /// @notice Cached token addresses for sanity checks / helpers.
    address public token0;
    address public token1;

    event PoolSet(address indexed pool, address token0, address token1);
    event TwapWindowSet(uint32 seconds_);
    event ObservationCardinalityIncreased(uint16 cardinalityNext);

    modifier onlyOwnerOrOperator() {
        if (msg.sender != owner() && !REGISTRY.isOperator(msg.sender)) {
            revert NotOwnerOrRegistryOperator();
        }
        _;
    }

    constructor(address initialOwner, address complianceRegistry, uint32 initialTwapWindow) Ownable(initialOwner) {
        if (complianceRegistry == address(0)) revert ZeroAddress();
        if (initialTwapWindow == 0) revert InvalidTwapWindow();
        REGISTRY = IComplianceRegistry(complianceRegistry);
        twapWindow = initialTwapWindow;
        emit TwapWindowSet(initialTwapWindow);
    }

    /// @notice Set the Uniswap V3 pool used for TWAP quotes.
    /// @dev Callable by owner or registry operator.
    function setPool(address pool_) external onlyOwnerOrOperator {
        if (pool_ == address(0)) revert ZeroAddress();

        IUniswapV3Pool p = IUniswapV3Pool(pool_);
        // Will revert if not a contract / wrong interface in many cases (staticcall fails)
        address t0 = p.token0();
        address t1 = p.token1();

        pool = p;
        token0 = t0;
        token1 = t1;

        emit PoolSet(pool_, t0, t1);
    }

    /// @notice Update TWAP window length.
    function setTwapWindow(uint32 seconds_) external onlyOwnerOrOperator {
        if (seconds_ == 0) revert InvalidTwapWindow();
        twapWindow = seconds_;
        emit TwapWindowSet(seconds_);
    }

    /// @notice Ensure the pool has enough observations for the TWAP window.
    /// @dev Needs to be called on the pool itself; only increases, never decreases.
    function increaseObservationCardinalityNext(uint16 cardinalityNext) external onlyOwnerOrOperator {
        if (address(pool) == address(0)) revert PoolNotSet();
        pool.increaseObservationCardinalityNext(cardinalityNext);
        emit ObservationCardinalityIncreased(cardinalityNext);
    }

    /// @notice Quote `amountIn` of `tokenIn` into the opposite token in this pool,
    ///         using Uniswap V3 TWAP over `twapWindow`.
    /// @dev Returns amountOut in the tokenOut's native decimals (no normalization).
    function quoteExactInput(address tokenIn, uint128 amountIn) public view returns (uint256 amountOut) {
        IUniswapV3Pool p = pool;
        if (address(p) == address(0)) revert PoolNotSet();

        // Sanity: tokenIn must be one of pool tokens
        if (tokenIn != token0 && tokenIn != token1) revert PoolTokenMismatch();

        address tokenOut = (tokenIn == token0) ? token1 : token0;

        // OracleLibrary.consult() returns arithmetic mean tick over the period
        (int24 meanTick,) = OracleLibrary.consult(address(p), twapWindow);

        // Convert tick -> quote
        amountOut = OracleLibrary.getQuoteAtTick(meanTick, amountIn, tokenIn, tokenOut);
    }

    /// @notice Price of 1 WAT (1e18 units) in USDC (E6), if pool is USDC/WAT.
    /// @dev WAT has 18 decimals and USDC has 6 decimals.
    function watPriceUsdcE6(address wat, address usdc) external view returns (uint256 usdcAmountE6) {
        // Quote exact input: 1 WAT -> USDC
        // amountIn = 1e18
        usdcAmountE6 = quoteExactInput(wat, uint128(1e18));

        // Optional strict check that the pool actually is (usdc, wat) or (wat, usdc)
        // Comment out if you want a more generic oracle.
        if (!((token0 == usdc && token1 == wat) || (token0 == wat && token1 == usdc))) {
            revert PoolTokenMismatch();
        }
    }

    /// @notice Convenience: return pool fee (if you need it off-chain).
    function poolFee() external view returns (uint24) {
        if (address(pool) == address(0)) revert PoolNotSet();
        return pool.fee();
    }
}
