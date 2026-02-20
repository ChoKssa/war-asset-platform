import { useEffect, useState } from 'react';
import { Card } from './ui/card';
import { Button } from './ui/button';
import { Input } from './ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select';
import { Badge } from './ui/badge';
import { Eye, Package, Clock, CheckCircle, XCircle, ShieldBan } from 'lucide-react';
import * as api from '../lib/api';
import type { TokenizationRequestDto, TokenizationStatus } from '../lib/api-types';

interface AdminDashboardProps {
  onNavigate: (page: string, depositId?: string) => void;
}

const statusConfig: Record<string, { label: string; color: string; icon: typeof Clock }> = {
  submitted: { label: 'En attente', color: 'bg-gray-500', icon: Clock },
  processing: { label: 'En cours', color: 'bg-blue-500', icon: Package },
  mint_submitted: { label: 'Mint envoyé', color: 'bg-purple-500', icon: CheckCircle },
  rejected: { label: 'Rejeté', color: 'bg-red-500', icon: XCircle },
  failed: { label: 'Échoué', color: 'bg-red-600', icon: XCircle },
};

function getStatusDisplay(status: string) {
  return statusConfig[status] ?? { label: status, color: 'bg-gray-500', icon: Clock };
}

export function AdminDashboard({ onNavigate }: AdminDashboardProps) {
  const [statusFilter, setStatusFilter] = useState<TokenizationStatus | 'all'>('all');
  const [deposits, setDeposits] = useState<TokenizationRequestDto[]>([]);
  const [loading, setLoading] = useState(true);
  const [blacklistChainId, setBlacklistChainId] = useState('');
  const [blacklistAddress, setBlacklistAddress] = useState('');
  const [blacklistLoading, setBlacklistLoading] = useState(false);
  const [blacklistMessage, setBlacklistMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  useEffect(() => {
    api.admin.tokenizations
      .list({ status: statusFilter === 'all' ? undefined : statusFilter, limit: 100 })
      .then((list) => setDeposits(Array.isArray(list) ? list : []))
      .catch(() => setDeposits([]))
      .finally(() => setLoading(false));
  }, [statusFilter]);

  const filteredDeposits = deposits;

  const handleBlacklistWallet = async () => {
    const chainId = parseInt(blacklistChainId, 10);
    if (!Number.isFinite(chainId) || !blacklistAddress.trim()) {
      setBlacklistMessage({ type: 'error', text: 'Chaîne et adresse requis.' });
      return;
    }
    setBlacklistMessage(null);
    setBlacklistLoading(true);
    try {
      await api.admin.wallets.blacklist({ chain_id: chainId, address: blacklistAddress.trim() });
      setBlacklistMessage({ type: 'success', text: 'Portefeuille blacklisté.' });
      setBlacklistAddress('');
      setBlacklistChainId('');
    } catch (e: unknown) {
      const msg = (e as { body?: { message?: string }; message?: string })?.body?.message ?? (e as Error).message ?? 'Erreur';
      setBlacklistMessage({ type: 'error', text: String(msg) });
    } finally {
      setBlacklistLoading(false);
    }
  };

  const stats = {
    submitted: deposits.filter((d) => (d.Status ?? (d as unknown as { status?: string }).status) === 'submitted').length,
    processing: deposits.filter((d) => (d.Status ?? (d as unknown as { status?: string }).status) === 'processing').length,
    mint_submitted: deposits.filter((d) => (d.Status ?? (d as unknown as { status?: string }).status) === 'mint_submitted').length,
    rejected: deposits.filter((d) => (d.Status ?? (d as unknown as { status?: string }).status) === 'rejected').length,
    failed: deposits.filter((d) => (d.Status ?? (d as unknown as { status?: string }).status) === 'failed').length,
  };

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6 max-w-7xl">
        <div className="mb-8">
          <h1 className="text-4xl mb-2">Admin</h1>
          <p className="text-xl text-muted-foreground">
            Gérer les demandes de tokenisation
          </p>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4 mb-8">
          <Card className="p-4 bg-card border-border">
            <div className="text-sm text-muted-foreground mb-1">En attente</div>
            <div className="text-2xl font-bold">{stats.submitted}</div>
          </Card>
          <Card className="p-4 bg-card border-border">
            <div className="text-sm text-muted-foreground mb-1">En cours</div>
            <div className="text-2xl font-bold">{stats.processing}</div>
          </Card>
          <Card className="p-4 bg-card border-border">
            <div className="text-sm text-muted-foreground mb-1">Mint envoyé</div>
            <div className="text-2xl font-bold">{stats.mint_submitted}</div>
          </Card>
          <Card className="p-4 bg-card border-border">
            <div className="text-sm text-muted-foreground mb-1">Rejeté</div>
            <div className="text-2xl font-bold">{stats.rejected}</div>
          </Card>
          <Card className="p-4 bg-card border-border">
            <div className="text-sm text-muted-foreground mb-1">Échoué</div>
            <div className="text-2xl font-bold">{stats.failed}</div>
          </Card>
        </div>

        <Card className="p-6 mb-8 bg-card border-border">
          <div className="flex items-center gap-2 mb-4">
            <ShieldBan className="w-5 h-5" />
            <h2 className="text-lg font-semibold">Blacklister un portefeuille</h2>
          </div>
          <div className="flex flex-wrap items-end gap-4">
            <div>
              <label className="block text-sm text-muted-foreground mb-1">Chain ID</label>
              <Input
                type="number"
                placeholder="ex. 1"
                value={blacklistChainId}
                onChange={(e) => setBlacklistChainId(e.target.value)}
                className="w-32 bg-secondary border-border"
              />
            </div>
            <div className="flex-1 min-w-[200px]">
              <label className="block text-sm text-muted-foreground mb-1">Adresse</label>
              <Input
                placeholder="0x..."
                value={blacklistAddress}
                onChange={(e) => setBlacklistAddress(e.target.value)}
                className="bg-secondary border-border"
              />
            </div>
            <Button onClick={handleBlacklistWallet} disabled={blacklistLoading}>
              {blacklistLoading ? 'En cours…' : 'Blacklister'}
            </Button>
          </div>
          {blacklistMessage && (
            <p className={`mt-3 text-sm ${blacklistMessage.type === 'error' ? 'text-destructive' : 'text-green-600'}`}>
              {blacklistMessage.text}
            </p>
          )}
        </Card>

        <div className="mb-6 flex items-center gap-4">
          <Select
            value={statusFilter}
            onValueChange={(v) => setStatusFilter(v as TokenizationStatus | 'all')}
          >
            <SelectTrigger className="w-48 bg-secondary border-border">
              <SelectValue placeholder="Statut" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Tous</SelectItem>
              <SelectItem value="submitted">En attente</SelectItem>
              <SelectItem value="processing">En cours</SelectItem>
              <SelectItem value="mint_submitted">Mint envoyé</SelectItem>
              <SelectItem value="rejected">Rejeté</SelectItem>
              <SelectItem value="failed">Échoué</SelectItem>
            </SelectContent>
          </Select>
          <span className="text-sm text-muted-foreground">
            {filteredDeposits.length} demande(s)
          </span>
        </div>

        {loading ? (
          <Card className="p-12 text-center text-muted-foreground">Chargement…</Card>
        ) : (
          <div className="space-y-4">
            {filteredDeposits.map((deposit) => {
              const id = deposit.ID ?? (deposit as unknown as { id?: number }).id;
              const name = deposit.Name ?? (deposit as unknown as { name?: string }).name;
              const status = deposit.Status ?? (deposit as unknown as { status?: string }).status;
              const desc = deposit.Description ?? (deposit as unknown as { description?: string }).description;
              const createdAt = deposit.CreatedAt ?? (deposit as unknown as { created_at?: string }).created_at;
              const config = getStatusDisplay(status ?? '');
              const Icon = config.icon;
              return (
                <Card
                  key={id}
                  className="p-6 bg-card border-border hover:border-primary/50 transition-colors"
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center gap-3 mb-3">
                        <h3 className="text-xl font-semibold">{name}</h3>
                        <Badge className={`${config.color} text-white`}>
                          <Icon className="w-3 h-3 mr-1" />
                          {config.label}
                        </Badge>
                      </div>
                      {desc && (
                        <p className="text-sm text-muted-foreground mb-2 line-clamp-2">{desc}</p>
                      )}
                      {createdAt && (
                        <p className="text-sm text-muted-foreground">
                          Créé le {new Date(createdAt).toLocaleDateString('fr-FR')}
                        </p>
                      )}
                    </div>
                    <Button
                      className="gap-2 ml-4"
                      onClick={() => onNavigate('admin-deposit', undefined, String(id))}
                    >
                      <Eye className="w-4 h-4" />
                      Voir détails
                    </Button>
                  </div>
                </Card>
              );
            })}
            {filteredDeposits.length === 0 && (
              <Card className="p-12 text-center bg-secondary/30 border-border">
                <p className="text-xl text-muted-foreground">Aucune demande</p>
              </Card>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
