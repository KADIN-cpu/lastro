import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { Movement, MovementType, Paginated } from "@/types";

export interface MovementPayload {
  product_id: number;
  type: MovementType;
  quantity: number;
  reason: string;
}

export function useMovements(filters: { type?: MovementType | ""; page: number }) {
  return useQuery({
    queryKey: ["movements", filters],
    queryFn: () => api.get<Paginated<Movement>>("/movements", { ...filters, per_page: 30 }),
    placeholderData: keepPreviousData,
  });
}

export function useRecordMovement() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (payload: MovementPayload) => api.post<Movement>("/movements", payload),
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: ["movements"] }),
        qc.invalidateQueries({ queryKey: ["products"] }),
        qc.invalidateQueries({ queryKey: ["dashboard"] }),
      ]),
  });
}
