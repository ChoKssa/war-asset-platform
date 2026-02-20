import React, { useState, useEffect, useRef } from 'react';
import { Button } from './ui/button';
import { Card } from './ui/card';
import { Input } from './ui/input';
import { Label } from './ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from './ui/tabs';
import { Mail, Wallet, Shield, CheckCircle, Clock } from 'lucide-react';
import { toast } from 'sonner';
import * as api from '../lib/api';
import type { ApiUser } from '../lib/api-types';

interface AuthPageProps {
  onAuthSuccess: (token: string, user: ApiUser, walletAddress?: string) => void;
}

export function AuthPage({ onAuthSuccess }: AuthPageProps) {
  const [activeTab, setActiveTab] = useState<'login' | 'register'>('login');

  // Register state
  const [registerEmail, setRegisterEmail] = useState('');
  const [registerEmailConfirm, setRegisterEmailConfirm] = useState('');
  const [registerFirstName, setRegisterFirstName] = useState('');
  const [registerLastName, setRegisterLastName] = useState('');
  const [isWalletConnected, setIsWalletConnected] = useState(false);
  const [registerWalletAddress, setRegisterWalletAddress] = useState<string | null>(null);
  const [registerCodeSent, setRegisterCodeSent] = useState(false);
  const [registerOtp, setRegisterOtp] = useState('');

  // Login state
  const [loginEmail, setLoginEmail] = useState('');
  const [codeSent, setCodeSent] = useState(false);
  const [verificationCode, setVerificationCode] = useState('');
  const [codeExpiry, setCodeExpiry] = useState<Date | null>(null);
  const [timeRemaining, setTimeRemaining] = useState<number>(0);
  const [loading, setLoading] = useState(false);

  const registerOtpSectionRef = useRef<HTMLDivElement>(null);
  const loginOtpSectionRef = useRef<HTMLDivElement>(null);

  // Scroll vers le champ code quand il s'affiche (inscription)
  useEffect(() => {
    if (registerCodeSent && registerOtpSectionRef.current) {
      registerOtpSectionRef.current.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }
  }, [registerCodeSent]);

  // Scroll vers le champ code quand il s'affiche (connexion)
  useEffect(() => {
    if (codeSent && loginOtpSectionRef.current) {
      loginOtpSectionRef.current.scrollIntoView({ behavior: 'smooth', block: 'center' });
    }
  }, [codeSent]);

  // Timer pour le code de vérification
  useEffect(() => {
    if (codeExpiry) {
      const interval = setInterval(() => {
        const now = new Date();
        const diff = Math.max(0, Math.floor((codeExpiry.getTime() - now.getTime()) / 1000));
        setTimeRemaining(diff);
        if (diff === 0) {
          setCodeExpiry(null);
          toast.error('Le code a expiré. Demandez-en un nouveau.');
          setCodeSent(false);
          setVerificationCode('');
        }
      }, 1000);
      return () => clearInterval(interval);
    }
  }, [codeExpiry]);

  const formatTime = (seconds: number) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

  const handleConnectWallet = async () => {
    try {
      if (typeof window.ethereum !== 'undefined') {
        const accounts = await window.ethereum.request({ method: 'eth_requestAccounts' });
        setRegisterWalletAddress(accounts[0]);
        setIsWalletConnected(true);
        toast.success('Portefeuille connecté');
      } else {
        const mockAddress = '0x' + Array.from({ length: 40 }, () =>
          Math.floor(Math.random() * 16).toString(16)
        ).join('');
        setRegisterWalletAddress(mockAddress);
        setIsWalletConnected(true);
        toast.success('Portefeuille connecté (démo)');
      }
    } catch (err) {
      toast.error('Erreur connexion portefeuille');
      console.error(err);
    }
  };

  const handleRegisterRequestOtp = async () => {
    if (!registerEmail || registerEmail !== registerEmailConfirm) {
      toast.error('Veuillez remplir et confirmer l’email');
      return;
    }
    if (!emailRegex.test(registerEmail)) {
      toast.error('Adresse email invalide');
      return;
    }
    setLoading(true);
    try {
      await api.auth.otpRequest({
        email: registerEmail,
        first_name: registerFirstName || undefined,
        last_name: registerLastName || undefined,
      });
      setRegisterCodeSent(true);
      toast.success(`Code envoyé à ${registerEmail}`);
      const expiry = new Date();
      expiry.setMinutes(expiry.getMinutes() + 10);
      setCodeExpiry(expiry);
      setTimeRemaining(600);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Erreur lors de l’envoi du code';
      toast.error(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleRegisterVerify = async () => {
    if (registerOtp.length !== 6) {
      toast.error('Code à 6 chiffres requis');
      return;
    }
    setLoading(true);
    try {
      const res = await api.auth.otpVerify({ email: registerEmail, otp: registerOtp });
      toast.success('Inscription réussie');
      onAuthSuccess(res.token, res.user, registerWalletAddress ?? undefined);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Code invalide ou expiré';
      toast.error(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleSendLoginCode = async () => {
    if (!loginEmail) {
      toast.error('Veuillez entrer votre email');
      return;
    }
    if (!emailRegex.test(loginEmail)) {
      toast.error('Adresse email invalide');
      return;
    }
    setLoading(true);
    try {
      await api.auth.otpRequest({ email: loginEmail });
      setCodeSent(true);
      toast.success(`Code envoyé à ${loginEmail}`);
      const expiry = new Date();
      expiry.setMinutes(expiry.getMinutes() + 10);
      setCodeExpiry(expiry);
      setTimeRemaining(600);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Erreur lors de l’envoi du code';
      toast.error(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleLoginVerify = async () => {
    if (verificationCode.length !== 6) {
      toast.error('Code à 6 chiffres requis');
      return;
    }
    setLoading(true);
    try {
      const res = await api.auth.otpVerify({ email: loginEmail, otp: verificationCode });
      toast.success('Connexion réussie');
      onAuthSuccess(res.token, res.user);
    } catch (e: unknown) {
      const msg = e instanceof api.ApiError ? e.message : 'Code invalide ou expiré';
      toast.error(msg);
    } finally {
      setLoading(false);
    }
  };

  const handleResendCode = () => {
    setCodeSent(false);
    setVerificationCode('');
    setCodeExpiry(null);
    if (activeTab === 'login') handleSendLoginCode();
    else handleRegisterRequestOtp();
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-background py-12 px-6">
      <div className="w-full max-w-md">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 rounded-full bg-primary/10 mb-4">
            <Shield className="w-8 h-8 text-primary" />
          </div>
          <h1 className="text-3xl font-bold mb-2">WarAsset</h1>
          <p className="text-muted-foreground">Connectez-vous pour accéder à votre compte</p>
        </div>

        <Card className="p-6 bg-card border-border">
          <Tabs
            value={activeTab}
            onValueChange={(v) => {
              setActiveTab(v as 'login' | 'register');
              setCodeSent(false);
              setVerificationCode('');
              setRegisterCodeSent(false);
              setRegisterOtp('');
              setCodeExpiry(null);
            }}
          >
            <TabsList className="grid w-full grid-cols-2 mb-6">
              <TabsTrigger value="login">Connexion</TabsTrigger>
              <TabsTrigger value="register">Inscription</TabsTrigger>
            </TabsList>

            {/* Inscription */}
            <TabsContent value="register" className="space-y-4">
              <div>
                <Label htmlFor="reg-first">Prénom</Label>
                <Input
                  id="reg-first"
                  value={registerFirstName}
                  onChange={(e) => setRegisterFirstName(e.target.value)}
                  className="mt-1.5"
                  placeholder="Jean"
                />
              </div>
              <div>
                <Label htmlFor="reg-last">Nom</Label>
                <Input
                  id="reg-last"
                  value={registerLastName}
                  onChange={(e) => setRegisterLastName(e.target.value)}
                  className="mt-1.5"
                  placeholder="Dupont"
                />
              </div>
              <div>
                <Label htmlFor="reg-email">Email *</Label>
                <Input
                  id="reg-email"
                  type="email"
                  value={registerEmail}
                  onChange={(e) => setRegisterEmail(e.target.value)}
                  disabled={registerCodeSent}
                  className="mt-1.5"
                  placeholder="votre@email.com"
                />
              </div>
              <div>
                <Label htmlFor="reg-email-confirm">Confirmer l’email *</Label>
                <Input
                  id="reg-email-confirm"
                  type="email"
                  value={registerEmailConfirm}
                  onChange={(e) => setRegisterEmailConfirm(e.target.value)}
                  disabled={registerCodeSent}
                  className="mt-1.5"
                  placeholder="votre@email.com"
                />
              </div>
              <div>
                <Label>Portefeuille (optionnel)</Label>
                {!isWalletConnected ? (
                  <Button type="button" onClick={handleConnectWallet} className="w-full mt-1.5 gap-2">
                    <Wallet className="w-4 h-4" />
                    Connecter un portefeuille
                  </Button>
                ) : (
                  <div className="mt-1.5 p-3 rounded-lg bg-primary/10 border border-primary/30 flex items-center justify-between">
                    <span className="text-sm font-mono truncate">
                      {registerWalletAddress?.slice(0, 6)}...{registerWalletAddress?.slice(-4)}
                    </span>
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        setIsWalletConnected(false);
                        setRegisterWalletAddress(null);
                      }}
                    >
                      Déconnecter
                    </Button>
                  </div>
                )}
              </div>

              {!registerCodeSent ? (
                <Button
                  onClick={handleRegisterRequestOtp}
                  disabled={loading || !registerEmail || registerEmail !== registerEmailConfirm}
                  className="w-full mt-4"
                >
                  {loading ? 'Envoi…' : 'Envoyer le code par email'}
                </Button>
              ) : (
                <div ref={registerOtpSectionRef} className="space-y-4 pt-2">
                  <p className="text-sm font-medium text-primary">
                    Un code à 6 chiffres a été envoyé à <strong>{registerEmail}</strong>. Entrez-le ci-dessous.
                  </p>
                  <div className="p-4 rounded-lg bg-primary/10 border border-primary/30">
                    {timeRemaining > 0 && (
                      <p className="text-sm flex items-center gap-2">
                        <Clock className="w-4 h-4" />
                        Code valide pendant: {formatTime(timeRemaining)}
                      </p>
                    )}
                  </div>
                  <div>
                    <Label className="text-base" htmlFor="register-otp">Code reçu par email *</Label>
                    <Input
                      id="register-otp"
                      type="text"
                      inputMode="numeric"
                      autoComplete="one-time-code"
                      maxLength={6}
                      value={registerOtp}
                      onChange={(e) => setRegisterOtp(e.target.value.replace(/\D/g, '').slice(0, 6))}
                      placeholder="000000"
                      className="mt-2 text-center text-2xl tracking-[0.5em] font-mono w-full max-w-[12rem] mx-auto"
                    />
                  </div>
                  <div className="flex gap-2">
                    <Button variant="outline" onClick={handleResendCode} className="flex-1">
                      Renvoyer le code
                    </Button>
                    <Button
                      onClick={handleRegisterVerify}
                      disabled={loading || registerOtp.length !== 6}
                      className="flex-1"
                    >
                      {loading ? 'Vérification…' : 'Valider et s’inscrire'}
                    </Button>
                  </div>
                </div>
              )}
            </TabsContent>

            {/* Connexion */}
            <TabsContent value="login" className="space-y-4">
              <div>
                <Label htmlFor="login-email">Email *</Label>
                <Input
                  id="login-email"
                  type="email"
                  value={loginEmail}
                  onChange={(e) => setLoginEmail(e.target.value)}
                  disabled={codeSent}
                  className="mt-1.5"
                  placeholder="votre@email.com"
                />
              </div>

              {!codeSent ? (
                <Button
                  onClick={handleSendLoginCode}
                  disabled={loading || !loginEmail}
                  className="w-full gap-2"
                >
                  <Mail className="w-4 h-4" />
                  {loading ? 'Envoi…' : 'Envoyer le code'}
                </Button>
              ) : (
                <div ref={loginOtpSectionRef} className="space-y-4 pt-2">
                  <p className="text-sm font-medium text-primary">
                    Un code à 6 chiffres a été envoyé à <strong>{loginEmail}</strong>. Entrez-le ci-dessous.
                  </p>
                  <div className="p-4 rounded-lg bg-primary/10 border border-primary/30">
                    {timeRemaining > 0 && (
                      <p className="text-sm flex items-center gap-2">
                        <Clock className="w-4 h-4" />
                        Code valide pendant: {formatTime(timeRemaining)}
                      </p>
                    )}
                  </div>
                  <div>
                    <Label className="text-base" htmlFor="login-otp">Code reçu par email *</Label>
                    <Input
                      id="login-otp"
                      type="text"
                      inputMode="numeric"
                      autoComplete="one-time-code"
                      maxLength={6}
                      value={verificationCode}
                      onChange={(e) => setVerificationCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
                      placeholder="000000"
                      className="mt-2 text-center text-2xl tracking-[0.5em] font-mono w-full max-w-[12rem] mx-auto"
                    />
                  </div>
                  <div className="flex gap-2">
                    <Button variant="outline" onClick={handleResendCode} className="flex-1">
                      Renvoyer le code
                    </Button>
                    <Button
                      onClick={handleLoginVerify}
                      disabled={loading || verificationCode.length !== 6}
                      className="flex-1 gap-2"
                    >
                      <CheckCircle className="w-4 h-4" />
                      {loading ? 'Vérification…' : 'Se connecter'}
                    </Button>
                  </div>
                </div>
              )}
            </TabsContent>
          </Tabs>
        </Card>
      </div>
    </div>
  );
}

declare global {
  interface Window {
    ethereum?: {
      request: (args: { method: string; params?: unknown[] }) => Promise<unknown>;
    };
  }
}
