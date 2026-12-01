import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Supplier } from "@/types";

export interface SupplierPayload {
  name: string;
  cnpj: string;
  email: string;
  phone: string;
  contact_name: string;
  lead_days: number;
}

export function useSuppliers(q = "") {
  return useQuery({
    queryKey: ["suppliers", q],
    queryFn: () => api.get<{ data: Supplier[] }>("/suppliers", { q }),
    select: (res) => res.data,
  });
}

export function useSaveSupplier(id?: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: SupplierPayload) =>
      id ? api.put<Supplier>(`/suppliers/${id}`, payload) : api.post<Supplier>("/suppliers", payload),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["suppliers"] }),
  });
}
