import { useState } from 'react';
import { Figurine } from '@/types';
import { RarityBadge } from './rarity-badge';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Separator } from './ui/separator';
import { Badge } from './ui/badge';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from './ui/dialog';
import { ArrowLeft, ShoppingCart, Shield, Package, ExternalLink, CheckCircle, Copy, FileText } from 'lucide-react';
import { toast } from 'sonner@2.0.3';

interface AssetDetailPageProps {
  figurine: Figurine;
  onNavigate: (page: string) => void;
  onPurchase?: (figurineId: string) => void;
}

export function AssetDetailPage({ figurine, onNavigate, onPurchase }: AssetDetailPageProps) {
  const [selectedImage, setSelectedImage] = useState(0);
  const [isPurchasing, setIsPurchasing] = useState(false);

  // Mock gallery images (in production, these would come from the figurine data)
  const galleryImages = [
    figurine.imageUrl,
    figurine.imageUrl,
    figurine.imageUrl,
    figurine.imageUrl,
  ];

  const handlePurchase = () => {
    setIsPurchasing(true);
    setTimeout(() => {
      setIsPurchasing(false);
      toast.success('Achat réussi ! Le token a été transféré vers votre portefeuille.');
      if (onPurchase) onPurchase(figurine.id);
    }, 2000);
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
    toast.success('Copié dans le presse-papiers');
  };

  const conditionDescriptions: Record<string, string> = {
    'mint': 'Parfait état, comme neuf. Aucune trace d’usure.',
    'near-mint': 'Excellent état, traces de manipulation minimes.',
    'excellent': 'Très bon état, légère usure.',
    'good': 'Bon état avec usure visible.',
    'fair': 'État correct avec usure marquée.',
  };

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6">
        <Button
          variant="ghost"
          className="mb-6 gap-2"
          onClick={() => onNavigate('marketplace')}
        >
          <ArrowLeft className="w-4 h-4" />
          Retour au marketplace
        </Button>

        <div className="grid lg:grid-cols-2 gap-8 mb-12">
          {/* Image Gallery */}
          <div className="space-y-4">
            <Card className="overflow-hidden bg-secondary/30 border-border">
              <div className="aspect-square">
                <img
                  src={galleryImages[selectedImage]}
                  alt={figurine.name}
                  className="w-full h-full object-cover"
                />
              </div>
            </Card>
            
            <div className="grid grid-cols-4 gap-3">
              {galleryImages.map((img, idx) => (
                <button
                  key={idx}
                  onClick={() => setSelectedImage(idx)}
                  className={`aspect-square rounded-lg overflow-hidden border-2 transition-all ${
                    selectedImage === idx ? 'border-primary' : 'border-border hover:border-primary/50'
                  }`}
                >
                  <img src={img} alt={`Vue ${idx + 1}`} className="w-full h-full object-cover" />
                </button>
              ))}
            </div>
          </div>

          {/* Details and Purchase */}
          <div className="space-y-6">
            <div>
              <div className="flex items-start justify-between mb-3">
                <div className="flex-1">
                  <h1 className="text-4xl mb-2">{figurine.name}</h1>
                  <p className="text-xl text-muted-foreground">{figurine.faction}</p>
                </div>
                <RarityBadge rarity={figurine.rarity} className="text-base px-4 py-2" />
              </div>
              
              <div className="flex items-baseline gap-2 mb-6">
                <span className="text-4xl text-primary">{figurine.price.toLocaleString()}</span>
                <span className="text-xl text-muted-foreground">WAT</span>
              </div>
            </div>

            <Card className="p-6 bg-card border-primary/30">
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <span className="text-muted-foreground">Condition</span>
                  <Badge className="bg-primary/10 text-primary border-primary/30">
                    {figurine.condition.split('-').map(word => 
                      word.charAt(0).toUpperCase() + word.slice(1)
                    ).join(' ')}
                  </Badge>
                </div>
                
                <Separator />
                
                <div className="flex items-center justify-between">
                  <span className="text-muted-foreground">Token ID</span>
                  <div className="flex items-center gap-2">
                    <code className="text-primary">{figurine.tokenId}</code>
                    <button
                      onClick={() => copyToClipboard(figurine.tokenId || '')}
                      className="p-1 hover:bg-secondary rounded transition-colors"
                    >
                      <Copy className="w-4 h-4" />
                    </button>
                  </div>
                </div>
                
                <div className="flex items-center justify-between">
                  <span className="text-muted-foreground">Minted</span>
                  <span>{new Date(figurine.mintDate || '').toLocaleDateString()}</span>
                </div>
                
                <div className="flex items-center justify-between">
                  <span className="text-muted-foreground">Owner</span>
                  <code className="text-sm">{figurine.ownerAddress?.slice(0, 6)}...{figurine.ownerAddress?.slice(-4)}</code>
                </div>
              </div>
            </Card>

            <Dialog>
              <DialogTrigger asChild>
                <Button
                  size="lg"
                  className="w-full bg-primary hover:bg-primary/90 text-primary-foreground gap-2"
                  disabled={isPurchasing}
                >
                  <ShoppingCart className="w-5 h-5" />
                  {isPurchasing ? 'Processing...' : 'Purchase Now'}
                </Button>
              </DialogTrigger>
              <DialogContent className="bg-card border-border">
                <DialogHeader>
                  <DialogTitle>Confirm Purchase</DialogTitle>
                  <DialogDescription>
                    Review your purchase details before confirming
                  </DialogDescription>
                </DialogHeader>
                
                <div className="space-y-4 py-4">
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Item</span>
                    <span>{figurine.name}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Price</span>
                    <span className="text-primary">{figurine.price.toLocaleString()} WAT</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Platform Fee (2.5%)</span>
                    <span>{Math.round(figurine.price * 0.025).toLocaleString()} WAT</span>
                  </div>
                  <Separator />
                  <div className="flex justify-between">
                    <span>Total</span>
                    <span className="text-primary">{Math.round(figurine.price * 1.025).toLocaleString()} WAT</span>
                  </div>
                </div>
                
                <Button
                  onClick={handlePurchase}
                  className="w-full bg-primary hover:bg-primary/90"
                  disabled={isPurchasing}
                >
                  {isPurchasing ? 'Processing Transaction...' : 'Confirm Purchase'}
                </Button>
              </DialogContent>
            </Dialog>

            <div className="flex gap-3">
              <Button variant="outline" className="flex-1 gap-2">
                <Package className="w-4 h-4" />
                Faire une offre
              </Button>
              <Button variant="outline" className="flex-1 gap-2">
                <ExternalLink className="w-4 h-4" />
                Voir sur l’explorateur
              </Button>
            </div>
          </div>
        </div>

        {/* Description */}
        <Card className="p-6 mb-8 bg-card border-border">
          <h2 className="text-2xl mb-4">Description</h2>
          <p className="text-muted-foreground leading-relaxed mb-6">
            {figurine.description}
          </p>
          
          <div className="grid md:grid-cols-2 gap-6 pt-6 border-t border-border">
            <div className="flex gap-3">
              <CheckCircle className="w-5 h-5 text-primary mt-0.5" />
              <div>
                <h4 className="mb-1">Authenticité vérifiée</h4>
                <p className="text-sm text-muted-foreground">
                  Contrôlée et authentifiée par des spécialistes certifiés
                </p>
              </div>
            </div>
            
            <div className="flex gap-3">
              <Shield className="w-5 h-5 text-primary mt-0.5" />
              <div>
                <h4 className="mb-1">Stockage sécurisé</h4>
                <p className="text-sm text-muted-foreground">
                  Entrepôt climatisé avec assurance complète
                </p>
              </div>
            </div>
          </div>
        </Card>

        {/* Informations blockchain */}
        <Card className="p-6 mb-8 bg-card border-border">
          <h2 className="text-2xl mb-4">Informations blockchain</h2>
          
          <div className="space-y-4">
            <div className="flex items-center justify-between py-3 border-b border-border">
              <span className="text-muted-foreground">Adresse du contrat</span>
              <div className="flex items-center gap-2">
                <code className="text-sm">0x742d...35A97</code>
                <button className="p-1 hover:bg-secondary rounded transition-colors">
                  <Copy className="w-4 h-4" />
                </button>
              </div>
            </div>
            
            <div className="flex items-center justify-between py-3 border-b border-border">
              <span className="text-muted-foreground">Standard du token</span>
              <Badge variant="outline">ERC-721</Badge>
            </div>
            
            <div className="flex items-center justify-between py-3 border-b border-border">
              <span className="text-muted-foreground">Blockchain</span>
              <span>Ethereum</span>
            </div>
            
            <div className="flex items-center justify-between py-3">
              <span className="text-muted-foreground">Métadonnées</span>
              <Button variant="ghost" size="sm" className="gap-2">
                <FileText className="w-4 h-4" />
                Voir le JSON
              </Button>
            </div>
          </div>
        </Card>

        {/* Historique des transactions */}
        <Card className="p-6 bg-card border-border">
          <h2 className="text-2xl mb-4">Historique des transactions</h2>
          
          <div className="space-y-3">
            {figurine.transactionHistory?.map((tx) => (
              <div key={tx.id} className="flex items-center justify-between p-4 rounded-lg bg-secondary/30">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center">
                    {tx.type === 'mint' ? '🎨' : tx.type === 'sale' ? '💰' : '📦'}
                  </div>
                  <div>
                    <p className="font-medium capitalize">{tx.type}</p>
                    <p className="text-sm text-muted-foreground">
                      {new Date(tx.timestamp).toLocaleDateString()} at {new Date(tx.timestamp).toLocaleTimeString()}
                    </p>
                  </div>
                </div>
                
                <div className="text-right">
                  {tx.price && <p className="text-primary">{tx.price.toLocaleString()} WAT</p>}
                  <button className="text-sm text-muted-foreground hover:text-primary transition-colors flex items-center gap-1">
                    <ExternalLink className="w-3 h-3" />
                    Voir la TX
                  </button>
                </div>
              </div>
            ))}
            
            {(!figurine.transactionHistory || figurine.transactionHistory.length === 0) && (
              <p className="text-center text-muted-foreground py-8">Aucun historique de transaction</p>
            )}
          </div>
        </Card>
      </div>
    </div>
  );
}
