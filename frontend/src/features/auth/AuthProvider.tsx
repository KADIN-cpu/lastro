import { useQueryClient } from "@tanstack/react-query";
import { createContext, useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import { api, session, setUnauthorizedHandler } from "@/lib/api";
import type { User } from "@/types";

interface AuthState {
  user: User | null;
  status: "checking" | "authenticated" | "anonymous";
  login: (email: string, password: string) => Promise<void>;
  loginWithDirectory: (username: string, password: string) => Promise<void>;
  acceptToken: (token: string) => Promise<void>;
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

  const start = useCallback((res: LoginResponse) => {
    session.set(res.token);
    setUser(res.user);
    setStatus("authenticated");
  }, []);

  const login = useCallback(
    async (email: string, password: string) =>
      start(await api.post<LoginResponse>("/auth/login", { email, password })),
    [start],
  );

  const loginWithDirectory = useCallback(
    async (username: string, password: string) =>
      start(await api.post<LoginResponse>("/auth/ldap", { username, password })),
    [start],
  );

  // Microsoft sign-in ends on /login/sso with the token in the URL fragment.
  const acceptToken = useCallback(async (token: string) => {
    session.set(token);
    try {
      const me = await api.get<User>("/auth/me");
      setUser(me);
      setStatus("authenticated");
    } catch (err) {
      session.clear();
      throw err;
    }
  }, []);

  const value = useMemo(
    () => ({ user, status, login, loginWithDirectory, acceptToken, logout }),
    [user, status, login, loginWithDirectory, acceptToken, logout],
  );
  return <AuthContext value={value}>{children}</AuthContext>;
}
