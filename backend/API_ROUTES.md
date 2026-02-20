# API Routes Documentation

This document lists all routes exposed by the backend API.

## Base URL

- API prefix: `/api`
- System routes (outside `/api`): `/health`, `/ready`

## Authentication and authorization

- `Public`: accessible without JWT
- `JWT`: requires a valid JWT token
- `Admin`: requires a valid JWT token + admin role

## System routes

| Method | Path | Access | Description |
|---|---|---|---|
| GET | `/health` | Public | Checks that the API is responding. |
| GET | `/ready` | Public | Checks dependency readiness (e.g. DB). |

## API routes

### Chain

| Method | Path | Access | Description |
|---|---|---|---|
| GET | `/api/debug/chain` | Public | Blockchain-related debug endpoint. |
| GET | `/api/chain` | Public | Blockchain-related info endpoint. |


### Auth

| Method | Path | Access | Description |
|---|---|---|---|
| POST | `/api/auth/otp/request` | Public | Requests OTP delivery. |
| POST | `/api/auth/otp/verify` | Public | Verifies OTP and completes authentication. |

### User (`/api/me`)

| Method | Path | Access | Description |
|---|---|---|---|
| GET | `/api/me/` | JWT | Returns the current user profile information. |
| GET | `/api/me/wallets` | JWT | Lists wallets for the current user. |
| POST | `/api/me/wallets/challenge` | JWT | Creates a wallet verification challenge. |
| POST | `/api/me/wallets/verify` | JWT | Verifies a wallet with challenge/signature. |
| DELETE | `/api/me/wallets/:wallet_id` | JWT | Deletes a wallet linked to the current user. |
| GET | `/api/me/marketplace/listings` | JWT | Lists marketplace listings created by the current user. |
| POST | `/api/me/upload` | JWT | Uploads image files (multipart `files`); returns `{ "cids": string[] }` (IPFS). |

### Tokenization (`/api/tokenization`)

| Method | Path | Access | Description |
|---|---|---|---|
| POST | `/api/tokenization/` | JWT | Creates a tokenization request. |
| GET | `/api/tokenization/` | JWT | Lists tokenization requests for the current user. |
| GET | `/api/tokenization/:id` | JWT | Retrieves a tokenization request by ID. |

### NFTs (`/api/nfts`)

| Method | Path | Access | Description |
|---|---|---|---|
| GET | `/api/nfts/` | JWT | Lists NFTs for the current user. |
| GET | `/api/nfts/:id` | JWT | Retrieves NFT details by ID. |

### Marketplace (`/api/marketplace`)

| Method | Path | Access | Description |
|---|---|---|---|
| POST | `/api/marketplace/listing` | JWT | Creates a marketplace listing. |
| DELETE | `/api/marketplace/listing` | JWT | Cancels a marketplace listing. |
| GET | `/api/marketplace/listing` | JWT | Lists marketplace listings. |
| GET | `/api/marketplace/listing/:listing_id` | JWT | Retrieves marketplace listing details by ID. |
| POST | `/api/marketplace/listing/buy` | JWT | Buys a marketplace listing. |

### Admin (`/api/admin`)

| Method | Path | Access | Description |
|---|---|---|---|
| GET | `/api/admin/tokenizations` | Admin | Lists all tokenization requests (admin view). |
| GET | `/api/admin/tokenizations/:id` | Admin | Gets a single tokenization request by ID. |
| POST | `/api/admin/tokenizations/:id/review` | Admin | Approves/rejects a tokenization request. |
| POST | `/api/admin/wallets/blacklist` | Admin | Adds a wallet adress to blacklist. |

## Notes

- Protected routes use JWT middleware.
- Admin routes use an additional role-check middleware.
- The server also responds to `OPTIONS` (CORS) for HTTP routes.
