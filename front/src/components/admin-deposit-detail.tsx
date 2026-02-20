import { useState, useEffect } from 'react';
import { Card } from './ui/card';
import { Button } from './ui/button';
import { Textarea } from './ui/textarea';
import { Label } from './ui/label';
import { Badge } from './ui/badge';
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from './ui/alert-dialog';
import { ArrowLeft, CheckCircle, XCircle, Image as ImageIcon, Package } from 'lucide-react';
import { toast } from 'sonner';
import * as api from '../lib/api';
import type { TokenizationRequestDto } from '../lib/api-types';

interface AdminDepositDetailProps {
  depositId: string;
  onNavigate: (page: string, depositId?: string) => void;
}

const statusLabel: Record<string, string> = {
  submitted: 'En attente',
  processing: 'En cours',
  mint_submitted: 'Mint envoyé',
  rejected: 'Rejeté',
  failed: 'Échoué',
};

function blockExplorerTxUrl(chainId: number, txHash: string): string {
  const hash = txHash.startsWith('0x') ? txHash : `0x${txHash}`;
  switch (chainId) {
    case 1:
      return `https://etherscan.io/tx/${hash}`;
    case 8453:
      return `https://basescan.org/tx/${hash}`;
    case 11155111:
      return `https://sepolia.etherscan.io/tx/${hash}`;
    default:
      return `https://etherscan.io/tx/${hash}`;
  }
}

export function AdminDepositDetail({ depositId, onNavigate }: AdminDepositDetailProps) {
  const [tokenization, setTokenization] = useState<TokenizationRequestDto | null>(null);
  const [loading, setLoading] = useState(true);
  const [rejectionReason, setRejectionReason] = useState('');
  const [isProcessing, setIsProcessing] = useState(false);
  const [showRejectDialog, setShowRejectDialog] = useState(false);
  const [showApproveDialog, setShowApproveDialog] = useState(false);

  useEffect(() => {
    if (!depositId) {
      setLoading(false);
      return;
    }
    const id = parseInt(depositId, 10);
    if (isNaN(id)) {
      setLoading(false);
      return;
    }
    setLoading(true);
    api.admin.tokenizations
      .get(id)
      .then(setTokenization)
      .catch(() => setTokenization(null))
      .finally(() => setLoading(false));
  }, [depositId]);

  if (!depositId) {
    return (
      <div className="min-h-screen py-8">
        <div className="container mx-auto px-6">
          <Card className="p-12 text-center">
            <p className="text-xl text-muted-foreground">Aucun ID de demande</p>
            <Button onClick={() => onNavigate('admin')} className="mt-4">
              Retour
            </Button>
          </Card>
        </div>
      </div>
    );
  }

  if (loading) {
    return (
      <div className="min-h-screen py-8">
        <div className="container mx-auto px-6">
          <Card className="p-12 text-center text-muted-foreground">Chargement…</Card>
        </div>
      </div>
    );
  }

  if (!tokenization) {
    return (
      <div className="min-h-screen py-8">
        <div className="container mx-auto px-6">
          <Card className="p-12 text-center">
            <p className="text-xl text-muted-foreground mb-2">Demande introuvable</p>
            <p className="text-sm text-muted-foreground mb-4">ID: {depositId}</p>
            <Button onClick={() => onNavigate('admin')} className="mt-4">
              Retour
            </Button>
          </Card>
        </div>
      </div>
    );
  }

  const id = tokenization.ID ?? (tokenization as unknown as { id?: number }).id ?? 0;
  const name = tokenization.Name ?? (tokenization as unknown as { name?: string }).name ?? '';
  const description = tokenization.Description ?? (tokenization as unknown as { description?: string }).description ?? '';
  const status = tokenization.Status ?? (tokenization as unknown as { status?: string }).status ?? '';
  const chainId = tokenization.ChainID ?? (tokenization as unknown as { chain_id?: number }).chain_id ?? 1;
  const createdAt = tokenization.CreatedAt ?? (tokenization as unknown as { created_at?: string }).created_at;
  const rejectionReasonBackend = tokenization.RejectionReason ?? (tokenization as unknown as { rejection_reason?: string }).rejection_reason;
  const tokenId = tokenization.TokenID ?? (tokenization as unknown as { token_id?: string }).token_id;
  const mintTxHash = tokenization.MintTxHash ?? (tokenization as unknown as { mint_tx_hash?: string }).mint_tx_hash;
  const images = tokenization.TokenizationImages ?? (tokenization as unknown as { tokenization_images?: Array<{ Cid?: string; cid?: string }> }).tokenization_images ?? [];
  const walletAddress = tokenization.UserWallet?.Address ?? (tokenization.UserWallet as unknown as { address?: string })?.address ?? '';

  const canReview = status === 'submitted';

  const handleApprove = async () => {
    setShowApproveDialog(false);
    setIsProcessing(true);
    try {
      await api.admin.tokenizations.review(id, { accept: true });
      toast.success('Demande approuvée. Le traitement (mint) est en cours.');
      setTokenization((prev) => (prev ? { ...prev, Status: 'processing' as const } : null));
      setTimeout(() => onNavigate('admin'), 1500);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Erreur';
      toast.error(msg);
    } finally {
      setIsProcessing(false);
    }
  };

  const handleReject = async () => {
    if (!rejectionReason.trim()) {
      toast.error('Indiquez la raison du rejet');
      return;
    }
    setShowRejectDialog(false);
    setIsProcessing(true);
    try {
      await api.admin.tokenizations.review(id, { accept: false, rejection_reason: rejectionReason.trim() });
      toast.success('Demande rejetée');
      setTokenization((prev) => (prev ? { ...prev, Status: 'rejected' as const, RejectionReason: rejectionReason.trim() } : null));
      setTimeout(() => onNavigate('admin'), 1500);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Erreur';
      toast.error(msg);
    } finally {
      setIsProcessing(false);
    }
  };

  const gatewayBase = 'https://gateway.pinata.cloud';
  const imageUrls = images.map((img) => {
    const cid = img.Cid ?? img.cid ?? '';
    return cid ? `${gatewayBase}/ipfs/${cid}` : '';
  }).filter(Boolean);

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6 max-w-6xl">
        <div className="mb-6">
          <Button variant="ghost" onClick={() => onNavigate('admin')} className="mb-4 gap-2">
            <ArrowLeft className="w-4 h-4" />
            Retour
          </Button>
          <div className="flex items-center justify-between">
            <div>
              <h1 className="text-4xl mb-2">{name}</h1>
              <p className="text-xl text-muted-foreground">Détail de la demande</p>
            </div>
            <Badge
              className={
                status === 'mint_submitted'
                  ? 'bg-green-600 text-white'
                  : status === 'rejected' || status === 'failed'
                    ? 'bg-red-600 text-white'
                    : status === 'submitted'
                      ? 'bg-amber-600 text-white'
                      : 'bg-gray-500 text-white'
              }
            >
              {statusLabel[status] ?? status}
            </Badge>
          </div>
        </div>

        <div className="grid lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-6">
            <Card className="p-6 bg-card border-border">
              <h2 className="text-xl mb-4 flex items-center gap-2">
                <ImageIcon className="w-5 h-5" />
                Photos
              </h2>
              {imageUrls.length > 0 ? (
                <div className="grid grid-cols-2 gap-4">
                  {imageUrls.map((url, index) => (
                    <div key={index} className="aspect-square rounded-lg overflow-hidden bg-secondary">
                      <img src={url} alt={`Photo ${index + 1}`} className="w-full h-full object-cover" />
                    </div>
                  ))}
                </div>
              ) : (
                <div className="text-center py-12 text-muted-foreground">
                  <ImageIcon className="w-12 h-12 mx-auto mb-3 opacity-50" />
                  <p>Aucune photo</p>
                </div>
              )}
            </Card>

            <Card className="p-6 bg-card border-border">
              <h2 className="text-xl mb-4">Description</h2>
              <p className="text-muted-foreground">{description}</p>
            </Card>

            <Card className="p-6 bg-card border-border">
              <h2 className="text-xl mb-4">Infos</h2>
              <div className="grid md:grid-cols-2 gap-4">
                <div>
                  <p className="text-sm text-muted-foreground mb-1">Wallet</p>
                  <p className="font-mono text-sm break-all">{walletAddress}</p>
                </div>
                {createdAt && (
                  <div>
                    <p className="text-sm text-muted-foreground mb-1">Créé le</p>
                    <p>{new Date(createdAt).toLocaleString('fr-FR')}</p>
                  </div>
                )}
              </div>
            </Card>

            {status === 'rejected' && rejectionReasonBackend && (
              <Card className="p-6 bg-red-500/10 border-red-500/30">
                <h2 className="text-xl mb-2 text-red-500">Raison du rejet</h2>
                <p>{rejectionReasonBackend}</p>
              </Card>
            )}

            {(tokenId || mintTxHash) && (
              <Card className="p-6 bg-card border-border">
                <h2 className="text-xl mb-4">Blockchain</h2>
                <div className="space-y-3">
                  {tokenId && (
                    <div>
                      <p className="text-sm text-muted-foreground mb-1">Token ID</p>
                      <p className="font-mono">{tokenId}</p>
                    </div>
                  )}
                  {mintTxHash && (
                    <div>
                      <p className="text-sm text-muted-foreground mb-1">Transaction</p>
                      <a
                        href={blockExplorerTxUrl(chainId, mintTxHash)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="font-mono text-sm break-all text-primary hover:underline"
                      >
                        {mintTxHash.slice(0, 10)}…{mintTxHash.slice(-8)}
                      </a>
                      <p className="text-xs text-muted-foreground mt-1">Cliquer pour ouvrir l’explorateur</p>
                    </div>
                  )}
                </div>
              </Card>
            )}
          </div>

          <div>
            <Card className="p-6 bg-card border-border sticky top-24">
              <h3 className="text-lg mb-4">Actions</h3>
              {canReview && (
                <>
                  <AlertDialog open={showApproveDialog} onOpenChange={setShowApproveDialog}>
                    <AlertDialogTrigger asChild>
                      <Button
                        disabled={isProcessing}
                        className="w-full gap-2 mb-4 bg-green-600 hover:bg-green-700 text-white"
                        size="lg"
                      >
                        <CheckCircle className="w-5 h-5" />
                        Approuver la demande
                      </Button>
                    </AlertDialogTrigger>
                    <AlertDialogContent>
                      <AlertDialogHeader>
                        <AlertDialogTitle>Confirmer l’approbation</AlertDialogTitle>
                        <AlertDialogDescription>
                          La demande sera traitée et le token sera minté pour l’utilisateur.
                        </AlertDialogDescription>
                      </AlertDialogHeader>
                      <AlertDialogFooter>
                        <AlertDialogCancel>Annuler</AlertDialogCancel>
                        <AlertDialogAction onClick={handleApprove} className="bg-green-600 hover:bg-green-700">
                          Confirmer
                        </AlertDialogAction>
                      </AlertDialogFooter>
                    </AlertDialogContent>
                  </AlertDialog>

                  <div className="pt-4 border-t border-border">
                    <Label htmlFor="rejection-reason">Raison du rejet</Label>
                    <Textarea
                      id="rejection-reason"
                      value={rejectionReason}
                      onChange={(e) => setRejectionReason(e.target.value)}
                      placeholder="Optionnel si vous approuvez…"
                      className="mt-1.5 h-24"
                    />
                  </div>
                  <AlertDialog open={showRejectDialog} onOpenChange={setShowRejectDialog}>
                    <AlertDialogTrigger asChild>
                      <Button
                        disabled={isProcessing}
                        variant="destructive"
                        className="w-full gap-2 mt-4"
                      >
                        <XCircle className="w-4 h-4" />
                        Rejeter la demande
                      </Button>
                    </AlertDialogTrigger>
                    <AlertDialogContent>
                      <AlertDialogHeader>
                        <AlertDialogTitle>Confirmer le rejet</AlertDialogTitle>
                        <AlertDialogDescription>
                          {rejectionReason.trim()
                            ? `La demande sera rejetée. Raison: ${rejectionReason.trim()}`
                            : 'Indiquez une raison de rejet pour continuer.'}
                        </AlertDialogDescription>
                      </AlertDialogHeader>
                      <AlertDialogFooter>
                        <AlertDialogCancel>Annuler</AlertDialogCancel>
                        <AlertDialogAction
                          onClick={handleReject}
                          disabled={!rejectionReason.trim()}
                          className="bg-destructive hover:bg-destructive/90"
                        >
                          Rejeter
                        </AlertDialogAction>
                      </AlertDialogFooter>
                    </AlertDialogContent>
                  </AlertDialog>
                </>
              )}
              {!canReview && (
                <p className="text-sm text-muted-foreground">
                  Cette demande n’est plus en attente de revue (statut: {statusLabel[status] ?? status}).
                </p>
              )}
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}
