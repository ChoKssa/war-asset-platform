# Detailed Documentation — Contracts & Scripts

## 1) Overview

The project implements an on-chain ecosystem built around:

- **Compliance** (`ComplianceRegistry`): whitelist/blacklist + operators.
- **Assets**:
  - `WarAssetToken` (ERC-20, symbol `WAT`, 18 decimals, compliance-enforced),
  - `MiniatureNFT` (ERC-721, compliance-enforced, on-chain `tokenURI` storage),
  - `MockUSDC` (test ERC-20, 6 decimals).
- **Pricing** (`Oracle`): Uniswap V3 TWAP to price WAT/USDC.
- **Market** (`Marketplace`): fixed-price NFT sales paid in WAT, with NFT escrow.
- **Foundry automation** (`script/*.s.sol`): deployment, Uniswap V3 pool creation, liquidity seeding, oracle setup, and test swap.

Target chain: **Base Sepolia (chainId 84532)**.

---

## 2) Contract architecture

### 2.1 `ComplianceRegistry.sol`

**Role**
- On-chain source of truth for compliance.
- Determines whether an address is allowed via:
  - `_whitelisted[address] == true`
  - `_blacklisted[address] == false`

**Storage**
- `_operators`: delegated managers set by the owner.
- `_whitelisted`: allowed addresses.
- `_blacklisted`: blocked addresses.

**Permissions**
- `owner`:
  - `setOperator`, `setOperators`
  - can also manage whitelist/blacklist
- `owner` **or** `operator`:
  - `setWhitelisted`, `setBlacklisted`
  - batch variants as well

**Key methods**
- `isAllowed(account)`: `whitelisted && !blacklisted`
- `isOperator`, `isWhitelisted`, `isBlacklisted`

**Custom errors**
- `NotOwnerOrOperator`
- `ZeroAddress`

**Events**
- `OperatorSet`
- `WhitelistSet`
- `BlacklistSet`

---

### 2.2 `WarAssetToken.sol` (ERC-20)

**Role**
- Utility token `WAT` with compliance enforcement on **mint / transfer / burn**.

**Deployment parameters**
- `initialOwner`
- `complianceRegistry` (immutable)

**Permissions**
- `mint(to, amount)`: `owner` or registry operator.
- `burn(from, amount)`: `owner` only.

**Compliance rules (inside `_update`)**
- Mint (`from == address(0)`): `to` must be `isAllowed`.
- Burn (`to == address(0)`): `from` must be `isAllowed`.
- Transfer: both `from` and `to` must be `isAllowed`.

**Custom errors**
- `ZeroAddress`
- `NotOwnerOrRegistryOperator`
- `ComplianceViolation(account)`

---

### 2.3 `MiniatureNFT.sol` (ERC-721)

**Role**
- NFT representing a physical miniature.
- Minting + transfers are compliance-gated.
- Per-token URI storage via internal mapping.

**Deployment parameters**
- `initialOwner`
- `complianceRegistry` (immutable)

**Data**
- `nextTokenId` starts at `1`.
- `_tokenUrIs[tokenId]`.

**Permissions**
- `mint(to, uri)`: `owner` or registry operator.
- `setTokenURI(tokenId, uri)`: `owner` or registry operator.

**Compliance rules (inside `_update`)**
- Mint: `to` must be allowed.
- Burn: `from` must be allowed.
- Transfer: both `from` and `to` must be allowed.

**Custom errors**
- `ZeroAddress`
- `NotOwnerOrRegistryOperator`
- `ComplianceViolation(account)`
- `TokenDoesNotExist(tokenId)`

---

### 2.4 `MockUSDC.sol` (test ERC-20)

**Role**
- Mock USDC for tests and scripts (6 decimals).

**Behavior**
- `decimals()` returns `6`.
- `mint(to, amount)` is restricted to `owner`.

**Custom error**
- `ZeroAddress`

---

### 2.5 `Oracle.sol` (Uniswap V3 TWAP)

**Role**
- Computes TWAP quotes from a Uniswap V3 pool.
- Convenience function: price of `1 WAT` in USDC (`E6`).

**Dependencies**
- `IUniswapV3Pool`
- `OracleLibrary` (Uniswap V3)

**State**
- `pool` (IUniswapV3Pool)
- `twapWindow` in seconds (e.g. `1800`)
- `token0`, `token1` (cached)
- `REGISTRY` immutable for operator ACL

**Permissions**
- `owner` or registry operator:
  - `setPool`
  - `setTwapWindow`
  - `increaseObservationCardinalityNext`

**Key functions**
- `quoteExactInput(tokenIn, amountIn)`: quote into the pool’s opposite token.
- `watPriceUsdcE6(wat, usdc)`: quote `1e18` WAT into USDC (6 decimals).

**Custom errors**
- `ZeroAddress`
- `NotOwnerOrRegistryOperator`
- `PoolNotSet`
- `InvalidTwapWindow`
- `PoolTokenMismatch`

**Operational note**
- TWAP requires an active pool with enough observations.

---

### 2.6 `Marketplace.sol`

**Role**
- Fixed-price marketplace for `MiniatureNFT`, paid in `WAT`.
- **Escrow model**: the contract holds the NFT while listed.

**Dependencies**
- `REGISTRY` (compliance)
- `WAT` (ERC-20)
- `ORACLE` (WAT/USDC pricing)
- `USDC` (reference quote token address)
- `MINIATURE_NFT` (ERC-721)

**`Listing` structure**
- `seller`
- `tokenId`
- `priceWat` (18 decimals)
- `active`

**Governance parameters**
- `minListingValueUsdcE6` (`0` means disabled)

**Main flows**
1. `createListing(tokenId, priceWat)`
   - checks `priceWat > 0`
   - if `minListingValueUsdcE6 != 0`, computes value through oracle
   - compliance checks on seller + marketplace
   - verifies NFT ownership + approval
   - transfers NFT into escrow (marketplace)
   - creates active listing

2. `cancelListing(listingId)`
   - seller only
   - listing must be active
   - compliance checks on seller + marketplace
   - deactivates listing
   - returns NFT to seller

3. `buy(listingId)`
   - listing must be active
   - compliance checks on buyer + seller + marketplace
   - deactivates listing
   - `WAT.transferFrom(buyer -> seller)`
   - transfers escrowed NFT to buyer

4. `setMinListingValueUsdcE6(min)`
   - `onlyOwner`

5. `listingValueUsdcE6(listingId)`
   - oracle-based valuation helper

**Custom errors**
- `ZeroAddress`, `PriceZero`, `NotAllowed`, `NotTokenOwner`, `NotSeller`
- `ListingNotActive`, `TransferFailed`, `NotApproved`, `InvalidListing`
- `ListingBelowMinValue(valueUsdcE6, minUsdcE6)`

---

## 3) Global invariants and business rules

- A blacklisted address is always disallowed, even if whitelisted.
- WAT/NFT transfers fail if sender/receiver are not compliant.
- The marketplace itself must be whitelisted to receive/transfer escrowed NFTs.
- Minimum listing value is expressed in USDC (6 decimals), while payments stay in WAT.
- WAT/USDC pricing depends on TWAP quality (pool health + liquidity + window size).

---

## 4) Foundry scripts (`script/`)

### 4.1 `Deploy.s.sol`

**Purpose**
- Deploys all core contracts.
- Initializes minimum compliance permissions.
- Writes `deployments/base-sepolia.json`.

**Deployment order**
1. `ComplianceRegistry`
2. `MockUSDC`
3. `WarAssetToken`
4. `MiniatureNFT`
5. `Oracle` (TWAP window = 1800)
6. `Marketplace`

**Immediate post-deploy steps**
- `registry.setOperator(deployer, true)`
- whitelist: `deployer`, `marketplace`, `Uniswap NPM`, `SwapRouter02`

**JSON output**
- contract addresses + Uniswap infra addresses in use.

---

### 4.2 `PoolInitAndSeed.s.sol`

**Purpose**
- Mints initial WAT/USDC liquidity.
- Creates/initializes the Uniswap V3 pool.
- Mints LP position via `NonfungiblePositionManager`.
- Writes pool + LP token id into `deployments/base-sepolia.json`.

**Inputs (env)**
- `PRIVATE_KEY`
- `WAT_ADDRESS`
- `USDC_ADDRESS`
- `REGISTRY_ADDRESS`

**Seeding assumptions in script**
- `watAmount = 100_000e18`
- `usdcAmount = 1_000e6`
- fee tier `3000`
- very wide tick range (`-887220` to `887220`)

**Compliance actions**
- Whitelists the pool if needed.

---

### 4.3 `WritePoolToDeployments.s.sol`

**Purpose**
- Resolves the WAT/USDC pool address (factory first, existing JSON fallback).
- Rewrites/normalizes `deployments/base-sepolia.json`.
- Preserves and re-injects existing fields.

**Use case**
- Synchronize JSON after manual or partial operations.

---

### 4.4 `PostDeploySetup.s.sol`

**Purpose**
- Reads `mock_usdc`, `wat`, `oracle` from JSON.
- Retrieves pool from Uniswap factory (`getPool`).
- Configures `oracle.setPool(pool)` if needed.
- Writes `univ3_pool_wat_usdc_3000` and `oracle_pool` into JSON.

---

### 4.5 `MicroSwap.s.sol`

**Purpose**
- Executes a test USDC -> WAT swap using `SwapRouter02.exactInputSingle`.

**Inputs**
- from JSON: `mock_usdc`, `wat`, `univ3_swap_router02`
- optional env: `USDC_IN` (default `10e6`)

**Notes**
- `amountOutMinimum = 0` (acceptable for tests, not recommended for production).

---

## 5) Shell orchestration

### `run-tests-and-scripts.sh`

Pipeline:
1. `forge test -vv`
2. `Deploy`
3. `PoolInitAndSeed`
4. `WritePoolToDeployments`
5. `PostDeploySetup`
6. `MicroSwap` (optional if `RUN_MICRO_SWAP=1`)

Prerequisites enforced by the script:
- commands `forge`, `jq`
- env vars `RPC_URL`, `PRIVATE_KEY`

Variables exported automatically from `deployments/base-sepolia.json`:
- `WAT_ADDRESS`
- `USDC_ADDRESS`
- `REGISTRY_ADDRESS`

---

## 6) Useful environment variables

Minimum required for main scripts:
- `RPC_URL`
- `PRIVATE_KEY`

Optional depending on script:
- `RUN_MICRO_SWAP` (`1` to enable)
- `USDC_IN`
- `UNIV3_LP_TOKEN_ID` (fallback in `WritePoolToDeployments`)

---

## 7) External dependencies

- OpenZeppelin Contracts (Ownable, ERC20, ERC721, ReentrancyGuard)
- Uniswap V3 Core/Periphery (pool interfaces, oracle library, router, NPM)
- Foundry (`forge-std` Script/Test + `stdJson`)

---

## 8) Current test coverage

Available tests:
- `ComplianceRegistry.t.sol`
- `WarAssetToken.t.sol`
- `MiniatureNFT.t.sol`
- `MockUSDC.t.sol`
- `Marketplace.t.sol`

Main covered scenarios:
- owner/operator ACL
- compliance on mint/transfer/burn
- blacklist priority over whitelist
- escrow listing / buy / cancel
- required NFT approvals
- minimum listing value enforcement (contract logic)

---

## 9) Useful commands

Build:
```bash
forge build
```

Tests:
```bash
forge test -vv
```

Full pipeline:
```bash
RPC_URL=... PRIVATE_KEY=... ./run-tests-and-scripts.sh
```

Run a single script (Deploy example):
```bash
forge script script/Deploy.s.sol:Deploy --rpc-url "$RPC_URL" --broadcast
```
