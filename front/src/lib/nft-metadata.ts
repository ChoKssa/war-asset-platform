const IPFS_GATEWAY = 'https://gateway.pinata.cloud/ipfs/';

/**
 * Convertit une URL IPFS en URL HTTP (gateway public) pour fetch et affichage.
 * Gère ipfs://, /ipfs/CID, ipfs/CID et CID seul (Qm... ou bafy...).
 */
export function ipfsToHttp(url: string | undefined): string {
  if (!url || typeof url !== 'string') return '';
  const t = url.trim();
  if (t.startsWith('ipfs://')) return IPFS_GATEWAY + t.slice(7).replace(/^\/+/, '');
  if (t.startsWith('ipfs/')) return IPFS_GATEWAY + t.slice(5).replace(/^\/+/, '');
  if (t.startsWith('/ipfs/')) return IPFS_GATEWAY + t.slice(6).replace(/^\/+/, '');
  if (/^Qm[1-9A-HJ-NP-Za-km-z]{44}$/.test(t) || /^bafy[a-z0-9]+/.test(t)) return IPFS_GATEWAY + t;
  return t;
}

export interface NFTMetadataJson {
  name?: string;
  description?: string;
  image?: string;
  /** Format backend (tokenization) : tableau avec gateway_url ou ipfs_cid */
  images?: Array<{ gateway_url?: string; ipfs_cid?: string }>;
}

/**
 * Récupère le JSON de métadonnées depuis token_uri (IPFS ou HTTP).
 */
function resolveImageUrl(image: string | undefined, metadataBaseUrl: string): string | undefined {
  if (!image || typeof image !== 'string') return undefined;
  const t = image.trim();
  if (t.startsWith('http://') || t.startsWith('https://')) return t;
  const resolved = ipfsToHttp(t);
  if (resolved !== t) return resolved;
  try {
    const base = new URL(metadataBaseUrl);
    return new URL(t, base.origin + base.pathname.replace(/\/[^/]*$/, '/')).href;
  } catch {
    return ipfsToHttp(t) || undefined;
  }
}

function pickImageUrl(data: NFTMetadataJson, metadataBaseUrl: string): string | undefined {
  if (data?.image) {
    const resolved = resolveImageUrl(data.image, metadataBaseUrl);
    if (resolved) return resolved;
  }
  const arr = data?.images;
  if (Array.isArray(arr) && arr.length > 0) {
    const first = arr[0];
    if (first?.gateway_url) return first.gateway_url;
    if (first?.ipfs_cid) return ipfsToHttp(first.ipfs_cid);
  }
  return undefined;
}

export async function fetchNFTMetadata(tokenUri: string): Promise<NFTMetadataJson> {
  const url = ipfsToHttp(tokenUri);
  if (!url) return {};
  const res = await fetch(url);
  if (!res.ok) return {};
  const data = (await res.json()) as NFTMetadataJson;
  const baseForImage = url;
  return {
    name: data?.name,
    description: data?.description,
    image: pickImageUrl(data, baseForImage),
  };
}
