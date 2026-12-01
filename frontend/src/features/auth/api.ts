import { useMutation, useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Providers } from "@/types";

export function useProviders() {
  return useQuery({
    queryKey: ["auth", "providers"],
    queryFn: () => api.get<Providers>("/auth/providers"),
    staleTime: Infinity,
  });
}

export interface RegisterPayload {
  name: string;
  email: string;
  password: string;
  note: string;
}

export function useRegister() {
  return useMutation({
    mutationFn: (payload: RegisterPayload) =>
      api.post<{ status: string; message: string }>("/auth/register", payload),
  });
}

/** Microsoft sign-in is a full-page redirect handled by the API. */
export const ENTRA_LOGIN_URL = `${import.meta.env.VITE_API_URL ?? "/api/v1"}/auth/entra/login`;
