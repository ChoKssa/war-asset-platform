/** Types alignés sur les réponses du backend (Go/Gin). */

export interface ApiUser {
  id: number;
  email: string;
  first_name: string;
  last_name: string;
  admin: boolean;
}

export interface AuthMeResponse {
  user: ApiUser;
}

export interface OtpRequestPayload {
  email: string;
  first_name?: string;
  last_name?: string;
}

export interface OtpVerifyPayload {
  email: string;
  otp: string;
}

export interface AuthVerifyResponse {
  token: string;
  expires_at: string;
  user: ApiUser;
}

export interface WalletDto {
  id: number;
  chain_id: number;
  address: string;
  verified: boolean;
}

export interface MeWalletsResponse {
  wallets: WalletDto[];
}

export interface CreateChallengePayload {
  chain_id: number;
  address: string;
}

export interface CreateChallengeResponse {
  nonce: string;
  message: string;
  expires_at: string;
}

export interface VerifyWalletPayload {
  chain_id: number;
  address: string;
  nonce: string;
  signature: string;
}

export interface VerifyWalletResponse {
  wallet_id: number;
  chain_id: number;
  address: string;
  verified: boolean;
}

export type TokenizationStatus =
  | 'submitted'
  | 'processing'
  | 'mint_submitted'
  | 'rejected'
  | 'failed';

export interface TokenizationImageDto {
  ID?: number;
  id?: number;
  RequestID?: number;
  request_id?: number;
  SortIndex?: number;
  sort_index?: number;
  Cid: string;
  cid?: string;
}

export interface TokenizationRequestDto {
  ID: number;
  ChainID: number;
  UserID: number;
  UserWalletID: number;
  Name: string;
  Description: string;
  Status: TokenizationStatus;
  TokenizationImages?: TokenizationImageDto[];
  tokenization_images?: TokenizationImageDto[];
  ReviewedAt?: string | null;
  RejectionReason?: string | null;
  IpfsMetadataCid?: string | null;
  TokenURI?: string | null;
  MintTxHash?: string | null;
  TokenID?: string | null;
  MintedAt?: string | null;
  FailureReason?: string | null;
  CreatedAt: string;
  UpdatedAt: string;
  UserWallet?: { Address: string; address?: string };
}

export interface CreateTokenizationPayload {
  chain_id: number;
  address: string;
  name: string;
  description: string;
  image_cids: string[];
}

export interface ReviewTokenizationPayload {
  accept: boolean;
  rejection_reason?: string | null;
}

export interface BlacklistWalletPayload {
  chain_id: number;
  address: string;
}

export interface ChainInfoResponse {
  chain_id: string;
  latest_block: number;
  contracts?: Record<string, string>;
}

export interface MyNFTItemDto {
  chain_id: number;
  contract: string;
  token_id: string;
  owner: string;
}

export interface ApiErrorBody {
  error?: string;
  code?: string;
  message?: string;
}

// --- Marketplace (aligné backend dto + models) ---
export interface TxPayload {
  to: string;
  data: string;
  value?: string;
}

export interface ApprovalStep {
  kind: 'erc20_approve' | 'erc721_setApprovalForAll';
  contract: string;
  spender?: string;
  operator?: string;
  amount?: string;
  tx: TxPayload;
}

export interface CreateListingPayload {
  chain_id: number;
  wallet_address: string;
  token_id: string;
  price_wat: string; // 18 decimals integer string
}

export interface CreateListingResponse {
  approvals: ApprovalStep[];
  create_tx: TxPayload;
}

export interface CancelListingPayload {
  chain_id: number;
  wallet_address: string;
  listing_id: string;
}

export interface CancelListingResponse {
  cancel_tx: TxPayload;
}

export interface BuyListingPayload {
  chain_id: number;
  wallet_address: string;
  listing_id: string;
}

export interface BuyListingResponse {
  approvals: ApprovalStep[];
  buy_tx: TxPayload;
}

/** Listing retourné par l’API (PascalCase comme le modèle Go) */
export interface MarketplaceListingDto {
  ID?: number;
  ChainID: number;
  Marketplace: string;
  ListingID: string;
  Seller: string;
  NFT: string;
  TokenID: string;
  PriceWat: string;
  Active: boolean;
  Buyer?: string | null;
  CreatedBlock: number;
  UpdatedBlock: number;
  CreatedAt: string;
  UpdatedAt: string;
}

export interface MarketplaceListingsResponse {
  listings: MarketplaceListingDto[];
  next_cursor: string | null;
}
