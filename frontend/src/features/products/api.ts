import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Movement, Paginated, Product } from "@/types";

export interface ProductFilters {
  q?: string;
  category?: string;
  low?: boolean;
  page?: number;
}

export interface ProductPayload {
  sku: string;
  name: string;
  category: string;
  unit: string;
  min_stock: number;
  cost_cents: number;
  supplier_id: number | null;
  active: boolean;
}

export const productKeys = {
  all: ["products"] as const,
  list: (f: ProductFilters) => ["products", "list", f] as const,
  detail: (id: number) => ["products", "detail", id] as const,
  movements: (id: number, page: number) => ["products", "movements", id, page] as const,
  categories: ["products", "categories"] as const,
};

export function useProducts(filters: ProductFilters) {
  return useQuery({
    queryKey: productKeys.list(filters),
    queryFn: () => api.get<Paginated<Product>>("/products", { ...filters, per_page: 25 }),
    placeholderData: keepPreviousData,
  });
}

export function useProduct(id: number) {
  return useQuery({
    queryKey: productKeys.detail(id),
    queryFn: () => api.get<Product>(`/products/${id}`),
  });
}

export function useProductMovements(id: number, page: number) {
  return useQuery({
    queryKey: productKeys.movements(id, page),
    queryFn: () => api.get<Paginated<Movement>>(`/products/${id}/movements`, { page, per_page: 15 }),
    placeholderData: keepPreviousData,
  });
}

export function useCategories() {
  return useQuery({
    queryKey: productKeys.categories,
    queryFn: () => api.get<{ data: string[]; units: string[] }>("/products/categories"),
    staleTime: 5 * 60_000,
  });
}

export function useSaveProduct(id?: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: ProductPayload) =>
      id ? api.put<Product>(`/products/${id}`, payload) : api.post<Product>("/products", payload),
    onSuccess: () => qc.invalidateQueries({ queryKey: productKeys.all }),
  });
}

/** Product picker data for selects (orders and movements forms). */
export function useProductOptions() {
  return useQuery({
    queryKey: ["products", "options"],
    queryFn: () => api.get<Paginated<Product>>("/products", { per_page: 100 }),
    select: (res) => res.data.filter((p) => p.active),
    staleTime: 60_000,
  });
}
