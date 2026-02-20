import React, { useState } from "react";
import { Navigation } from "./components/navigation";
import { LandingPage } from "./components/landing-page";
import { MarketplacePage } from "./components/marketplace-page";
import { AssetDetailPage } from "./components/asset-detail-page";
import { ListingDetailPage } from "./components/listing-detail-page";
import { DashboardPage } from "./components/dashboard-page";
import { DepositFlow } from "./components/deposit-flow";
import { WalletPage } from "./components/wallet-page";
import { AuthPage } from "./components/auth-page";
import { AdminDashboard } from "./components/admin-dashboard";
import { AdminDepositDetail } from "./components/admin-deposit-detail";
import { Toaster } from "./components/ui/sonner";
import { useAuth } from "./contexts/AuthContext";
import { mockFigurines, mockUser } from "./lib/mock-data";

type Page =
  | "landing"
  | "marketplace"
  | "asset-detail"
  | "dashboard"
  | "deposit"
  | "wallet"
  | "auth"
  | "admin"
  | "admin-deposit";

export default function App() {
  const { isAuthenticated, login, isAdmin } = useAuth();
  const [currentPage, setCurrentPage] =
    useState<Page>("landing");
  const [selectedFigurineId, setSelectedFigurineId] = useState<
    string | null
  >(null);
  const [selectedDepositId, setSelectedDepositId] = useState<string | null>(null);

  const handleNavigate = (
    page: string,
    figurineId?: string,
    depositId?: string,
  ) => {
    console.log('handleNavigate called:', { page, figurineId, depositId });
    setCurrentPage(page as Page);
    if (figurineId) {
      setSelectedFigurineId(figurineId);
    }
    if (depositId) {
      setSelectedDepositId(depositId);
      console.log('selectedDepositId set to:', depositId);
    } else if (page !== 'admin-deposit') {
      // Réinitialiser si on change de page (sauf si on va vers admin-deposit)
      setSelectedDepositId(null);
    }
    window.scrollTo({ top: 0, behavior: "smooth" });
  };

  const handleAuthSuccess = (
    token: string,
    user: { id: number; email: string; first_name: string; last_name: string; admin: boolean },
    walletAddress?: string
  ) => {
    login(token, user, walletAddress);
    if (user.admin) {
      setCurrentPage("admin");
    } else {
      setCurrentPage("dashboard");
    }
  };

  const selectedFigurine = selectedFigurineId
    ? mockFigurines.find((f) => f.id === selectedFigurineId) ||
      mockUser.ownedFigurines.find(
        (f) => f.id === selectedFigurineId,
      ) ||
      mockUser.listedFigurines.find(
        (f) => f.id === selectedFigurineId,
      )
    : null;

  // Protection des routes admin
  if ((currentPage === "admin" || currentPage === "admin-deposit") && (!isAuthenticated || !isAdmin())) {
    return (
      <div className="min-h-screen bg-background text-foreground dark">
        <AuthPage onAuthSuccess={handleAuthSuccess} />
        <Toaster position="top-right" />
      </div>
    );
  }

  // Afficher la page d'authentification si non connecté (sauf pages publiques)
  if (!isAuthenticated && currentPage !== "landing" && currentPage !== "marketplace" && currentPage !== "asset-detail" && currentPage !== "auth") {
    return (
      <div className="min-h-screen bg-background text-foreground dark">
        <AuthPage onAuthSuccess={handleAuthSuccess} />
        <Toaster position="top-right" />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-background text-foreground dark">
      <Navigation
        currentPage={currentPage}
        onNavigate={handleNavigate}
      />

      {currentPage === "auth" && (
        <AuthPage onAuthSuccess={handleAuthSuccess} />
      )}

      {currentPage === "landing" && (
        <LandingPage onNavigate={handleNavigate} />
      )}

      {currentPage === "marketplace" && (
        <MarketplacePage onNavigate={handleNavigate} />
      )}

      {currentPage === "asset-detail" && selectedFigurineId?.startsWith("listing-") && (
        <ListingDetailPage
          listingIdParam={selectedFigurineId}
          onNavigate={handleNavigate}
        />
      )}
      {currentPage === "asset-detail" && selectedFigurine && !selectedFigurineId?.startsWith("listing-") && (
        <AssetDetailPage
          figurine={selectedFigurine}
          onNavigate={handleNavigate}
        />
      )}

      {currentPage === "dashboard" && (
        <DashboardPage onNavigate={handleNavigate} />
      )}

      {currentPage === "deposit" && (
        <DepositFlow onNavigate={handleNavigate} />
      )}

      {currentPage === "wallet" && (
        <WalletPage onNavigate={handleNavigate} />
      )}

      {currentPage === "admin" && (
        <AdminDashboard onNavigate={handleNavigate} />
      )}

      {currentPage === "admin-deposit" && (
        <AdminDepositDetail
          depositId={selectedDepositId || ''}
          onNavigate={handleNavigate}
        />
      )}

      <Toaster position="top-right" />
    </div>
  );
}