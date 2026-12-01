import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { AuditEntry, Dashboard, Paginated, Role, User } from "@/types";

export function useDashboard() {
  return useQuery({
    queryKey: ["dashboard"],
    queryFn: () => api.get<Dashboard>("/dashboard"),
    refetchInterval: 60_000,
  });
}

export function useAudit(page: number) {
  return useQuery({
    queryKey: ["audit", page],
    queryFn: () => api.get<Paginated<AuditEntry>>("/audit", { page, per_page: 30 }),
    placeholderData: keepPreviousData,
  });
}

export function useUsers() {
  return useQuery({
    queryKey: ["users"],
    queryFn: () => api.get<{ data: User[] }>("/users"),
    select: (res) => res.data,
  });
}

export function useCreateUser() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: { name: string; email: string; password: string; role: Role }) =>
      api.post<User>("/users", payload),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useUpdateUser() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, ...patch }: { id: number; role?: Role; active?: boolean }) =>
      api.patch<User>(`/users/${id}`, patch),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["users"] }),
  });
}

export function useAccessRequests(enabled = true) {
  return useQuery({
    queryKey: ["access-requests"],
    queryFn: () => api.get<{ data: User[] }>("/access-requests"),
    select: (res) => res.data,
    refetchInterval: 60_000,
    enabled,
  });
}

export function useReviewAccess() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, ...body }: { id: number; approve: boolean; role?: Role }) =>
      api.post<User>(`/access-requests/${id}/review`, body),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: ["access-requests"] }),
        qc.invalidateQueries({ queryKey: ["users"] }),
      ]),
  });
}
