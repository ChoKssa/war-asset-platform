// SPDX-License-Identifier: MIT
pragma solidity ^0.8.33;

import {Script} from "forge-std/Script.sol";
import {stdJson} from "forge-std/StdJson.sol";
import {console2} from "forge-std/console2.sol";

interface IERC20 {
    function approve(address spender, uint256 amount) external returns (bool);
    function balanceOf(address owner) external view returns (uint256);
}

interface IMockUSDC is IERC20 {
    function mint(address to, uint256 amount) external;
}

interface ISwapRouter02 {
    struct ExactInputSingleParams {
        address tokenIn;
        address tokenOut;
        uint24 fee;
        address recipient;
        uint256 amountIn;
        uint256 amountOutMinimum;
        uint160 sqrtPriceLimitX96;
    }

    function exactInputSingle(
        ExactInputSingleParams calldata params
    ) external payable returns (uint256 amountOut);
}

contract MicroSwap is Script {
    using stdJson for string;

    // default: 10 USDC with 6 decimals
    uint256 constant DEFAULT_USDC_IN = 10 * 1e6;
    uint24 constant FEE = 3000;

    function run() external {
        uint256 pk = vm.envUint("PRIVATE_KEY");
        address deployer = vm.addr(pk);

        string memory root = vm.projectRoot();
        string memory path = string.concat(
            root,
            "/deployments/base-sepolia.json"
        );
        string memory raw = vm.readFile(path);

        address usdc = raw.readAddress(".mock_usdc");
        address wat = raw.readAddress(".wat");
        address router = raw.readAddress(".univ3_swap_router02");

        uint256 amountIn = vm.envOr("USDC_IN", DEFAULT_USDC_IN);

        vm.startBroadcast(pk);

        IMockUSDC(usdc).mint(deployer, amountIn);

        uint256 usdcBefore = IERC20(usdc).balanceOf(deployer);
        uint256 watBefore = IERC20(wat).balanceOf(deployer);

        IERC20(usdc).approve(router, amountIn);

        ISwapRouter02.ExactInputSingleParams memory params = ISwapRouter02
            .ExactInputSingleParams({
                tokenIn: usdc,
                tokenOut: wat,
                fee: FEE,
                recipient: deployer,
                amountIn: amountIn,
                amountOutMinimum: 0, // test only
                sqrtPriceLimitX96: 0 // no limit
            });

        uint256 amountOut = ISwapRouter02(router).exactInputSingle(params);

        uint256 usdcAfter = IERC20(usdc).balanceOf(deployer);
        uint256 watAfter = IERC20(wat).balanceOf(deployer);

        vm.stopBroadcast();

        console2.log("Deployer:", deployer);
        console2.log("USDC:", usdc);
        console2.log("WAT:", wat);
        console2.log("Router:", router);

        console2.log("USDC in (requested):", amountIn);
        console2.log("WAT out:", amountOut);

        console2.log("USDC before:", usdcBefore);
        console2.log("USDC after :", usdcAfter);
        console2.log("WAT before :", watBefore);
        console2.log("WAT after  :", watAfter);
    }
}
