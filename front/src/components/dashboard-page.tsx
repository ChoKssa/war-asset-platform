import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../contexts/AuthContext';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from './ui/tabs';
import { Package, TrendingUp, Wallet, Upload, Download, ArrowUpRight, ArrowDownRight, RefreshCw } from 'lucide-react';
import * as api from '../lib/api';
import type { TokenizationRequestDto, MarketplaceListingDto } from '../lib/api-types';
import { isDemoToken } from '../lib/constants';
import { fetchWatBalanceFormatted } from '../lib/wat-balance';
import { mockUser } from '../lib/mock-data';
import type { User } from '@/types';

interface DashboardPageProps {
  onNavigate: (page: string, figurineId?: string) => void;
}

const statusLabel: Record<string, string> = {
  submitted: 'En attente',
  processing: 'En cours',
  mint_submitted: 'Mint envoyé',
  rejected: 'Rejeté',
  failed: 'Échoué',
};

export function DashboardPage({ onNavigate }: DashboardPageProps) {
  const { user: authUser, token: authToken } = useAuth();
  const [tokenizations, setTokenizations] = useState<TokenizationRequestDto[]>([]);
  const [tokenizationsLoading, setTokenizationsLoading] = useState(false);
  const [myListings, setMyListings] = useState<MarketplaceListingDto[]>([]);
  const [featuredListings, setFeaturedListings] = useState<MarketplaceListingDto[]>([]);
  const [watBalance, setWatBalance] = useState<number | null>(null);
  const [wallets, setWallets] = useState<{ address: string }[]>([]);

  const fetchTokenizations = useCallback(() => {
    if (!authToken || isDemoToken(authToken)) return;
    setTokenizationsLoading(true);
    api.tokenization
      .list({ limit: 50 })
      .then(setTokenizations)
      .catch(() => setTokenizations([]))
      .finally(() => setTokenizationsLoading(false));
  }, [authToken]);

  useEffect(() => {
    if (!authToken || isDemoToken(authToken)) {
      setTokenizations([]);
      return;
    }
    fetchTokenizations();
  }, [authToken, fetchTokenizations]);

  // Rafraîchir les demandes toutes les 30 s pour voir les mises à jour de statut (ex. mint confirmé)
  useEffect(() => {
    if (!authToken || isDemoToken(authToken)) return;
    const interval = setInterval(fetchTokenizations, 30_000);
    return () => clearInterval(interval);
  }, [authToken, fetchTokenizations]);

  useEffect(() => {
    if (!authToken || isDemoToken(authToken)) {
      setMyListings([]);
      return;
    }
    api.chain
      .get()
      .then((chain) => {
        const chainId = Number(chain.chain_id);
        if (Number.isNaN(chainId)) return;
        return api.me.marketplace.listings({ chain_id: chainId, limit: 100 }).then((r) => r.listings ?? []);
      })
      .then((listings) => setMyListings(listings ?? []))
      .catch(() => setMyListings([]));
  }, [authToken]);

  useEffect(() => {
    if (!authToken || isDemoToken(authToken)) {
      setWallets([]);
      setWatBalance(null);
      return;
    }
    api.me.wallets.list().then((res) => setWallets(res.wallets ?? [])).catch(() => setWallets([]));
  }, [authToken]);

  useEffect(() => {
    const primaryAddress = wallets[0]?.address;
    if (!primaryAddress) {
      setWatBalance(null);
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const chain = await api.chain.get();
        const chainId = Number(chain.chain_id);
        const watAddress = (chain as { contracts?: Record<string, string> }).contracts?.wat;
        if (cancelled || Number.isNaN(chainId) || !watAddress) return;
        const b = await fetchWatBalanceFormatted(chainId, watAddress, primaryAddress);
        if (!cancelled) setWatBalance(b);
      } catch {
        if (!cancelled) setWatBalance(0);
      }
    })();
    return () => { cancelled = true; };
  }, [wallets]);

  useEffect(() => {
    if (!authToken || isDemoToken(authToken)) {
      setFeaturedListings([]);
      return;
    }
    api.chain
      .get()
      .then((chain) => {
        const chainId = Number(chain.chain_id);
        if (Number.isNaN(chainId)) return;
        return api.marketplace.getListings({
          chain_id: chainId,
          status: 'active',
          limit: 3,
          sort: 'created_desc',
        });
      })
      .then((res) => (res ? setFeaturedListings(res.listings ?? []) : undefined))
      .catch(() => setFeaturedListings([]));
  }, [authToken]);

  const walletBalance = watBalance ?? (authUser ? 0 : mockUser.balance);
  const userForDisplay: User = authUser
    ? {
        address: authUser.email,
        balance: walletBalance,
        ownedFigurines: [],
        listedFigurines: [],
      }
    : mockUser;

  // Utiliser les vraies données quand l'utilisateur est connecté (pas de mock pour le portfolio)
  const totalValue = authUser ? 0 : mockUser.ownedFigurines.concat(mockUser.listedFigurines).reduce((sum, fig) => sum + fig.price, 0);
  const listedValue = myListings.filter((l) => l.Active).length;

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6">
        <div className="mb-8">
          <h1 className="text-4xl mb-2">Mon tableau de bord</h1>
          <p className="text-xl text-muted-foreground">
            {authUser
              ? `Bienvenue, ${authUser.first_name || authUser.email}`
              : 'Gérez votre collection tokenisée'}
          </p>
        </div>

        <div className="grid md:grid-cols-4 gap-6 mb-8">
          <Card className="p-6 bg-gradient-to-br from-primary/5 to-transparent border-primary/30">
            <div className="flex items-center justify-between mb-2">
              <span className="text-muted-foreground">Demandes de tokenisation</span>
              <Package className="w-5 h-5 text-primary" />
            </div>
            <p className="text-3xl">{tokenizations.length}</p>
            <p className="text-sm text-muted-foreground mt-1">
              En attente ou traitées
            </p>
          </Card>

          <Card className="p-6 bg-card border-border">
            <div className="flex items-center justify-between mb-2">
              <span className="text-muted-foreground">Valeur portfolio</span>
              <TrendingUp className="w-5 h-5 text-primary" />
            </div>
            <p className="text-3xl">{totalValue.toLocaleString()}</p>
            <p className="text-sm text-muted-foreground mt-1">
              {authUser ? 'WAT — lier un wallet (page Wallet) pour déposer' : 'WAT'}
            </p>
          </Card>

          <Card className="p-6 bg-card border-border">
            <div className="flex items-center justify-between mb-2">
              <span className="text-muted-foreground">En vente</span>
              <ArrowUpRight className="w-5 h-5 text-primary" />
            </div>
            <p className="text-3xl">{listedValue}</p>
            <p className="text-sm text-muted-foreground mt-1">{listedValue === 1 ? 'annonce active' : 'annonces actives'}</p>
          </Card>

          <Card className="p-6 bg-card border-border">
            <div className="flex items-center justify-between mb-2">
              <span className="text-muted-foreground">Solde wallet</span>
              <Wallet className="w-5 h-5 text-primary" />
            </div>
            <p className="text-3xl">{userForDisplay.balance.toLocaleString()}</p>
            <p className="text-sm text-muted-foreground mt-1">WAT</p>
          </Card>
        </div>

        <Card className="p-6 mb-8 bg-card border-border">
          <h2 className="text-xl mb-4">Actions rapides</h2>
          <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
            <Button
              className="h-auto py-4 flex-col gap-2 bg-primary hover:bg-primary/90"
              onClick={() => onNavigate('deposit')}
            >
              <Upload className="w-5 h-5" />
              <span>Déposer une figurine</span>
            </Button>
            <Button
              variant="outline"
              className="h-auto py-4 flex-col gap-2 border-primary/30"
              onClick={() => onNavigate('marketplace')}
            >
              <Package className="w-5 h-5" />
              <span>Marketplace</span>
            </Button>
            <Button variant="outline" className="h-auto py-4 flex-col gap-2">
              <Download className="w-5 h-5" />
              <span>Retirer un actif</span>
            </Button>
            <Button
              variant="outline"
              className="h-auto py-4 flex-col gap-2"
              onClick={() => onNavigate('wallet')}
            >
              <Wallet className="w-5 h-5" />
              <span>Wallet</span>
            </Button>
          </div>
        </Card>

        <div className="grid lg:grid-cols-3 gap-8">
          <div className="lg:col-span-2">
            <Card className="p-6 bg-card border-border">
              <div className="flex items-center justify-between mb-6">
                <h2 className="text-2xl">Mes demandes de tokenisation</h2>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={fetchTokenizations}
                  disabled={tokenizationsLoading}
                  className="gap-2"
                >
                  <RefreshCw className={`w-4 h-4 ${tokenizationsLoading ? 'animate-spin' : ''}`} />
                  Rafraîchir
                </Button>
              </div>
              {tokenizations.length > 0 ? (
                <div className="space-y-4">
                  {tokenizations.map((req) => {
                    const id = req.ID ?? (req as unknown as { id?: number }).id;
                    const name = req.Name ?? (req as unknown as { name?: string }).name;
                    const status = req.Status ?? (req as unknown as { status?: string }).status;
                    const createdAt = req.CreatedAt ?? (req as unknown as { created_at?: string }).created_at;
                    return (
                      <Card
                        key={id}
                        className="p-4 bg-secondary/30 border-border hover:border-primary/50 cursor-pointer"
                        onClick={() => onNavigate('dashboard')}
                      >
                        <div className="flex justify-between items-start">
                          <div>
                            <h3 className="font-semibold">{name}</h3>
                            <p className="text-sm text-muted-foreground mt-1">
                              {statusLabel[status] ?? status}
                            </p>
                            {createdAt && (
                              <p className="text-xs text-muted-foreground mt-1">
                                {new Date(createdAt).toLocaleDateString('fr-FR')}
                              </p>
                            )}
                          </div>
                        </div>
                      </Card>
                    );
                  })}
                </div>
              ) : (
                <div className="text-center py-12 text-muted-foreground">
                  <Package className="w-12 h-12 mx-auto mb-3 opacity-50" />
                  <p className="mb-4">Aucune demande pour le moment</p>
                  <Button onClick={() => onNavigate('deposit')}>
                    Déposer une figurine
                  </Button>
                </div>
              )}
            </Card>
          </div>

          <div>
            <Card className="p-6 bg-card border-border">
              <h2 className="text-xl mb-6">Annonces en vedette</h2>
              <div className="space-y-4">
                {featuredListings.length > 0 ? (
                  featuredListings.map((l) => (
                    <Card
                      key={`${l.ChainID}-${l.ListingID}`}
                      className="p-4 bg-secondary/30 border-border cursor-pointer hover:border-primary/50 transition-colors"
                      onClick={() => onNavigate('asset-detail', `listing-${l.ChainID}-${l.ListingID}`)}
                    >
                      <div className="font-mono text-sm text-muted-foreground">Token #{l.TokenID}</div>
                      <div className="mt-2 font-semibold">{l.PriceWat} WAT</div>
                      <div className="mt-1 text-xs text-muted-foreground truncate">
                        Vendeur: {l.Seller.slice(0, 10)}…
                      </div>
                    </Card>
                  ))
                ) : (
                  <p className="text-sm text-muted-foreground">Aucune annonce pour le moment.</p>
                )}
              </div>
              <Button
                variant="ghost"
                className="w-full mt-4"
                onClick={() => onNavigate('marketplace')}
              >
                Voir le marketplace
              </Button>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}
