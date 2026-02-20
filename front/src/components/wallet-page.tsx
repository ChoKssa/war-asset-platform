import React, { useEffect, useState, useCallback } from "react";
import { Button } from "./ui/button";
import { Card } from "./ui/card";
import { Input } from "./ui/input";
import { Label } from "./ui/label";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "./ui/dialog";
import {
	Wallet,
	ArrowUpRight,
	ArrowDownRight,
	Copy,
	Info,
	Plus,
	Trash2,
	ImageIcon,
} from "lucide-react";
import { toast } from "sonner";
import * as api from "../lib/api";
import type { WalletDto, MyNFTItemDto } from "../lib/api-types";
import { useAuth } from "../contexts/AuthContext";
import { isDemoToken } from "../lib/constants";
import { fetchWatBalanceFormatted } from "../lib/wat-balance";
import {
	hasWalletProvider,
	sendTransaction,
	switchChain,
} from "../lib/send-tx";
import { fetchNFTMetadata } from "../lib/nft-metadata";

interface WalletPageProps {
	onNavigate: (page: string) => void;
}

export function WalletPage({ onNavigate }: WalletPageProps) {
	const { token: authToken, refreshUser } = useAuth();
	const [wallets, setWallets] = useState<WalletDto[]>([]);
	const [chainId, setChainId] = useState<number>(1);
	const [watAddress, setWatAddress] = useState<string | null>(null);
	const [watBalance, setWatBalance] = useState<number | null>(null);
	const [addingWallet, setAddingWallet] = useState(false);
	const [newAddress, setNewAddress] = useState("");
	const [deletingId, setDeletingId] = useState<number | null>(null);
	const [myNfts, setMyNfts] = useState<MyNFTItemDto[]>([]);
	const [nftsLoading, setNftsLoading] = useState(false);
	const [miniatureNftContract, setMiniatureNftContract] = useState<
		string | null
	>(null);
	const [selectedNftDetail, setSelectedNftDetail] =
		useState<MyNFTItemDto | null>(null);
	const [detailMetadata, setDetailMetadata] = useState<{
		name?: string;
		description?: string;
		image?: string;
	} | null>(null);
	const [detailMetadataLoading, setDetailMetadataLoading] = useState(false);
	const [sellDialogNft, setSellDialogNft] = useState<MyNFTItemDto | null>(
		null,
	);
	const [sellPrice, setSellPrice] = useState("");
	const [sellLoading, setSellLoading] = useState(false);

	useEffect(() => {
		if (!authToken || isDemoToken(authToken)) {
			setWallets([]);
			return;
		}
		api.chain
			.get()
			.then((info) => {
				const raw = (info as { chain_id?: number | string }).chain_id;
				const id = typeof raw === "string" ? parseInt(raw, 10) : raw;
				if (id !== undefined && !Number.isNaN(id)) setChainId(id);
				const contracts = (
					info as { contracts?: Record<string, string> }
				).contracts;
				if (contracts?.wat) setWatAddress(contracts.wat);
				if (contracts?.miniature_nft)
					setMiniatureNftContract(contracts.miniature_nft);
			})
			.catch(() => {});
		api.me.wallets
			.list()
			.then((res) => setWallets(res.wallets ?? []))
			.catch(() => setWallets([]));
	}, [authToken]);

	useEffect(() => {
		if (!authToken || isDemoToken(authToken) || !chainId) {
			setMyNfts([]);
			return;
		}
		let cancelled = false;
		setNftsLoading(true);
		api.nfts
			.list(chainId)
			.then((list) => {
				const items = Array.isArray(list) ? list : [];
				if (!cancelled) setMyNfts(items);
			})
			.catch(() => {
				if (!cancelled) setMyNfts([]);
			})
			.finally(() => {
				if (!cancelled) setNftsLoading(false);
			});
		return () => {
			cancelled = true;
		};
	}, [authToken, chainId]);

	useEffect(() => {
		if (!selectedNftDetail) {
			setDetailMetadata(null);
			return;
		}
		const c =
			selectedNftDetail.contract ??
			(selectedNftDetail as unknown as { Contract?: string }).Contract ??
			"";
		const t =
			selectedNftDetail.token_id ??
			(selectedNftDetail as unknown as { TokenID?: string }).TokenID ??
			"";
		let cancelled = false;
		setDetailMetadataLoading(true);
		setDetailMetadata(null);
		api.nfts
			.metadata(chainId, c, t)
			.then(({ token_uri }) => fetchNFTMetadata(token_uri))
			.then((meta) => {
				if (!cancelled) setDetailMetadata(meta);
			})
			.catch(() => {
				if (!cancelled) setDetailMetadata({});
			})
			.finally(() => {
				if (!cancelled) setDetailMetadataLoading(false);
			});
		return () => {
			cancelled = true;
		};
	}, [selectedNftDetail, chainId]);

	const primaryAddress = wallets[0]?.address ?? "";
	const walletOnChain = wallets.find((w) => w.chain_id === chainId);
	const sellerAddress = walletOnChain?.address ?? primaryAddress;

	useEffect(() => {
		if (!primaryAddress || !watAddress) {
			setWatBalance(null);
			return;
		}
		let cancelled = false;
		fetchWatBalanceFormatted(chainId, watAddress, primaryAddress)
			.then((b) => {
				if (!cancelled) setWatBalance(b);
			})
			.catch(() => {
				if (!cancelled) setWatBalance(0);
			});
		return () => {
			cancelled = true;
		};
	}, [chainId, watAddress, primaryAddress]);

	const copyAddress = (addr: string) => {
		navigator.clipboard.writeText(addr);
		toast.success("Adresse copiée");
	};

	const hasWalletProviderAvailable = hasWalletProvider();

	const handleConnectMetaMask = async () => {
		if (!hasWalletProviderAvailable) {
			toast.error(
				"MetaMask (ou un wallet compatible) est requis. Installez l'extension puis rechargez la page.",
			);
			return;
		}
		try {
			const accounts = (await window.ethereum!.request({
				method: "eth_requestAccounts",
			})) as string[];
			const address = accounts[0];
			if (!address) {
				toast.error("Aucun compte trouvé dans MetaMask");
				return;
			}
			setNewAddress(address);
			toast.success(
				"MetaMask connecté — cliquez sur « Vérifier et lier » pour signer le message",
			);
		} catch (e) {
			toast.error("Connexion annulée ou refusée par le wallet");
		}
	};

	const handleConnectAndVerify = async () => {
		let address = newAddress.trim();
		if (!address && hasWalletProviderAvailable) {
			try {
				const accounts = (await window.ethereum!.request({
					method: "eth_requestAccounts",
				})) as string[];
				address = accounts[0];
				if (!address) {
					toast.error("Aucun compte connecté");
					return;
				}
				setNewAddress(address);
			} catch (e) {
				toast.error("Connexion annulée");
				return;
			}
		}
		if (!address || !address.startsWith("0x")) {
			toast.error(
				"Adresse invalide. Cliquez sur « Connecter MetaMask » ou saisissez une adresse 0x…",
			);
			return;
		}
		if (!hasWalletProviderAvailable) {
			toast.error(
				"Lier un portefeuille nécessite de signer un message avec MetaMask (ou un wallet compatible). Installez MetaMask puis rechargez la page.",
			);
			return;
		}
		setAddingWallet(true);
		try {
			const { message, nonce } = await api.me.wallets.challenge({
				chain_id: chainId,
				address,
			});
			const signature = (await window.ethereum!.request({
				method: "personal_sign",
				params: [message, address],
			})) as string;
			await api.me.wallets.verify({
				chain_id: chainId,
				address,
				nonce,
				signature,
			});
			toast.success("Portefeuille vérifié et lié");
			setNewAddress("");
			const res = await api.me.wallets.list();
			setWallets(res.wallets ?? []);
			refreshUser();
		} catch (e: unknown) {
			const msg =
				e instanceof api.ApiError
					? e.message
					: "Erreur lors de la vérification";
			toast.error(msg);
		} finally {
			setAddingWallet(false);
		}
	};

	const handleDelete = async (walletId: number) => {
		setDeletingId(walletId);
		try {
			await api.me.wallets.delete(walletId);
			toast.success("Portefeuille supprimé");
			setWallets((prev) => prev.filter((w) => w.id !== walletId));
			refreshUser();
		} catch (e: unknown) {
			const msg = e instanceof api.ApiError ? e.message : "Erreur";
			toast.error(msg);
		} finally {
			setDeletingId(null);
		}
	};

	const handleSellSubmit = useCallback(async () => {
		if (!sellDialogNft || !sellerAddress || sellLoading) return;
		const tokenId =
			sellDialogNft.token_id ??
			(sellDialogNft as unknown as { TokenID?: string }).TokenID;
		if (!tokenId) {
			toast.error("Token ID introuvable pour ce NFT.");
			return;
		}
		const priceNum = Number(sellPrice?.replace(",", "."));
		if (!Number.isFinite(priceNum) || priceNum <= 0) {
			toast.error("Indiquez un prix en WAT (nombre positif).");
			return;
		}
		if (!hasWalletProvider()) {
			toast.error(
				"MetaMask (ou wallet compatible) est requis pour mettre en vente.",
			);
			return;
		}
		const priceWat = BigInt(Math.floor(priceNum * 1e18)).toString();
		setSellLoading(true);
		try {
			const res = await api.marketplace.createListing({
				chain_id: chainId,
				wallet_address: sellerAddress,
				token_id: tokenId,
				price_wat: priceWat,
			});
			await switchChain(chainId);
			for (const step of res.approvals ?? []) {
				await sendTransaction(step.tx, sellerAddress);
			}
			await sendTransaction(res.create_tx, sellerAddress);
			toast.success("Annonce créée. La transaction est en cours.");
			setSellDialogNft(null);
			setSellPrice("");
			onNavigate("marketplace");
		} catch (e: unknown) {
			const msg =
				e instanceof api.ApiError
					? e.message
					: e instanceof Error
						? e.message
						: "Erreur lors de la mise en vente";
			toast.error(msg);
		} finally {
			setSellLoading(false);
		}
	}, [
		sellDialogNft,
		sellerAddress,
		sellPrice,
		sellLoading,
		chainId,
		onNavigate,
	]);

	const balance = watBalance ?? 0;

	const transactions: Array<{
		id: string;
		type: string;
		amount: number;
		description: string;
		timestamp: string;
		txHash: string;
	}> = [];

	return (
		<div className="min-h-screen py-8">
			<div className="container mx-auto px-6 max-w-6xl">
				<div className="mb-8">
					<h1 className="text-4xl mb-2">Portefeuille et tokens</h1>
					<p className="text-xl text-muted-foreground">
						Gérez vos portefeuilles liés et votre solde WAT
					</p>
				</div>

				<Card className="p-8 mb-8 bg-gradient-to-br from-primary/10 via-card to-card border-primary/30">
					<div className="flex flex-col md:flex-row items-start md:items-center justify-between gap-6">
						<div className="flex-1">
							<div className="flex items-center gap-3 mb-4">
								<div className="w-12 h-12 rounded-full bg-primary/20 flex items-center justify-center">
									<Wallet className="w-6 h-6 text-primary" />
								</div>
								<div>
									<p className="text-sm text-muted-foreground">
										Solde total
									</p>
									<h2 className="text-4xl">
										{balance.toLocaleString()}
									</h2>
									<p className="text-muted-foreground">WAT</p>
								</div>
							</div>
							{primaryAddress && (
								<div className="flex items-center gap-2 text-sm">
									<code className="px-3 py-1 rounded bg-secondary border border-border truncate max-w-xs">
										{primaryAddress}
									</code>
									<button
										type="button"
										onClick={() =>
											copyAddress(primaryAddress)
										}
										className="p-2 hover:bg-secondary rounded transition-colors"
									>
										<Copy className="w-4 h-4" />
									</button>
								</div>
							)}
						</div>
					</div>
				</Card>

				<div className="grid lg:grid-cols-3 gap-8">
					<div className="lg:col-span-2 space-y-6">
						<Card className="p-6 bg-card border-border">
							<h3 className="text-xl mb-4">Portefeuilles liés</h3>
							{wallets.length === 0 ? (
								<p className="text-muted-foreground text-sm">
									Aucun portefeuille lié. Liez un portefeuille
									pour déposer des figurines.
								</p>
							) : (
								<ul className="space-y-3">
									{wallets.map((w) => (
										<li
											key={w.id}
											className="flex items-center justify-between p-4 rounded-lg bg-secondary/30"
										>
											<div className="flex items-center gap-3">
												<Wallet className="w-5 h-5 text-primary" />
												<div>
													<p className="font-mono text-sm">
														{w.address}
													</p>
													<p className="text-xs text-muted-foreground">
														Chain ID: {w.chain_id}{" "}
														{w.verified
															? "• Vérifié"
															: ""}
													</p>
												</div>
												<button
													type="button"
													onClick={() =>
														copyAddress(w.address)
													}
													className="p-2 hover:bg-secondary rounded"
												>
													<Copy className="w-4 h-4" />
												</button>
											</div>
											<Button
												variant="ghost"
												size="sm"
												disabled={deletingId === w.id}
												onClick={() =>
													handleDelete(w.id)
												}
												className="text-destructive hover:text-destructive"
											>
												<Trash2 className="w-4 h-4" />
											</Button>
										</li>
									))}
								</ul>
							)}
							{authToken && !isDemoToken(authToken) && (
								<div className="mt-4 pt-4 border-t border-border">
									<Label className="text-sm font-medium mb-2 block">
										Lier un portefeuille
									</Label>
									<p className="text-xs text-muted-foreground mb-3">
										Il faut signer un message avec MetaMask
										(ou un wallet compatible). Si vous
										n&apos;avez pas MetaMask,{" "}
										<a
											href="https://metamask.io/download/"
											target="_blank"
											rel="noopener noreferrer"
											className="text-primary underline"
										>
											installez l&apos;extension
										</a>
										, puis rechargez cette page.
									</p>
									<div className="flex flex-wrap gap-2 items-center">
										<Button
											type="button"
											variant="outline"
											onClick={handleConnectMetaMask}
											className="gap-2"
										>
											<Wallet className="w-4 h-4" />
											{hasWalletProviderAvailable
												? "Connecter MetaMask"
												: "MetaMask requis"}
										</Button>
										<Input
											placeholder="Adresse 0x… (remplie par MetaMask)"
											value={newAddress}
											onChange={(e) =>
												setNewAddress(e.target.value)
											}
											className="font-mono flex-1 min-w-[200px]"
										/>
										<Button
											onClick={handleConnectAndVerify}
											disabled={
												addingWallet ||
												!newAddress.trim()
											}
											className="gap-2"
										>
											<Plus className="w-4 h-4" />
											{addingWallet
												? "En cours…"
												: "Vérifier et lier"}
										</Button>
									</div>
									{!hasWalletProviderAvailable && (
										<p className="text-xs text-amber-600 dark:text-amber-500 mt-2">
											MetaMask n&apos;est pas détecté.
											Installez l&apos;extension et
											rechargez la page pour pouvoir lier
											un portefeuille.
										</p>
									)}
								</div>
							)}
						</Card>

						<Card className="p-6 bg-card border-border">
							<h3 className="text-xl mb-4">Mes NFTs</h3>
							{nftsLoading ? (
								<p className="text-muted-foreground text-sm">
									Chargement…
								</p>
							) : myNfts.length === 0 ? (
								<p className="text-muted-foreground text-sm">
									Aucun NFT sur cette chaîne. Liez un
									portefeuille vérifié pour voir vos figurines
									tokenisées.
								</p>
							) : (
								<ul className="space-y-3">
									{myNfts.map((nft) => {
										const contract =
											nft.contract ??
											(
												nft as unknown as {
													Contract?: string;
												}
											).Contract ??
											"";
										const tokenId =
											nft.token_id ??
											(
												nft as unknown as {
													TokenID?: string;
												}
											).TokenID ??
											"—";
										const metaKey = `${contract}-${tokenId}`;
										return (
											<li
												key={metaKey}
												className="flex items-center justify-between gap-4 p-4 rounded-lg bg-secondary/30 cursor-pointer hover:bg-secondary/50 transition-colors"
												onClick={() =>
													setSelectedNftDetail(nft)
												}
												onKeyDown={(e) =>
													e.key === "Enter" &&
													setSelectedNftDetail(nft)
												}
												role="button"
												tabIndex={0}
											>
												<div className="flex items-center gap-3 min-w-0 flex-1">
													<div className="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center shrink-0">
														<ImageIcon className="w-6 h-6 text-primary" />
													</div>
													<div className="min-w-0 flex-1">
														<p className="font-medium">
															Token #{tokenId}
														</p>
														<p className="text-xs text-muted-foreground font-mono truncate">
															{contract.slice(
																0,
																6,
															)}
															…
															{contract.slice(-4)}
														</p>
													</div>
												</div>
												<span className="text-sm text-muted-foreground shrink-0">
													Voir
												</span>
											</li>
										);
									})}
								</ul>
							)}
						</Card>

						<Card className="p-6 bg-card border-border">
							<h3 className="text-xl mb-6">
								Historique des transactions
							</h3>
							{transactions.length === 0 ? (
								<p className="text-muted-foreground text-sm">
									Aucune transaction.
								</p>
							) : (
								<div className="space-y-3">
									{transactions.map((tx) => (
										<div
											key={tx.id}
											className="flex items-center justify-between p-4 rounded-lg bg-secondary/30"
										>
											<div className="flex items-center gap-4">
												<div
													className={`w-10 h-10 rounded-full flex items-center justify-center ${
														tx.type === "receive"
															? "bg-[#5ea35e]/10"
															: "bg-[#d4b87c]/10"
													}`}
												>
													{tx.type === "receive" ? (
														<ArrowDownRight className="w-5 h-5 text-[#5ea35e]" />
													) : (
														<ArrowUpRight className="w-5 h-5 text-[#d4b87c]" />
													)}
												</div>
												<div>
													<p className="font-medium">
														{tx.description}
													</p>
													<p className="text-sm text-muted-foreground">
														{new Date(
															tx.timestamp,
														).toLocaleDateString()}
													</p>
												</div>
											</div>
											<div className="text-right">
												<p
													className={`font-medium ${
														tx.type === "receive"
															? "text-[#5ea35e]"
															: "text-foreground"
													}`}
												>
													{tx.type === "receive"
														? "+"
														: "-"}
													{tx.amount.toLocaleString()}
												</p>
												<p className="text-sm text-muted-foreground">
													WAT
												</p>
											</div>
										</div>
									))}
								</div>
							)}
						</Card>
					</div>

					<div className="space-y-6">
						<Card className="p-6 bg-card border-border">
							<h3 className="text-xl mb-4">À propos de WAT</h3>
							<p className="text-muted-foreground text-sm mb-4">
								WarAssetToken (WAT) est la monnaie pour les
								actifs tokenisés sur la plateforme.
							</p>
							<ul className="text-sm text-muted-foreground space-y-2">
								<li>
									• Utilisé pour les transactions marketplace
								</li>
								<li>• Pas de frais de gas sur les échanges</li>
							</ul>
						</Card>
						<Card className="p-6 bg-card border-border">
							<div className="flex items-start gap-3">
								<Info className="w-5 h-5 text-primary flex-shrink-0 mt-0.5" />
								<div>
									<h4 className="mb-2">Aide</h4>
									<p className="text-sm text-muted-foreground mb-3">
										Liez un portefeuille vérifié pour
										déposer et tokeniser des figurines.
									</p>
									<Button
										variant="outline"
										size="sm"
										className="w-full"
									>
										Documentation
									</Button>
								</div>
							</div>
						</Card>
					</div>
				</div>
			</div>

			<Dialog
				open={!!selectedNftDetail}
				onOpenChange={(open) => !open && setSelectedNftDetail(null)}
			>
				<DialogContent className="max-w-lg">
					<DialogHeader>
						<DialogTitle>Détail du NFT</DialogTitle>
					</DialogHeader>
					{selectedNftDetail && (
						<div className="space-y-4">
							<div className="aspect-square rounded-lg bg-muted overflow-hidden flex items-center justify-center">
								{detailMetadataLoading ? (
									<p className="text-sm text-muted-foreground">
										Chargement…
									</p>
								) : detailMetadata?.image ? (
									<img
										src={detailMetadata.image}
										alt=""
										className="w-full h-full object-cover"
									/>
								) : (
									<ImageIcon className="w-20 h-20 text-muted-foreground" />
								)}
							</div>
							<div>
								<h4 className="font-semibold text-lg">
									{detailMetadata?.name ??
										`Token #${selectedNftDetail.token_id ?? (selectedNftDetail as unknown as { TokenID?: string }).TokenID}`}
								</h4>
								{detailMetadata?.description ? (
									<p className="text-sm text-muted-foreground mt-1">
										{detailMetadata.description}
									</p>
								) : null}
							</div>
							<div className="text-sm space-y-1 border-t border-border pt-3">
								<p>
									<span className="text-muted-foreground">
										Token ID :{" "}
									</span>
									<span className="font-mono">
										{selectedNftDetail.token_id ??
											(
												selectedNftDetail as unknown as {
													TokenID?: string;
												}
											).TokenID}
									</span>
								</p>
								<p>
									<span className="text-muted-foreground">
										Contrat :{" "}
									</span>
									<code className="text-xs break-all">
										{selectedNftDetail.contract ??
											(
												selectedNftDetail as unknown as {
													Contract?: string;
												}
											).Contract}
									</code>
								</p>
								<p>
									<span className="text-muted-foreground">
										Propriétaire :{" "}
									</span>
									<code className="text-xs break-all">
										{selectedNftDetail.owner ??
											(
												selectedNftDetail as unknown as {
													Owner?: string;
												}
											).Owner}
									</code>
								</p>
							</div>
							<div className="flex gap-2 pt-2">
								<Button
									variant="outline"
									className="flex-1"
									onClick={() => setSelectedNftDetail(null)}
								>
									Fermer
								</Button>
								<Button
									className="flex-1"
									disabled={!walletOnChain}
									onClick={() => {
										setSellDialogNft(selectedNftDetail);
										setSelectedNftDetail(null);
										setSellPrice("");
									}}
								>
									Vendre
								</Button>
							</div>
						</div>
					)}
				</DialogContent>
			</Dialog>

			<Dialog
				open={!!sellDialogNft}
				onOpenChange={(open) => !open && setSellDialogNft(null)}
			>
				<DialogContent>
					<DialogHeader>
						<DialogTitle>Mettre en vente</DialogTitle>
						<DialogDescription>
							{sellDialogNft ? (
								<>
									Token #
									{sellDialogNft.token_id ??
										(
											sellDialogNft as unknown as {
												TokenID?: string;
											}
										).TokenID}{" "}
									— indiquez le prix en WAT.
								</>
							) : null}
						</DialogDescription>
					</DialogHeader>
					<div className="py-2">
						<Label htmlFor="sell-price">Prix (WAT)</Label>
						<Input
							id="sell-price"
							type="text"
							inputMode="decimal"
							placeholder="Ex. 100"
							value={sellPrice}
							onChange={(e) => setSellPrice(e.target.value)}
							className="mt-2"
						/>
					</div>
					<DialogFooter>
						<Button
							variant="outline"
							onClick={() => setSellDialogNft(null)}
							disabled={sellLoading}
						>
							Annuler
						</Button>
						<Button
							onClick={handleSellSubmit}
							disabled={sellLoading || !sellPrice.trim()}
						>
							{sellLoading ? "En cours…" : "Créer l'annonce"}
						</Button>
					</DialogFooter>
				</DialogContent>
			</Dialog>
		</div>
	);
}
