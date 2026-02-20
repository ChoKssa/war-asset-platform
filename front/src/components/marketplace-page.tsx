import { useState, useEffect, useMemo } from 'react';
import { Button } from './ui/button';
import { Input } from './ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select';
import { Card } from './ui/card';
import { Search, SlidersHorizontal, X, ImageIcon } from 'lucide-react';
import { useAuth } from '@/contexts/AuthContext';
import * as api from '@/lib/api';
import type { MarketplaceListingDto } from '@/lib/api-types';
import { fetchNFTMetadata } from '@/lib/nft-metadata';
import { formatWatPrice } from '@/lib/wat-balance';

interface MarketplacePageProps {
  onNavigate: (page: string, figurineId?: string) => void;
}

type ListingMeta = { name?: string; description?: string; image?: string };

export function MarketplacePage({ onNavigate }: MarketplacePageProps) {
  const { isAuthenticated } = useAuth();
  const [searchQuery, setSearchQuery] = useState('');
  const [priceMin, setPriceMin] = useState<string>('');
  const [priceMax, setPriceMax] = useState<string>('');
  const [sortBy, setSortBy] = useState('created_desc');
  const [showFilters, setShowFilters] = useState(false);
  const [listings, setListings] = useState<MarketplaceListingDto[]>([]);
  const [listingsLoading, setListingsLoading] = useState(false);
  const [chainId, setChainId] = useState<number | null>(null);
  const [miniatureNftContract, setMiniatureNftContract] = useState<string | null>(null);
  const [listingMetadata, setListingMetadata] = useState<Record<string, ListingMeta>>({});

  useEffect(() => {
    if (!isAuthenticated) {
      setListings([]);
      return;
    }
    let cancelled = false;
    setListingsLoading(true);
    (async () => {
      try {
        const chainRes = await api.chain.get();
        const cid = Number(chainRes.chain_id);
        if (Number.isNaN(cid) || cancelled) return;
        if (!cancelled) setChainId(cid);
        const contracts = (chainRes as { contracts?: Record<string, string> }).contracts;
        if (contracts?.miniature_nft && !cancelled) setMiniatureNftContract(contracts.miniature_nft);
        const res = await api.marketplace.getListings({
          chain_id: cid,
          status: 'active',
          limit: 50,
          sort: sortBy === 'price_asc' ? 'price_asc' : sortBy === 'price_desc' ? 'price_desc' : 'created_desc',
        });
        if (!cancelled) setListings(res.listings ?? []);
      } catch {
        if (!cancelled) setListings([]);
      } finally {
        if (!cancelled) setListingsLoading(false);
      }
    })();
    return () => { cancelled = true; };
  }, [isAuthenticated, sortBy]);

  useEffect(() => {
    if (!chainId || listings.length === 0) {
      setListingMetadata({});
      return;
    }
    let cancelled = false;
    const next: Record<string, ListingMeta> = {};
    Promise.all(
      listings.map(async (l) => {
        const key = `${l.ChainID}-${l.ListingID}`;
        try {
          const { token_uri } = await api.nfts.metadata(chainId, l.NFT, l.TokenID);
          const meta = await fetchNFTMetadata(token_uri);
          if (!cancelled) next[key] = meta;
        } catch {
          if (!cancelled) next[key] = {};
        }
      })
    ).then(() => {
      if (!cancelled) setListingMetadata((prev) => ({ ...prev, ...next }));
    });
    return () => { cancelled = true; };
  }, [chainId, listings]);

  const filteredListings = useMemo(() => {
    let out = [...listings];
    const q = searchQuery.toLowerCase().trim();
    if (q) {
      out = out.filter(
        (l) =>
          l.TokenID.toLowerCase().includes(q) ||
          l.Seller.toLowerCase().includes(q) ||
          l.ListingID.toLowerCase().includes(q)
      );
    }
    const min = priceMin.trim() ? BigInt(priceMin) : null;
    const max = priceMax.trim() ? BigInt(priceMax) : null;
    if (min != null) out = out.filter((l) => BigInt(l.PriceWat) >= min);
    if (max != null) out = out.filter((l) => BigInt(l.PriceWat) <= max);
    return out;
  }, [listings, searchQuery, priceMin, priceMax]);

  const hasActiveFilters = Boolean(searchQuery.trim() || priceMin.trim() || priceMax.trim());

  const clearFilters = () => {
    setSearchQuery('');
    setPriceMin('');
    setPriceMax('');
  };

  if (!isAuthenticated) {
    return (
      <div className="min-h-screen py-8">
        <div className="container mx-auto px-6">
          <h1 className="text-4xl mb-2">Marketplace</h1>
          <p className="text-xl text-muted-foreground mb-6">
            Découvrez et acquérez des miniatures physiques authentifiées
          </p>
          <Card className="p-12 text-center bg-secondary/30 border-border">
            <p className="text-xl text-muted-foreground">
              Connectez-vous pour voir les annonces du marketplace.
            </p>
          </Card>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6">
        <div className="mb-8">
          <h1 className="text-4xl mb-2">Marketplace</h1>
          <p className="text-xl text-muted-foreground">
            Découvrez et acquérez des miniatures physiques authentifiées
          </p>
        </div>

        <div className="flex flex-col lg:flex-row gap-4 mb-6">
          <div className="relative flex-1">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-muted-foreground" />
            <Input
              placeholder="Rechercher par token ID ou vendeur…"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="pl-10 bg-secondary border-border"
            />
          </div>
          <div className="flex gap-3">
            <Button
              variant="outline"
              className={`gap-2 ${showFilters ? 'border-primary/50' : 'border-border'}`}
              onClick={() => setShowFilters(!showFilters)}
            >
              <SlidersHorizontal className="w-4 h-4" />
              Filtres
              {hasActiveFilters && (
                <span className="w-2 h-2 rounded-full bg-primary" />
              )}
            </Button>
            <Select value={sortBy} onValueChange={setSortBy}>
              <SelectTrigger className="w-48 bg-secondary border-border">
                <SelectValue placeholder="Trier" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="created_desc">Plus récentes</SelectItem>
                <SelectItem value="price_asc">Prix : croissant</SelectItem>
                <SelectItem value="price_desc">Prix : décroissant</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        {showFilters && (
          <Card className="p-6 mb-6 bg-secondary/50 border-border">
            <div className="grid md:grid-cols-2 gap-6">
              <div>
                <label className="block mb-2">Prix min (WAT)</label>
                <Input
                  type="text"
                  placeholder="0"
                  value={priceMin}
                  onChange={(e) => setPriceMin(e.target.value)}
                  className="bg-background border-border"
                />
              </div>
              <div>
                <label className="block mb-2">Prix max (WAT)</label>
                <Input
                  type="text"
                  placeholder=""
                  value={priceMax}
                  onChange={(e) => setPriceMax(e.target.value)}
                  className="bg-background border-border"
                />
              </div>
            </div>
            {hasActiveFilters && (
              <div className="mt-4 pt-4 border-t border-border">
                <Button variant="ghost" size="sm" onClick={clearFilters} className="gap-2">
                  <X className="w-4 h-4" />
                  Réinitialiser les filtres
                </Button>
              </div>
            )}
          </Card>
        )}

        <div className="mb-6 text-muted-foreground">
          {listingsLoading
            ? 'Chargement…'
            : `${filteredListings.length} annonce${filteredListings.length !== 1 ? 's' : ''} active${filteredListings.length !== 1 ? 's' : ''}`}
        </div>

        {listingsLoading ? (
          <p className="text-muted-foreground">Chargement des annonces…</p>
        ) : filteredListings.length > 0 ? (
          <div className="grid sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
            {filteredListings.map((l) => {
              const metaKey = `${l.ChainID}-${l.ListingID}`;
              const meta = listingMetadata[metaKey];
              const title = meta?.name ?? `Token #${l.TokenID}`;
              const description = meta?.description;
              const imageUrl = meta?.image;
              return (
                <Card
                  key={metaKey}
                  className="overflow-hidden bg-secondary/30 border-border cursor-pointer hover:border-primary/50 transition-colors"
                  onClick={() => onNavigate('asset-detail', `listing-${l.ChainID}-${l.ListingID}`)}
                >
                  <div className="aspect-square bg-muted flex items-center justify-center">
                    {imageUrl ? (
                      <img
                        src={imageUrl}
                        alt=""
                        className="w-full h-full object-cover"
                      />
                    ) : (
                      <ImageIcon className="w-16 h-16 text-muted-foreground" />
                    )}
                  </div>
                  <div className="p-4">
                    <h3 className="font-semibold truncate">{title}</h3>
                    {description ? (
                      <p className="text-sm text-muted-foreground line-clamp-2 mt-1">{description}</p>
                    ) : (
                      <p className="text-sm text-muted-foreground mt-1">Token #{l.TokenID}</p>
                    )}
                    <p className="mt-2 font-semibold text-primary">{formatWatPrice(l.PriceWat)} WAT</p>
                    <p className="text-xs text-muted-foreground truncate mt-0.5">
                      Vendeur: {l.Seller.slice(0, 6)}…{l.Seller.slice(-4)}
                    </p>
                  </div>
                </Card>
              );
            })}
          </div>
        ) : (
          <Card className="p-12 text-center bg-secondary/30 border-border">
            <p className="text-xl text-muted-foreground mb-4">
              {hasActiveFilters
                ? 'Aucune annonce ne correspond aux filtres.'
                : 'Aucune annonce active pour le moment.'}
            </p>
            {hasActiveFilters && (
              <Button variant="outline" onClick={clearFilters}>
                Réinitialiser les filtres
              </Button>
            )}
          </Card>
        )}
      </div>
    </div>
  );
}
