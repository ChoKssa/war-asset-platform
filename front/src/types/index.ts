export type RarityLevel = 'common' | 'uncommon' | 'rare' | 'epic' | 'legendary';

export type FigurineCondition = 'mint' | 'near-mint' | 'excellent' | 'good' | 'fair';

export type AssetStatus = 'owned' | 'listed' | 'sold' | 'in-transit' | 'verification';

export interface Figurine {
  id: string;
  tokenId?: string;
  name: string;
  faction: string;
  rarity: RarityLevel;
  condition: FigurineCondition;
  price: number;
  imageUrl: string;
  description: string;
  status: AssetStatus;
  ownerAddress?: string;
  mintDate?: string;
  transactionHistory?: Transaction[];
}

export interface Transaction {
  id: string;
  type: 'mint' | 'sale' | 'transfer' | 'listing' | 'delisting';
  from?: string;
  to?: string;
  price?: number;
  timestamp: string;
  txHash: string;
}

export interface User {
  address: string;
  balance: number;
  ownedFigurines: Figurine[];
  listedFigurines: Figurine[];
}

export type DepositStatus = 'pending' | 'in-transit' | 'verification' | 'verified' | 'rejected' | 'minted';

export interface Deposit {
  id: string;
  userId: string;
  walletAddress: string;
  status: DepositStatus;
  figurineName: string;
  description: string;
  rarity: RarityLevel;
  condition: FigurineCondition;
  images: string[];
  shippingAddress: string;
  returnAddress?: string;
  createdAt: string;
  receivedAt?: string;
  verifiedAt?: string;
  verifiedBy?: string;
  rejectionReason?: string;
  tokenId?: string;
  txHash?: string;
}
