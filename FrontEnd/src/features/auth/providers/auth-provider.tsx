"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { useRouter } from "next/navigation";
import { ROUTES } from "@/constants/routes";
import { clearToken, getToken, setToken } from "@/lib/auth-token";
import { api } from "@/services/api";
import type { User } from "@/types";

type AuthContextValue = {
  token: string | null;
  user: User | null;
  loading: boolean;
  isAdmin: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  refreshUser: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const router = useRouter();
  const [token, setTokenState] = useState<string | null>(null);
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const refreshUser = useCallback(async () => {
    const t = getToken();
    if (!t) {
      setUser(null);
      setTokenState(null);
      return;
    }
    const { data } = await api.getMe(t);
    setUser(data);
    setTokenState(t);
  }, []);

  useEffect(() => {
    refreshUser()
      .catch(() => {
        clearToken();
        setTokenState(null);
        setUser(null);
      })
      .finally(() => setLoading(false));
  }, [refreshUser]);

  const login = useCallback(
    async (email: string, password: string) => {
      const { data } = await api.login(email, password);
      setToken(data.token);
      setTokenState(data.token);
      const me = await api.getMe(data.token);
      setUser(me.data);
      router.push(
        me.data.role === "ADMIN" ? ROUTES.dashboard : ROUTES.tasks
      );
    },
    [router]
  );

  const logout = useCallback(() => {
    clearToken();
    setTokenState(null);
    setUser(null);
    router.push(ROUTES.login);
  }, [router]);

  const value = useMemo(
    () => ({
      token,
      user,
      loading,
      isAdmin: user?.role === "ADMIN",
      login,
      logout,
      refreshUser,
    }),
    [token, user, loading, login, logout, refreshUser]
  );

  return (
    <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
