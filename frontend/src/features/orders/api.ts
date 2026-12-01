import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { OrderStatus, Paginated, PurchaseOrder } from "@/types";

export interface OrderPayload {
  supplier_id: number;
  notes: string;
  expected_at: string | null;
  items: { product_id: number; quantity: number; unit_cost_cents: number }[];
}

export type OrderAction = "submit" | "approve" | "reject" | "receive" | "cancel";

export function useOrders(filters: { status?: OrderStatus | ""; page: number }) {
  return useQuery({
    queryKey: ["orders", "list", filters],
    queryFn: () => api.get<Paginated<PurchaseOrder>>("/purchase-orders", { ...filters, per_page: 20 }),
    placeholderData: keepPreviousData,
  });
}

export function useOrder(id: number) {
  return useQuery({
    queryKey: ["orders", "detail", id],
    queryFn: () => api.get<PurchaseOrder>(`/purchase-orders/${id}`),
    enabled: id > 0,
  });
}

export function useSaveOrder(id?: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: OrderPayload) =>
      id
        ? api.put<PurchaseOrder>(`/purchase-orders/${id}`, payload)
        : api.post<PurchaseOrder>("/purchase-orders", payload),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["orders"] }),
  });
}

export function useOrderAction(id: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (action: OrderAction) => api.post<PurchaseOrder>(`/purchase-orders/${id}/${action}`),
    onSuccess: (order) => {
      qc.setQueryData(["orders", "detail", id], order);
      // Receiving books stock entries, so stock views are stale too.
      return Promise.all([
        qc.invalidateQueries({ queryKey: ["orders", "list"] }),
        qc.invalidateQueries({ queryKey: ["products"] }),
        qc.invalidateQueries({ queryKey: ["movements"] }),
        qc.invalidateQueries({ queryKey: ["dashboard"] }),
      ]);
    },
  });
}
