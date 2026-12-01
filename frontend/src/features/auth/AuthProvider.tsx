import { useQueryClient } from "@tanstack/react-query";
import { createContext, useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { api, session, setUnauthorizedHandler } from "@/lib/api";
import type { User } from "@/types";

interface AuthState {
  user: User | null;
  status: "checking" | "authenticated" | "anonymous";
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
}

// eslint-disable-next-line react-refresh/only-export-components
export const AuthContext = createContext<AuthState | null>(null);

interface LoginResponse {
  token: string;
  expires_at: string;
  user: User;
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [user, setUser] = useState<User | null>(null);
  const [status, setStatus] = useState<AuthState["status"]>(() =>
    session.get() ? "checking" : "anonymous",
  );

  const logout = useCallback(() => {
    session.clear();
    queryClient.clear();
    setUser(null);
    setStatus("anonymous");
  }, [queryClient]);

  // Validate a stored token once on load; the API answers 401 if expired.
  useEffect(() => {
    setUnauthorizedHandler(logout);
    if (!session.get()) return;
    let cancelled = false;
    api
      .get<User>("/auth/me")
      .then((me) => {
        if (cancelled) return;
        setUser(me);
        setStatus("authenticated");
      })
      .catch(() => !cancelled && logout());
    return () => {
      cancelled = true;
    };
  }, [logout]);

  const login = useCallback(async (email: string, password: string) => {
    const res = await api.post<LoginResponse>("/auth/login", { email, password });
    session.set(res.token);
    setUser(res.user);
    setStatus("authenticated");
  }, []);

  const value = useMemo(() => ({ user, status, login, logout }), [user, status, login, logout]);
  return <AuthContext value={value}>{children}</AuthContext>;
}
