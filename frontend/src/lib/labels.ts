import type { MovementType, OrderStatus, Role } from "@/types";

export const roleLabel: Record<Role, string> = {
  operator: "Estoquista",
  manager: "Gestor",
  admin: "Administrador",
};

export const movementLabel: Record<MovementType, string> = {
  in: "Entrada",
  out: "Saída",
  adjust: "Ajuste",
};

export const orderStatusLabel: Record<OrderStatus, string> = {
  draft: "Rascunho",
  submitted: "Aguardando aprovação",
  approved: "Aprovado",
  received: "Recebido",
  cancelled: "Cancelado",
};

const roleRank: Record<Role, number> = { operator: 1, manager: 2, admin: 3 };
export const atLeast = (role: Role | undefined, min: Role) =>
  role !== undefined && roleRank[role] >= roleRank[min];
