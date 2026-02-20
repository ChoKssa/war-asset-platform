import { useEffect, useState } from 'react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Shield, Package, CheckCircle, Lock, TrendingUp, FileCheck, ArrowRight, Verified } from 'lucide-react';
import { useAuth } from '@/contexts/AuthContext';
import * as api from '@/lib/api';
import type { MarketplaceListingDto } from '@/lib/api-types';

interface LandingPageProps {
  onNavigate: (page: string, figurineId?: string) => void;
}

export function LandingPage({ onNavigate }: LandingPageProps) {
  const { isAuthenticated } = useAuth();
  const [featuredListings, setFeaturedListings] = useState<MarketplaceListingDto[]>([]);
  const [listingsLoading, setListingsLoading] = useState(false);

  useEffect(() => {
    if (!isAuthenticated) {
      setFeaturedListings([]);
      return;
    }
    setListingsLoading(true);
    api.chain
      .get()
      .then((chain) => {
        const chainId = Number(chain.chain_id);
        if (Number.isNaN(chainId)) return;
        return api.marketplace.getListings({
          chain_id: chainId,
          status: 'active',
          limit: 4,
          sort: 'created_desc',
        });
      })
      .then((res) => (res ? setFeaturedListings(res.listings ?? []) : undefined))
      .catch(() => setFeaturedListings([]))
      .finally(() => setListingsLoading(false));
  }, [isAuthenticated]);
  return (
    <div className="min-h-screen">
      {/* Hero Section */}
      <section className="relative overflow-hidden border-b border-border">
        <div className="absolute inset-0 bg-gradient-to-br from-primary/5 via-transparent to-transparent" />
        <div className="container mx-auto px-6 py-24 lg:py-32 relative">
          <div className="max-w-4xl mx-auto text-center space-y-8">
            <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-primary/10 border border-primary/30 text-primary mb-4">
              <Shield className="w-4 h-4" />
              <span>Tokenisation sécurisée d’actifs physiques</span>
            </div>
            
            <h1 className="text-5xl lg:text-6xl leading-tight">
              Possédez, échangez et collectionnez{' '}
              <span className="text-primary">vos figurines physiques</span>{' '}
              à l’ère du numérique
            </h1>
            
            <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
              Envoyez vos figurines en stockage sécurisé, recevez un token numérique prouvant la propriété
              et échangez sur notre marketplace — vos pièces restent en coffre.
            </p>
            
            <div className="flex flex-col sm:flex-row items-center justify-center gap-4 pt-4">
              <Button
                size="lg"
                className="bg-primary hover:bg-primary/90 text-primary-foreground gap-2 px-8"
                onClick={() => onNavigate('deposit')}
              >
                <Package className="w-5 h-5" />
                Déposer ma première figurine
              </Button>
              <Button
                size="lg"
                variant="outline"
                className="border-primary/30 hover:border-primary/50 gap-2 px-8"
                onClick={() => onNavigate('marketplace')}
              >
                <TrendingUp className="w-5 h-5" />
                Explorer le marketplace
              </Button>
            </div>
            
            <div className="flex items-center justify-center gap-8 pt-8 text-sm text-muted-foreground">
              <div className="flex items-center gap-2">
                <Lock className="w-4 h-4 text-primary" />
                <span>Sécurité de niveau bancaire</span>
              </div>
              <div className="flex items-center gap-2">
                <Verified className="w-4 h-4 text-primary" />
                <span>Actifs authentifiés</span>
              </div>
              <div className="flex items-center gap-2">
                <Shield className="w-4 h-4 text-primary" />
                <span>Vérifié blockchain</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Comment ça marche */}
      <section className="py-24 border-b border-border">
        <div className="container mx-auto px-6">
          <div className="text-center mb-16">
            <h2 className="text-4xl mb-4">Comment ça marche</h2>
            <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
              Un processus simple et sécurisé, de l’actif physique à la propriété numérique
            </p>
          </div>
          
          <div className="grid md:grid-cols-2 lg:grid-cols-4 gap-6">
            <Card className="p-6 bg-card border-border hover:border-primary/50 transition-all">
              <div className="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center mb-4">
                <Package className="w-6 h-6 text-primary" />
              </div>
              <h3 className="mb-2">1. Envoyez votre figurine</h3>
              <p className="text-muted-foreground">
                Emballez et envoyez votre miniature à notre entrepôt certifié, avec assurance complète.
              </p>
            </Card>
            
            <Card className="p-6 bg-card border-border hover:border-primary/50 transition-all">
              <div className="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center mb-4">
                <FileCheck className="w-6 h-6 text-primary" />
              </div>
              <h3 className="mb-2">2. Vérification experte</h3>
              <p className="text-muted-foreground">
                Nos spécialistes authentifient la miniature, évaluent l’état et documentent chaque détail avec des photos professionnelles.
              </p>
            </Card>
            
            <Card className="p-6 bg-card border-border hover:border-primary/50 transition-all">
              <div className="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center mb-4">
                <Shield className="w-6 h-6 text-primary" />
              </div>
              <h3 className="mb-2">3. Création du token</h3>
              <p className="text-muted-foreground">
                Un token numérique unique est créé sur la blockchain, représentant la propriété vérifiée de votre actif physique.
              </p>
            </Card>
            
            <Card className="p-6 bg-card border-border hover:border-primary/50 transition-all">
              <div className="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center mb-4">
                <TrendingUp className="w-6 h-6 text-primary" />
              </div>
              <h3 className="mb-2">4. Vendez ou conservez</h3>
              <p className="text-muted-foreground">
                Mettez votre token en vente, échangez avec d’autres collectionneurs ou conservez-le pendant que la miniature reste en stockage sécurisé.
              </p>
            </Card>
          </div>
        </div>
      </section>

      {/* Confiance et transparence */}
      <section className="py-24 bg-secondary/30 border-b border-border">
        <div className="container mx-auto px-6">
          <div className="text-center mb-16">
            <h2 className="text-4xl mb-4">Confiance et transparence</h2>
            <p className="text-xl text-muted-foreground max-w-2xl mx-auto">
              Vos pièces méritent le plus haut niveau de protection et d’authenticité
            </p>
          </div>
          
          <div className="grid md:grid-cols-3 gap-8 max-w-5xl mx-auto">
            <div className="text-center space-y-3">
              <div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mx-auto mb-4">
                <Lock className="w-8 h-8 text-primary" />
              </div>
              <h3>Stockage sécurisé</h3>
              <p className="text-muted-foreground">
                Entrepôts assurés, climatisés, surveillés 24h/24 et accès restreint.
              </p>
            </div>
            
            <div className="text-center space-y-3">
              <div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mx-auto mb-4">
                <CheckCircle className="w-8 h-8 text-primary" />
              </div>
              <h3>Authentification experte</h3>
              <p className="text-muted-foreground">
                Des spécialistes certifiés vérifient l’authenticité, l’état et la rareté de chaque miniature.
              </p>
            </div>
            
            <div className="text-center space-y-3">
              <div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mx-auto mb-4">
                <Shield className="w-8 h-8 text-primary" />
              </div>
              <h3>Preuve blockchain</h3>
              <p className="text-muted-foreground">
                Historique de propriété et des transactions immuable sur la blockchain.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* Featured Marketplace */}
      <section className="py-24">
        <div className="container mx-auto px-6">
          <div className="flex items-center justify-between mb-12">
            <div>
              <h2 className="text-4xl mb-2">Annonces en vedette</h2>
              <p className="text-xl text-muted-foreground">
                Découvrez les miniatures authentifiées disponibles
              </p>
            </div>
            <Button
              variant="outline"
              className="border-primary/30 hover:border-primary/50 gap-2"
              onClick={() => onNavigate('marketplace')}
            >
              Voir tout
              <ArrowRight className="w-4 h-4" />
            </Button>
          </div>

          {!isAuthenticated ? (
            <Card className="p-12 text-center bg-secondary/30 border-border">
              <p className="text-lg text-muted-foreground mb-4">
                Connectez-vous pour voir les annonces en vedette.
              </p>
              <Button
                className="gap-2"
                onClick={() => onNavigate('auth')}
              >
                Se connecter
              </Button>
            </Card>
          ) : listingsLoading ? (
            <p className="text-muted-foreground">Chargement…</p>
          ) : featuredListings.length > 0 ? (
            <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-6">
              {featuredListings.map((l) => (
                <Card
                  key={`${l.ChainID}-${l.ListingID}`}
                  className="p-4 bg-card border-border cursor-pointer hover:border-primary/50 transition-all"
                  onClick={() => onNavigate('asset-detail', `listing-${l.ChainID}-${l.ListingID}`)}
                >
                  <div className="font-mono text-sm text-muted-foreground">Token #{l.TokenID}</div>
                  <div className="mt-2 font-semibold text-lg">{l.PriceWat} WAT</div>
                  <div className="mt-1 text-xs text-muted-foreground truncate">
                    Vendeur: {l.Seller.slice(0, 10)}…
                  </div>
                </Card>
              ))}
            </div>
          ) : (
            <Card className="p-12 text-center bg-secondary/30 border-border">
              <p className="text-muted-foreground">Aucune annonce pour le moment.</p>
              <Button variant="outline" className="mt-4" onClick={() => onNavigate('marketplace')}>
                Voir le marketplace
              </Button>
            </Card>
          )}
        </div>
      </section>

      {/* CTA */}
      <section className="py-24 border-t border-border">
        <div className="container mx-auto px-6">
          <Card className="p-12 bg-gradient-to-br from-primary/5 to-transparent border-primary/30">
            <div className="max-w-3xl mx-auto text-center space-y-6">
              <h2 className="text-4xl">Prêt à tokeniser votre collection ?</h2>
              <p className="text-xl text-muted-foreground">
                Rejoignez les collectionneurs qui font confiance à WarAsset pour stocker et échanger leurs figurines en toute sécurité.
              </p>
              <div className="flex flex-col sm:flex-row items-center justify-center gap-4 pt-4">
                <Button
                  size="lg"
                  className="bg-primary hover:bg-primary/90 text-primary-foreground gap-2 px-8"
                  onClick={() => onNavigate('deposit')}
                >
                  Commencer à déposer
                  <ArrowRight className="w-5 h-5" />
                </Button>
                <Button
                  size="lg"
                  variant="outline"
                  className="border-primary/30 hover:border-primary/50"
                  onClick={() => onNavigate('marketplace')}
                >
                  Parcourir le marketplace
                </Button>
              </div>
            </div>
          </Card>
        </div>
      </section>
    </div>
  );
}
