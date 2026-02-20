import { useState, useEffect } from 'react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Textarea } from './ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select';
import { Progress } from './ui/progress';
import { CheckCircle, Upload, Package, Shield, ArrowLeft, ArrowRight } from 'lucide-react';
import { toast } from 'sonner';
import * as api from '../lib/api';
import type { WalletDto } from '../lib/api-types';
import { useAuth } from '../contexts/AuthContext';
import { isDemoToken } from '../lib/constants';

interface DepositFlowProps {
  onNavigate: (page: string) => void;
}

export function DepositFlow({ onNavigate }: DepositFlowProps) {
  const { token: authToken } = useAuth();
  const [currentStep, setCurrentStep] = useState(1);
  const [chainId, setChainId] = useState<number>(1);
  const [wallets, setWallets] = useState<WalletDto[]>([]);
  const [selectedWalletAddress, setSelectedWalletAddress] = useState<string>('');
  const [formData, setFormData] = useState({
    name: '',
    description: '',
    images: [] as File[],
    imageCids: [] as string[],
    shippingAddress: '',
  });
  const [submitting, setSubmitting] = useState(false);

  const steps = [
    { number: 1, title: 'Détails de la figurine', icon: Package },
    { number: 2, title: 'Photos', icon: Upload },
    { number: 3, title: 'Expédition', icon: Package },
    { number: 4, title: 'Confirmation', icon: CheckCircle },
  ];

  useEffect(() => {
    if (!authToken || isDemoToken(authToken)) return;
    api.chain
      .get()
      .then((info) => {
        const id = typeof info.chain_id === 'string' ? parseInt(info.chain_id, 10) : (info as { chain_id?: number }).chain_id;
        if (!isNaN(id)) setChainId(id);
      })
      .catch(() => {});
    api.me.wallets
      .list()
      .then((res) => {
        const list = res.wallets?.filter((w) => w.verified) ?? [];
        setWallets(list);
        setSelectedWalletAddress((prev) => {
          if (list.length && !prev) return list[0].address;
          if (list.some((w) => w.address === prev)) return prev;
          if (list.length) return list[0].address;
          return '';
        });
      })
      .catch(() => setWallets([]));
  }, [authToken]);

  // Recharger les portefeuilles à l’arrivée sur l’étape Récapitulatif (si l’utilisateur vient de lier un wallet)
  useEffect(() => {
    if (currentStep !== 4 || !authToken || isDemoToken(authToken)) return;
    api.me.wallets
      .list()
      .then((res) => {
        const list = res.wallets?.filter((w) => w.verified) ?? [];
        setWallets(list);
        setSelectedWalletAddress((prev) => {
          if (list.length && !prev) return list[0].address;
          if (list.some((w) => w.address === prev)) return prev;
          if (list.length) return list[0].address;
          return '';
        });
      })
      .catch(() => setWallets([]));
  }, [currentStep, authToken]);

  const progress = (currentStep / steps.length) * 100;

  const handleNext = () => {
    if (currentStep < steps.length) {
      setCurrentStep(currentStep + 1);
    } else {
      handleSubmit();
    }
  };

  const handleBack = () => {
    if (currentStep > 1) setCurrentStep(currentStep - 1);
  };

  const handleSubmit = async () => {
    if (!formData.name || !formData.description) {
      toast.error('Nom et description requis');
      return;
    }
    const verifiedWallets = wallets.filter((w) => w.verified);
    if (verifiedWallets.length === 0) {
      toast.error('Veuillez d’abord lier et vérifier un portefeuille (page Wallet).');
      return;
    }
    const wallet = verifiedWallets.find((w) => w.address === selectedWalletAddress) ?? verifiedWallets[0];
    let cids = formData.imageCids;
    if (formData.images.length > 0 && cids.length === 0) {
      setSubmitting(true);
      try {
        const res = await api.me.upload(formData.images);
        cids = res.cids ?? [];
      } catch (e: unknown) {
        const msg = e instanceof api.ApiError ? e.message : 'Erreur upload images';
        toast.error(msg);
        setSubmitting(false);
        return;
      }
      setSubmitting(false);
    }
    if (cids.length === 0) {
      toast.error('Au moins une photo est requise (upload en cours ou ajoutez des images).');
      return;
    }
    setSubmitting(true);
    try {
      await api.tokenization.create({
        chain_id: chainId,
        address: wallet.address,
        name: formData.name,
        description: formData.description,
        image_cids: cids,
      });
      toast.success('Demande de tokenisation envoyée. Vous recevrez les instructions par email.');
      setTimeout(() => onNavigate('dashboard'), 2000);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Erreur lors de l’envoi';
      toast.error(msg);
      setSubmitting(false);
    }
  };

  const isStepValid = () => {
    switch (currentStep) {
      case 1:
        return !!formData.name && !!formData.description;
      case 2:
        return formData.images.length > 0;
      case 3:
        return true;
      case 4:
        return wallets.some((w) => w.verified) && !!selectedWalletAddress;
      default:
        return true;
    }
  };

  return (
    <div className="min-h-screen py-8">
      <div className="container mx-auto px-6 max-w-4xl">
        <Button variant="ghost" className="mb-6 gap-2" onClick={() => onNavigate('dashboard')}>
          <ArrowLeft className="w-4 h-4" />
          Retour au tableau de bord
        </Button>

        <div className="mb-8">
          <h1 className="text-4xl mb-2">Dépôt de figurine</h1>
          <p className="text-xl text-muted-foreground">
            Tokenisez votre miniature en quelques étapes
          </p>
        </div>

        <div className="mb-8">
          <div className="flex items-center justify-between mb-4">
            {steps.map((step, idx) => (
              <div key={step.number} className="flex items-center flex-1">
                <div className="flex flex-col items-center">
                  <div
                    className={`w-10 h-10 rounded-full flex items-center justify-center border-2 transition-all ${
                      currentStep >= step.number
                        ? 'bg-primary border-primary text-primary-foreground'
                        : 'border-border text-muted-foreground'
                    }`}
                  >
                    {currentStep > step.number ? (
                      <CheckCircle className="w-5 h-5" />
                    ) : (
                      <step.icon className="w-5 h-5" />
                    )}
                  </div>
                  <span className="text-xs mt-2 text-center hidden sm:block">{step.title}</span>
                </div>
                {idx < steps.length - 1 && (
                  <div
                    className={`h-0.5 flex-1 mx-2 ${
                      currentStep > step.number ? 'bg-primary' : 'bg-border'
                    }`}
                  />
                )}
              </div>
            ))}
          </div>
          <Progress value={progress} className="h-2" />
        </div>

        <Card className="p-8 bg-card border-border mb-6">
          {currentStep === 1 && (
            <div className="space-y-6">
              <div>
                <h2 className="text-2xl mb-2">Détails de la figurine</h2>
                <p className="text-muted-foreground">
                  Nom et description pour le catalogage
                </p>
              </div>
              <div className="space-y-4">
                <div>
                  <Label htmlFor="name">Nom de la figurine *</Label>
                  <Input
                    id="name"
                    placeholder="ex. Commandant Elite"
                    value={formData.name}
                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                    className="mt-1.5"
                  />
                </div>
                <div>
                  <Label htmlFor="description">Description *</Label>
                  <Textarea
                    id="description"
                    placeholder="Système de jeu, armée, peinture, accessoires..."
                    value={formData.description}
                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                    className="mt-1.5 h-32"
                  />
                </div>
              </div>
            </div>
          )}

          {currentStep === 2 && (
            <div className="space-y-6">
              <div>
                <h2 className="text-2xl mb-2">Photos</h2>
                <p className="text-muted-foreground">
                  Au moins une photo (plusieurs angles recommandés)
                </p>
              </div>
              <div className="border-2 border-dashed border-border rounded-lg p-8 text-center">
                <input
                  type="file"
                  accept="image/*"
                  multiple
                  className="hidden"
                  id="file-upload"
                  onChange={(e) => {
                    const files = Array.from(e.target.files ?? []);
                    if (files.length) {
                      setFormData((prev) => ({ ...prev, images: files, imageCids: [] }));
                    }
                  }}
                />
                <label htmlFor="file-upload" className="cursor-pointer block">
                  <Upload className="w-12 h-12 mx-auto mb-4 text-muted-foreground" />
                  <p className="mb-2">Cliquez pour choisir des fichiers</p>
                  <p className="text-sm text-muted-foreground">PNG, JPG ou WEBP (max 10 Mo par fichier)</p>
                </label>
                {formData.images.length > 0 && (
                  <div className="mt-4 flex items-center justify-center gap-2 p-4 bg-primary/10 border border-primary/30 rounded-lg">
                    <CheckCircle className="w-5 h-5 text-primary" />
                    <span>{formData.images.length} photo(s) sélectionnée(s)</span>
                  </div>
                )}
              </div>
              <Card className="p-4 bg-secondary/30 border-border">
                <h4 className="mb-2 flex items-center gap-2">
                  <Shield className="w-4 h-4 text-primary" />
                  Recommandations
                </h4>
                <ul className="text-sm text-muted-foreground space-y-1 ml-6 list-disc">
                  <li>Bonne lumière, fond neutre</li>
                  <li>Vues face, dos et profil</li>
                  <li>Montrer les éventuels défauts</li>
                </ul>
              </Card>
            </div>
          )}

          {currentStep === 3 && (
            <div className="space-y-6">
              <div>
                <h2 className="text-2xl mb-2">Expédition</h2>
                <p className="text-muted-foreground">
                  Une étiquette prépayée vous sera envoyée par email.
                </p>
              </div>
              <div>
                <Label htmlFor="address">Adresse de retour (optionnel)</Label>
                <Textarea
                  id="address"
                  placeholder="Pour un retrait futur de la figurine"
                  value={formData.shippingAddress}
                  onChange={(e) => setFormData({ ...formData, shippingAddress: e.target.value })}
                  className="mt-1.5 h-24"
                />
              </div>
            </div>
          )}

          {currentStep === 4 && (
            <div className="space-y-6">
              <div className="text-center py-4">
                <h2 className="text-2xl mb-2">Récapitulatif</h2>
                <p className="text-muted-foreground">
                  Vérifiez les informations et choisissez le portefeuille à associer.
                </p>
              </div>
              <Card className="p-6 bg-secondary/30 border-border space-y-4">
                <div className="flex justify-between pb-3 border-b border-border">
                  <span className="text-muted-foreground">Nom</span>
                  <span>{formData.name}</span>
                </div>
                <div className="pb-3 border-b border-border">
                  <span className="text-muted-foreground block mb-1">Description</span>
                  <p className="text-sm">{formData.description}</p>
                </div>
                <div className="flex justify-between pb-3 border-b border-border">
                  <span className="text-muted-foreground">Photos</span>
                  <span>{formData.images.length}</span>
                </div>
                <div>
                  <Label className="block mb-2">Portefeuille vérifié *</Label>
                  <Select
                    value={selectedWalletAddress}
                    onValueChange={setSelectedWalletAddress}
                  >
                    <SelectTrigger className="bg-background border-border">
                      <SelectValue placeholder="Choisir un portefeuille" />
                    </SelectTrigger>
                    <SelectContent>
                      {wallets
                        .filter((w) => w.verified)
                        .map((w) => (
                          <SelectItem key={w.id} value={w.address}>
                            {w.address.slice(0, 8)}...{w.address.slice(-6)}
                          </SelectItem>
                        ))}
                    </SelectContent>
                  </Select>
                  {wallets.filter((w) => w.verified).length === 0 ? (
                    <p className="text-sm text-destructive mt-2">
                      Aucun portefeuille vérifié. Allez dans Wallet pour en lier un, puis revenez sur cette page (ou repassez par cette étape).
                    </p>
                  ) : (
                    <p className="text-xs text-muted-foreground mt-2">
                      Le NFT sera associé au portefeuille choisi.
                    </p>
                  )}
                </div>
              </Card>
            </div>
          )}
        </Card>

        <div className="flex justify-between">
          <Button
            variant="outline"
            onClick={handleBack}
            disabled={currentStep === 1}
            className="gap-2"
          >
            <ArrowLeft className="w-4 h-4" />
            Retour
          </Button>
          <Button
            onClick={handleNext}
            disabled={!isStepValid() || submitting}
            className="bg-primary hover:bg-primary/90 text-primary-foreground gap-2"
          >
            {currentStep === steps.length
              ? submitting
                ? 'Envoi…'
                : 'Envoyer la demande'
              : 'Suivant'}
            {currentStep < steps.length && <ArrowRight className="w-4 h-4" />}
          </Button>
        </div>
      </div>
    </div>
  );
}
