import { Wallet, Home, Store, User, Upload, ShieldCheck, LogOut, LogIn } from 'lucide-react';
import { Button } from './ui/button';
import { useAuth } from '../contexts/AuthContext';

interface NavigationProps {
  currentPage: string;
  onNavigate: (page: string, depositId?: string) => void;
}

export function Navigation({ currentPage, onNavigate }: NavigationProps) {
  const { isAuthenticated, email, walletAddress, logout, isAdmin } = useAuth();

  const handleLogout = () => {
    logout();
    onNavigate('landing');
  };

  return (
    <nav className="sticky top-0 z-50 border-b border-border bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/80">
      <div className="container mx-auto px-6 py-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-8">
            <button
              onClick={() => onNavigate('landing')}
              className="flex items-center gap-2 hover:opacity-80 transition-opacity"
            >
              <div className="w-8 h-8 bg-gradient-to-br from-primary to-primary/60 rounded flex items-center justify-center">
                <Shield className="w-5 h-5 text-primary-foreground" />
              </div>
              <span className="font-semibold">WarAsset</span>
            </button>
            
            <div className="hidden md:flex items-center gap-1">
              <Button
                variant={currentPage === 'landing' ? 'default' : 'ghost'}
                onClick={() => onNavigate('landing')}
                className="gap-2"
              >
                <Home className="w-4 h-4" />
                Accueil
              </Button>
              <Button
                variant={currentPage === 'marketplace' ? 'default' : 'ghost'}
                onClick={() => onNavigate('marketplace')}
                className="gap-2"
              >
                <Store className="w-4 h-4" />
                Marketplace
              </Button>
              {isAuthenticated && (
                <>
                  {isAdmin() ? (
                    <Button
                      variant={currentPage === 'admin' ? 'default' : 'ghost'}
                      onClick={() => onNavigate('admin')}
                      className="gap-2"
                    >
                      <ShieldCheck className="w-4 h-4" />
                      Admin
                    </Button>
                  ) : (
                    <>
                      <Button
                        variant={currentPage === 'dashboard' ? 'default' : 'ghost'}
                        onClick={() => onNavigate('dashboard')}
                        className="gap-2"
                      >
                        <User className="w-4 h-4" />
                        Tableau de bord
                      </Button>
                      <Button
                        variant={currentPage === 'deposit' ? 'default' : 'ghost'}
                        onClick={() => onNavigate('deposit')}
                        className="gap-2"
                      >
                        <Upload className="w-4 h-4" />
                        Déposer
                      </Button>
                    </>
                  )}
                </>
              )}
            </div>
          </div>
          
          <div className="flex items-center gap-3">
            {isAuthenticated ? (
              <>
                {!isAdmin() && (
                  <Button
                    variant="outline"
                    onClick={() => onNavigate('wallet')}
                    className="gap-2 border-primary/30 hover:border-primary/50"
                  >
                    <Wallet className="w-4 h-4" />
                    <span className="hidden sm:inline">Portefeuille</span>
                  </Button>
                )}
                <Button
                  className="gap-2 bg-primary hover:bg-primary/90 text-primary-foreground"
                  title={walletAddress ? walletAddress : email ? `${email} — Voir Wallet` : 'Compte'}
                  onClick={() => !isAdmin() && onNavigate('wallet')}
                >
                  <Wallet className="w-4 h-4" />
                  <span className="hidden sm:inline">
                    {walletAddress
                      ? `${walletAddress.slice(0, 6)}...${walletAddress.slice(-4)}`
                      : email
                        ? email.slice(0, 2) + '…'
                        : 'Compte'}
                  </span>
                </Button>
                <Button
                  variant="ghost"
                  onClick={handleLogout}
                  className="gap-2"
                  title={`Déconnecter ${email}`}
                >
                  <LogOut className="w-4 h-4" />
                  <span className="hidden sm:inline">Déconnexion</span>
                </Button>
              </>
            ) : (
              <Button
                onClick={() => onNavigate('auth')}
                className="gap-2 bg-primary hover:bg-primary/90 text-primary-foreground"
              >
                <LogIn className="w-4 h-4" />
                <span className="hidden sm:inline">Connexion</span>
              </Button>
            )}
          </div>
        </div>
      </div>
    </nav>
  );
}

function Shield({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
    </svg>
  );
}
