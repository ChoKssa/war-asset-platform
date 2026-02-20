import { Figurine } from '@/types';
import { RarityBadge } from './rarity-badge';
import { Shield, Eye } from 'lucide-react';
import { Card } from './ui/card';

interface FigurineCardProps {
  figurine: Figurine;
  onClick?: () => void;
  showStatus?: boolean;
}

const conditionLabels: Record<string, string> = {
  'mint': 'Neuf',
  'near-mint': 'Quasi neuf',
  'excellent': 'Excellent',
  'good': 'Bon',
  'fair': 'Correct',
};

export function FigurineCard({ figurine, onClick, showStatus = false }: FigurineCardProps) {
  return (
    <Card
      className="group overflow-hidden bg-card border-border hover:border-primary/50 transition-all duration-300 cursor-pointer"
      onClick={onClick}
    >
      <div className="relative aspect-square overflow-hidden bg-secondary/30">
        <img
          src={figurine.imageUrl}
          alt={figurine.name}
          className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110"
        />
        <div className="absolute top-3 left-3 flex gap-2">
          <RarityBadge rarity={figurine.rarity} />
        </div>
        {showStatus && figurine.status === 'listed' && (
          <div className="absolute top-3 right-3 bg-primary/90 text-primary-foreground px-2 py-1 rounded">
            En vente
          </div>
        )}
        <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/20 to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-300 flex items-end justify-center pb-6">
          <div className="flex items-center gap-2 text-white">
            <Eye className="w-4 h-4" />
            <span>Voir le détail</span>
          </div>
        </div>
      </div>
      
      <div className="p-4 space-y-3">
        <div>
          <h3 className="line-clamp-1 mb-1">{figurine.name}</h3>
          <p className="text-muted-foreground line-clamp-1">{figurine.faction}</p>
        </div>
        
        <div className="flex items-center justify-between pt-2 border-t border-border">
          <div className="flex items-center gap-1.5 text-muted-foreground">
            <Shield className="w-3.5 h-3.5" />
            <span className="text-sm">{conditionLabels[figurine.condition]}</span>
          </div>
          <div className="flex items-center gap-1">
            <span className="text-primary">{figurine.price.toLocaleString()}</span>
            <span className="text-muted-foreground">WAT</span>
          </div>
        </div>
      </div>
    </Card>
  );
}
