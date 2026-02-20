/**
 * Client API pour le backend War-Asset.
 * Base URL: VITE_API_URL (voir .env)
 */

import type {
  ApiErrorBody,
  AuthMeResponse,
  AuthVerifyResponse,
  BlacklistWalletPayload,
  BuyListingPayload,
  BuyListingResponse,
  CancelListingPayload,
  CancelListingResponse,
  ChainInfoResponse,
  CreateChallengePayload,
  CreateChallengeResponse,
  CreateListingPayload,
  CreateListingResponse,
  CreateTokenizationPayload,
  MarketplaceListingDto,
  MarketplaceListingsResponse,
  MeWalletsResponse,
  MyNFTItemDto,
  OtpRequestPayload,
  OtpVerifyPayload,
  ReviewTokenizationPayload,
  TokenizationRequestDto,
  VerifyWalletPayload,
  VerifyWalletResponse,
} from './api-types';

const TOKEN_KEY = 'warasset_jwt';

function getBaseUrl(): string {
  const env = (typeof import.meta !== 'undefined' && (import.meta as unknown as { env?: Record<string, string> }).env) || {};
  const url = env.VITE_API_URL || '';
  if (!url) return '';
  return url.replace(/\/$/, '');
}

export function getStoredToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setStoredToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token);
}

export function removeStoredToken(): void {
  localStorage.removeItem(TOKEN_KEY);
}

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public body?: ApiErrorBody
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

async function request<T>(
  method: string,
  path: string,
  options?: {
    body?: unknown;
    token?: string | null;
    formData?: FormData;
  }
): Promise<T> {
  const base = getBaseUrl();
  let p = path.startsWith('/') ? path : `/${path}`;
  // Éviter double préfixe /api si la base se termine déjà par /api
  if (base.replace(/\/$/, '').endsWith('/api') && p.startsWith('/api/')) {
    p = p.slice(4) || '/';
  }
  const url = path.startsWith('http') ? path : `${base.replace(/\/$/, '')}${p.startsWith('/') ? '' : '/'}${p}`;

  const headers: Record<string, string> = {};
  if (options?.token) {
    headers['Authorization'] = `Bearer ${options.token}`;
  }
  if (!options?.formData) {
    headers['Content-Type'] = 'application/json';
  }

  const init: RequestInit = {
    method,
    headers,
  };

  if (options?.formData) {
    init.body = options.formData;
    delete (headers as Record<string, unknown>)['Content-Type'];
  } else if (options?.body !== undefined) {
    init.body = JSON.stringify(options.body);
  }

  const res = await fetch(url, init);
  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      // ignore
    }
  }

  if (!res.ok) {
    const errBody = (data as ApiErrorBody) || {};
    throw new ApiError(
      errBody.message || errBody.error || `HTTP ${res.status}`,
      res.status,
      errBody
    );
  }

  return data as T;
}

function token(): string | null {
  return getStoredToken();
}

// --- Auth ---
export const auth = {
  otpRequest(body: OtpRequestPayload) {
    return request<{ ok: boolean }>('POST', '/api/auth/otp/request', { body });
  },
  otpVerify(body: OtpVerifyPayload) {
    return request<AuthVerifyResponse>('POST', '/api/auth/otp/verify', { body });
  },
};

// --- Me (JWT) ---
export const me = {
  get() {
    return request<AuthMeResponse>('GET', '/api/me/', { token: token() });
  },
  async upload(files: File[]) {
    const formData = new FormData();
    files.forEach((f) => formData.append('files', f));
    const base = getBaseUrl();
    const url = `${base}/api/me/upload`;
    const t = token();
    const headers: Record<string, string> = t ? { Authorization: `Bearer ${t}` } : {};
    const res = await fetch(url, {
      method: 'POST',
      headers,
      body: formData,
    });
    const text = await res.text();
    let data: unknown = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        /* ignore */
      }
    }
    if (!res.ok) {
      const errBody = (data as ApiErrorBody) || {};
      throw new ApiError(
        errBody.message || errBody.error || `HTTP ${res.status}`,
        res.status,
        errBody
      );
    }
    return data as { cids: string[] };
  },
  wallets: {
    list() {
      return request<MeWalletsResponse>('GET', '/api/me/wallets', { token: token() });
    },
    challenge(body: CreateChallengePayload) {
      return request<CreateChallengeResponse>('POST', '/api/me/wallets/challenge', {
        body,
        token: token(),
      });
    },
    verify(body: VerifyWalletPayload) {
      return request<VerifyWalletResponse>('POST', '/api/me/wallets/verify', {
        body,
        token: token(),
      });
    },
    delete(walletId: number) {
      return request<void>('DELETE', `/api/me/wallets/${walletId}`, { token: token() });
    },
  },
  marketplace: {
    listings(params: { chain_id: number; status?: string; limit?: number; cursor?: string; sort?: string }) {
      const q = new URLSearchParams();
      q.set('chain_id', String(params.chain_id));
      if (params.status) q.set('status', params.status);
      if (params.limit != null) q.set('limit', String(params.limit));
      if (params.cursor) q.set('cursor', params.cursor);
      if (params.sort) q.set('sort', params.sort);
      return request<MarketplaceListingsResponse>(
        'GET',
        `/api/me/marketplace/listings?${q.toString()}`,
        { token: token() }
      );
    },
  },
};

// --- Chain ---
export const chain = {
  get() {
    return request<ChainInfoResponse>('GET', '/api/chain');
  },
  debug() {
    return request<Record<string, unknown>>('GET', '/api/debug/chain');
  },
};

// --- Tokenization (JWT) ---
export const tokenization = {
  create(body: CreateTokenizationPayload) {
    return request<{ id: number; status: string }>('POST', '/api/tokenization/', {
      body,
      token: token(),
    });
  },
  list(params?: { limit?: number; offset?: number }) {
    const q = new URLSearchParams();
    if (params?.limit != null) q.set('limit', String(params.limit));
    if (params?.offset != null) q.set('offset', String(params.offset));
    const query = q.toString();
    return request<TokenizationRequestDto[]>(
      'GET',
      `/api/tokenization/${query ? `?${query}` : ''}`,
      { token: token() }
    );
  },
  get(id: number) {
    return request<TokenizationRequestDto>('GET', `/api/tokenization/${id}`, {
      token: token(),
    });
  },
};

// --- Marketplace (JWT) ---
export const marketplace = {
  createListing(body: CreateListingPayload) {
    return request<CreateListingResponse>('POST', '/api/marketplace/listing', {
      body,
      token: token(),
    });
  },
  cancelListing(body: CancelListingPayload) {
    return request<CancelListingResponse>('DELETE', '/api/marketplace/listing', {
      body,
      token: token(),
    });
  },
  getListings(params: {
    chain_id: number;
    status?: string;
    limit?: number;
    cursor?: string;
    sort?: string;
  }) {
    const q = new URLSearchParams();
    q.set('chain_id', String(params.chain_id));
    if (params.status) q.set('status', params.status);
    if (params.limit != null) q.set('limit', String(params.limit));
    if (params.cursor) q.set('cursor', params.cursor);
    if (params.sort) q.set('sort', params.sort ?? 'created_desc');
    return request<MarketplaceListingsResponse>(
      'GET',
      `/api/marketplace/listing?${q.toString()}`,
      { token: token() }
    );
  },
  getListing(chainId: number, listingId: string) {
    return request<MarketplaceListingDto>(
      'GET',
      `/api/marketplace/listing/${encodeURIComponent(listingId)}?chain_id=${chainId}`,
      { token: token() }
    );
  },
  buyListing(body: BuyListingPayload) {
    return request<BuyListingResponse>('POST', '/api/marketplace/listing/buy', {
      body,
      token: token(),
    });
  },
};

// --- NFTs (JWT) ---
export const nfts = {
  list(chainId: number) {
    return request<MyNFTItemDto[]>(
      'GET',
      `/api/nfts/?chain_id=${encodeURIComponent(chainId)}`,
      { token: token() }
    );
  },
  get(chainId: number, contract: string, tokenId: string) {
    const params = new URLSearchParams({
      chain_id: String(chainId),
      contract,
      token_id: tokenId,
    });
    return request<MyNFTItemDto>(
      'GET',
      `/api/nfts/0?${params.toString()}`,
      { token: token() }
    );
  },
  /** Récupère le token_uri pour charger les métadonnées (image, nom, description). */
  metadata(chainId: number, contract: string, tokenId: string) {
    const params = new URLSearchParams({
      chain_id: String(chainId),
      contract,
      token_id: tokenId,
    });
    return request<{ token_uri: string }>(
      'GET',
      `/api/nfts/metadata?${params.toString()}`,
      { token: token() }
    );
  },
};

// --- Admin (JWT + admin) ---
export const admin = {
  tokenizations: {
    list(params?: { chain_id?: number; status?: string; limit?: number; offset?: number }) {
      const q = new URLSearchParams();
      if (params?.chain_id != null) q.set('chain_id', String(params.chain_id));
      if (params?.status) q.set('status', params.status);
      if (params?.limit != null) q.set('limit', String(params.limit));
      if (params?.offset != null) q.set('offset', String(params.offset));
      const query = q.toString();
      return request<TokenizationRequestDto[]>(
        'GET',
        `/api/admin/tokenizations${query ? `?${query}` : ''}`,
        { token: token() }
      );
    },
    get(id: number) {
      return request<TokenizationRequestDto>(
        'GET',
        `/api/admin/tokenizations/${id}`,
        { token: token() }
      );
    },
    review(id: number, body: ReviewTokenizationPayload) {
      return request<{ ok: boolean; status?: string }>(
        'POST',
        `/api/admin/tokenizations/${id}/review`,
        { body, token: token() }
      );
    },
  },
  wallets: {
    blacklist(body: BlacklistWalletPayload) {
      return request<void>('POST', '/api/admin/wallets/blacklist', {
        body,
        token: token(),
      });
    },
  },
};

// --- Health ---
export const health = {
  check() {
    return request<{ ok: boolean }>('GET', '/health');
  },
  ready() {
    return request<{ ready: boolean }>('GET', '/ready');
  },
};
