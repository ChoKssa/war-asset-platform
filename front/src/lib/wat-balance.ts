/**
 * Lecture du solde WAT on-chain (ERC20 balanceOf) via viem.
 * Nécessite VITE_CHAIN_RPC_URL dans .env (même chaîne que le backend).
 */

import { createPublicClient, http, type Address } from 'viem';

const ERC20_BALANCE_OF_ABI = [
  {
    inputs: [{ name: 'account', type: 'address' }],
    name: 'balanceOf',
    outputs: [{ name: '', type: 'uint256' }],
    stateMutability: 'view',
    type: 'function',
  },
] as const;

const WAT_DECIMALS = 18;

function getRpcUrl(): string | null {
  try {
    const env = (import.meta as unknown as { env?: Record<string, string> }).env;
    const url = (env && typeof env === 'object')
      ? String((env as Record<string, string>)['VITE_CHAIN_RPC_URL'] ?? '')
      : '';
    return url.trim() || null;
  } catch {
    return null;
  }
}

/**
 * Récupère le solde WAT (wei, 18 décimales) pour une adresse.
 * Retourne 0n si RPC non configuré ou en cas d’erreur.
 */
export async function fetchWatBalanceWei(
  chainId: number,
  watContractAddress: string,
  userAddress: string
): Promise<bigint> {
  const rpcUrl = getRpcUrl();
  if (!rpcUrl) return 0n;

  const client = createPublicClient({
    chain: {
      id: chainId,
      name: 'Chain',
      nativeCurrency: { name: 'ETH', decimals: 18, symbol: 'ETH' },
      rpcUrls: { default: { http: [rpcUrl] } },
    },
    transport: http(rpcUrl),
  });

  try {
    const balance = await client.readContract({
      address: watContractAddress as Address,
      abi: ERC20_BALANCE_OF_ABI,
      functionName: 'balanceOf',
      args: [userAddress as Address],
    });
    return typeof balance === 'bigint' ? balance : BigInt(balance);
  } catch {
    return 0n;
  }
}

/**
 * Convertit un solde en wei (18 décimales) en nombre pour affichage (troncature des décimales).
 */
export function formatWatWeiToNumber(wei: bigint): number {
  const divisor = BigInt(10 ** WAT_DECIMALS);
  const whole = wei / divisor;
  const frac = wei % divisor;
  const fracNum = Number(frac) / Number(divisor);
  return Number(whole) + fracNum;
}

/**
 * Formate un prix WAT (chaîne en wei, 18 décimales) pour l'affichage (ex. "10" ou "10.5").
 */
export function formatWatPrice(priceWatWei: string): string {
  try {
    const wei = BigInt(priceWatWei);
    const n = formatWatWeiToNumber(wei);
    if (n >= 1e9) return n.toLocaleString('fr-FR', { maximumFractionDigits: 0 });
    if (n >= 1) return n.toLocaleString('fr-FR', { minimumFractionDigits: 0, maximumFractionDigits: 4 });
    if (n > 0) return n.toLocaleString('fr-FR', { minimumFractionDigits: 1, maximumFractionDigits: 6 });
    return '0';
  } catch {
    return priceWatWei;
  }
}

/**
 * Récupère le solde WAT formaté (nombre) pour l’affichage.
 */
export async function fetchWatBalanceFormatted(
  chainId: number,
  watContractAddress: string,
  userAddress: string
): Promise<number> {
  const wei = await fetchWatBalanceWei(chainId, watContractAddress, userAddress);
  return formatWatWeiToNumber(wei);
}
