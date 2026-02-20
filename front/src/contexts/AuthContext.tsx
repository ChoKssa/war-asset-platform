import React, { createContext, useCallback, useContext, useEffect, useState, ReactNode } from 'react';
import * as api from '../lib/api';
import type { ApiUser } from '../lib/api-types';
import { isDemoToken } from '../lib/constants';

export type UserRole = 'user' | 'admin';

interface AuthContextType {
  isAuthenticated: boolean;
  token: string | null;
  user: ApiUser | null;
  email: string | null;
  walletAddress: string | null;
  role: UserRole | null;
  login: (token: string, user: ApiUser, walletAddress?: string) => void;
  logout: () => void;
  refreshUser: () => Promise<void>;
  isAdmin: () => boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(() => api.getStoredToken());
  const [user, setUser] = useState<ApiUser | null>(null);
  const [walletAddress, setWalletAddress] = useState<string | null>(null);
  const [initialized, setInitialized] = useState(false);

  const isAuthenticated = !!token;

  const email = user?.email ?? null;
  const role: UserRole | null = user ? (user.admin ? 'admin' : 'user') : null;

  const refreshUser = useCallback(async () => {
    const t = api.getStoredToken();
    if (!t) return;
    try {
      const res = await api.me.get();
      setUser(res.user);
      const walletsRes = await api.me.wallets.list().catch(() => ({ wallets: [] }));
      if (walletsRes.wallets?.length) {
        setWalletAddress(walletsRes.wallets[0].address ?? null);
      }
    } catch {
      api.removeStoredToken();
      setToken(null);
      setUser(null);
      setWalletAddress(null);
    }
  }, []);

  const login = useCallback(
    (newToken: string, newUser: ApiUser, address?: string) => {
      api.setStoredToken(newToken);
      setToken(newToken);
      setUser(newUser);
      setWalletAddress(address ?? null);
    },
    []
  );

  const logout = useCallback(() => {
    api.removeStoredToken();
    setToken(null);
    setUser(null);
    setWalletAddress(null);
  }, []);

  const isAdmin = useCallback(() => role === 'admin', [role]);

  useEffect(() => {
    if (!token) {
      setInitialized(true);
      return;
    }
    if (isDemoToken(token)) {
      setInitialized(true);
      return;
    }
    let cancelled = false;
    api.me
      .get()
      .then((res) => {
        if (!cancelled) {
          setUser(res.user);
          return api.me.wallets.list();
        }
      })
      .then((walletsRes) => {
        if (!cancelled && walletsRes?.wallets?.length) {
          setWalletAddress(walletsRes.wallets[0].address ?? null);
        }
      })
      .catch(() => {
        if (!cancelled) {
          api.removeStoredToken();
          setToken(null);
          setUser(null);
          setWalletAddress(null);
        }
      })
      .finally(() => {
        if (!cancelled) setInitialized(true);
      });
    return () => {
      cancelled = true;
    };
  }, [token]);

  return (
    <AuthContext.Provider
      value={{
        isAuthenticated,
        token,
        user,
        email,
        walletAddress,
        role,
        login,
        logout,
        refreshUser,
        isAdmin,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
