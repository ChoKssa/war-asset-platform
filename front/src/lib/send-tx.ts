/**
 * Envoi de transactions via MetaMask (pour marketplace: approve, create, cancel, buy).
 */

import type { TxPayload } from "./api-types";

declare global {
	interface Window {
		ethereum?: {
			request: (args: {
				method: string;
				params?: unknown[];
			}) => Promise<unknown>;
		};
	}
}

export function hasWalletProvider(): boolean {
	return (
		typeof window !== "undefined" && typeof window.ethereum !== "undefined"
	);
}

function normalizeAddress(address: string): string {
	return address.trim().toLowerCase();
}

function isHex(value: string): boolean {
	return /^0x[0-9a-fA-F]*$/.test(value);
}

function valueToHex(value: string | undefined): string {
	if (!value || value === "0") return "0x0";
	try {
		return "0x" + BigInt(value).toString(16);
	} catch {
		return "0x0";
	}
}

/**
 * Envoie une transaction via MetaMask. Retourne le hash de la tx.
 * fromAddress doit être le compte actif (ex. premier wallet vérifié).
 */
export async function sendTransaction(
	tx: TxPayload,
	fromAddress: string,
): Promise<string> {
	if (!hasWalletProvider()) {
		throw new Error("MetaMask (ou wallet compatible) requis.");
	}

	if (!tx?.to || !isHex(tx.to)) {
		throw new Error(
			"Transaction invalide: destination manquante ou mal formée.",
		);
	}
	if (!tx?.data || !isHex(tx.data)) {
		throw new Error("Transaction invalide: data manquante ou mal formée.");
	}

	const accounts = (await window.ethereum!.request({
		method: "eth_requestAccounts",
	})) as string[];
	const activeAddress = accounts?.[0];
	if (!activeAddress) {
		throw new Error("Aucun compte MetaMask actif.");
	}

	if (normalizeAddress(activeAddress) !== normalizeAddress(fromAddress)) {
		throw new Error(
			`Le compte MetaMask actif (${activeAddress}) ne correspond pas au wallet vendeur (${fromAddress}).`,
		);
	}

	try {
		const hash = await window.ethereum!.request({
			method: "eth_sendTransaction",
			params: [
				{
					from: activeAddress,
					to: tx.to,
					data: tx.data,
					value: valueToHex(tx.value),
				},
			],
		});
		return hash as string;
	} catch (e) {
		const err = e as {
			message?: string;
			data?: { message?: string };
		};
		throw new Error(
			err?.data?.message || err?.message || "Erreur wallet inattendue.",
		);
	}
}

/**
 * Demande à MetaMask de passer sur la chaîne chainId (ex. 84532 pour Base Sepolia).
 */
export async function switchChain(chainId: number): Promise<void> {
	if (!hasWalletProvider()) return;
	const hexChainId = "0x" + chainId.toString(16);
	try {
		await window.ethereum!.request({
			method: "wallet_switchEthereumChain",
			params: [{ chainId: hexChainId }],
		});
	} catch (e) {
		const err = e as { code?: number };
		if (err.code === 4902) {
			throw new Error(
				`Ajoutez la chaîne (chainId ${chainId}) dans MetaMask.`,
			);
		}
		throw e;
	}
}
