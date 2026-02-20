import { useEffect, useState, useCallback } from 'react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { ArrowLeft, ShoppingCart, XCircle, ImageIcon } from 'lucide-react';
import { toast } from 'sonner';
import * as api from '@/lib/api';
import type { MarketplaceListingDto, WalletDto } from '@/lib/api-types';
import { sendTransaction, hasWalletProvider, switchChain } from '@/lib/send-tx';
import { fetchNFTMetadata } from '@/lib/nft-metadata';
import { formatWatPrice } from '@/lib/wat-balance';

interface ListingDetailPageProps {
  /** Format: "listing-{chainId}-{listingId}" */
  listingIdParam: string;
  onNavigate: (page: string) => void;
}

type ListingMeta = { name?: string; description?: string; image?: string };

export function ListingDetailPage({ listingIdParam, onNavigate }: ListingDetailPageProps) {
  const [listing, setListing] = useState<MarketplaceListingDto | null>(null);
  const [metadata, setMetadata] = useState<ListingMeta | null>(null);
  const [imageError, setImageError] = useState(false);
  const [wallets, setWallets] = useState<WalletDto[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [actionLoading, setActionLoading] = useState<'buy' | 'cancel' | null>(null);

  const match = listingIdParam.match(/^listing-(\d+)-(.+)$/);
  const chainId = match ? Number(match[1]) : NaN;
  const listingId = match ? match[2] : '';

  const isSeller =
    listing &&
    wallets.some(
      (w) => w.chain_id === listing.ChainID && w.address.toLowerCase() === listing.Seller.toLowerCase()
    );
  const buyerWallet = wallets.find((w) => w.chain_id === chainId);

  useEffect(() => {
    if (!match || Number.isNaN(chainId) || !listingId) {
      setLoading(false);
      setError('Identifiant d’annonce invalide');
      return;
    }
    let cancelled = false;
    setLoading(true);
    setError(null);
    api.marketplace
      .getListing(chainId, listingId)
      .then((l) => {
        if (!cancelled) setListing(l);
      })
      .catch(() => {
        if (!cancelled) setError('Annonce introuvable');
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, [chainId, listingId]);

  useEffect(() => {
    api.me.wallets.list().then((r) => setWallets(r.wallets ?? [])).catch(() => setWallets([]));
  }, []);

  useEffect(() => {
    if (!listing) {
      setMetadata(null);
      setImageError(false);
      return;
    }
    let cancelled = false;
    setMetadata(null);
    setImageError(false);
    api.nfts
      .metadata(listing.ChainID, listing.NFT, listing.TokenID)
      .then(({ token_uri }) => fetchNFTMetadata(token_uri))
      .then((meta) => {
        if (!cancelled) setMetadata(meta);
      })
      .catch(() => {
        if (!cancelled) setMetadata({});
      });
    return () => { cancelled = true; };
  }, [listing]);

  const handleBuy = useCallback(async () => {
    if (!listing?.Active || !buyerWallet || actionLoading) return;
    if (!hasWalletProvider()) {
      toast.error('MetaMask (ou wallet compatible) requis pour acheter.');
      return;
    }
    setActionLoading('buy');
    try {
      await switchChain(listing.ChainID);
      const res = await api.marketplace.buyListing({
        chain_id: listing.ChainID,
        wallet_address: buyerWallet.address,
        listing_id: listing.ListingID,
      });
      for (const step of res.approvals ?? []) {
        await sendTransaction(step.tx, buyerWallet.address);
      }
      await sendTransaction(res.buy_tx, buyerWallet.address);
      toast.success('Achat effectué. La transaction est en cours.');
      onNavigate('marketplace');
    } catch (e) {
      const msg = e instanceof Error ? e.message : 'Erreur lors de l’achat';
      toast.error(msg);
    } finally {
      setActionLoading(null);
    }
  }, [listing, buyerWallet, actionLoading, onNavigate]);

  const handleCancel = useCallback(async () => {
    if (!listing?.Active || !isSeller || actionLoading) return;
    const sellerAddress = listing.Seller;
    if (!hasWalletProvider()) {
      toast.error('MetaMask requis pour annuler l’annonce.');
      return;
    }
    setActionLoading('cancel');
    try {
      await switchChain(listing.ChainID);
      const res = await api.marketplace.cancelListing({
        chain_id: listing.ChainID,
        wallet_address: sellerAddress,
        listing_id: listing.ListingID,
      });
      await sendTransaction(res.cancel_tx, sellerAddress);
      toast.success('Annonce annulée.');
      onNavigate('marketplace');
    } catch (e) {
      const msg = e instanceof Error ? e.message : 'Erreur lors de l’annulation';
      toast.error(msg);
    } finally {
      setActionLoading(null);
    }
  }, [listing, isSeller, actionLoading, onNavigate]);

  if (loading) {
    return (
      <div className="min-h-screen py-8">
        <div className="container mx-auto px-6">
          <Button variant="ghost" className="mb-6 gap-2" onClick={() => onNavigate('marketplace')}>
            <ArrowLeft className="w-4 h-4" />
            Retour au marketplace
          </Button>
          <p className="text-muted-foreground">Chargement…</p>
        </div>
      </div>
    );
  }

  if (error || !listing) {
    return (
      <div className="min-h-screen py-8">
        <div className="container mx-auto px-6">
          <Button variant="ghost" className="mb-6 gap-2" onClick={() => onNavigate('marketplace')}>
            <ArrowLeft className="w-4 h-4" />
            Retour au marketplace
          </Button>
          <p className="text-muted-foreground">{error ?? 'Annonce introuvable'}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6">
        <Button variant="ghost" className="mb-6 gap-2" onClick={() => onNavigate('marketplace')}>
          <ArrowLeft className="w-4 h-4" />
          Retour au marketplace
        </Button>

        <Card className="overflow-hidden bg-card border-border max-w-3xl">
          <div className="grid md:grid-cols-2 gap-0">
            <div className="aspect-square md:min-h-[320px] bg-muted flex items-center justify-center">
              {metadata?.image && !imageError ? (
                <img
                  src={metadata.image}
                  alt=""
                  className="w-full h-full object-cover"
                  onError={() => setImageError(true)}
                />
              ) : (
                <ImageIcon className="w-24 h-24 text-muted-foreground" />
              )}
            </div>
            <div className="p-6 flex flex-col justify-center">
              <h1 className="text-2xl font-semibold">
                {metadata?.name ?? `Token #${listing.TokenID}`}
              </h1>
              <p className="text-sm text-muted-foreground mt-1">Annonce #{listing.ListingID}</p>
              {metadata?.description ? (
                <p className="text-muted-foreground mt-3">{metadata.description}</p>
              ) : null}
              <div className="space-y-2 mt-4">
                <p>
                  <span className="text-muted-foreground">Prix : </span>
                  <span className="font-semibold">{formatWatPrice(listing.PriceWat)} WAT</span>
                </p>
                <p>
                  <span className="text-muted-foreground">Vendeur : </span>
                  <code className="text-sm break-all">{listing.Seller}</code>
                </p>
                <p>
                  <span className="text-muted-foreground">Statut : </span>
                  {listing.Active ? 'Active' : 'Inactive'}
                </p>
              </div>
            </div>
          </div>
          <div className="border-t border-border p-6">
          {listing.Active && (
            <div className="flex flex-wrap gap-3">
              {isSeller && (
                <Button
                  variant="destructive"
                  onClick={handleCancel}
                  disabled={actionLoading !== null}
                  className="gap-2"
                >
                  <XCircle className="w-4 h-4" />
                  {actionLoading === 'cancel' ? 'En cours…' : "Annuler l'annonce"}
                </Button>
              )}
              {buyerWallet ? (
                <Button
                  onClick={handleBuy}
                  disabled={actionLoading !== null}
                  className="gap-2 bg-primary hover:bg-primary/90"
                >
                  <ShoppingCart className="w-4 h-4" />
                  {actionLoading === 'buy' ? 'En cours…' : 'Acheter'}
                </Button>
              ) : (
                <p className="text-sm text-muted-foreground">
                  Liez un portefeuille (page Wallet) sur cette chaîne pour acheter.
                </p>
              )}
            </div>
          )}
          </div>
        </Card>
      </div>
    </div>
  );
}
