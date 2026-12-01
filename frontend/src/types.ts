// Shapes returned by the Go API (see backend/internal/domain).

export type Role = "operator" | "manager" | "admin";

export type UserStatus = "pending" | "active" | "rejected";
export type AuthProvider = "local" | "ldap" | "entra";

export interface User {
  id: number;
  name: string;
  email: string;
  role: Role;
  active: boolean;
  status: UserStatus;
  provider: AuthProvider;
  access_note: string;
  reviewed_at: string | null;
  created_at: string;
}

export interface Providers {
  password: boolean;
  registration: boolean;
  ldap: { enabled: boolean; label: string };
  entra: { enabled: boolean };
}

export interface Product {
  id: number;
  sku: string;
  name: string;
  category: string;
  unit: string;
  quantity: number;
  min_stock: number;
  cost_cents: number;
  supplier_id: number | null;
  supplier_name: string | null;
  active: boolean;
  created_at: string;
  updated_at: string;
}

export type MovementType = "in" | "out" | "adjust";

export interface Movement {
  id: number;
  product_id: number;
  product_sku: string;
  product_name: string;
  type: MovementType;
  delta: number;
  balance_after: number;
  reason: string;
  purchase_order_id: number | null;
  user_id: number;
  user_name: string;
  created_at: string;
}

export interface Supplier {
  id: number;
  name: string;
  cnpj: string;
  email: string;
  phone: string;
  contact_name: string;
  lead_days: number;
  created_at: string;
  updated_at: string;
}

export type OrderStatus = "draft" | "submitted" | "approved" | "received" | "cancelled";

export interface OrderItem {
  id: number;
  product_id: number;
  product_sku: string;
  product_name: string;
  unit: string;
  quantity: number;
  unit_cost_cents: number;
}

export interface PurchaseOrder {
  id: number;
  code: string;
  supplier_id: number;
  supplier_name: string;
  status: OrderStatus;
  notes: string;
  expected_at: string | null;
  total_cents: number;
  item_count: number;
  created_by: number;
  created_by_name: string;
  approved_by: number | null;
  approved_by_name: string | null;
  approved_at: string | null;
  received_at: string | null;
  created_at: string;
  updated_at: string;
  items?: OrderItem[];
}

export interface AuditEntry {
  id: number;
  user_id: number | null;
  user_name: string | null;
  action: string;
  entity: string;
  entity_id: number;
  detail: Record<string, unknown>;
  created_at: string;
}

export interface Dashboard {
  active_products: number;
  stock_value_cents: number;
  below_minimum: number;
  pending_approval: number;
  awaiting_delivery: number;
  movements_today: number;
  low_stock: Product[];
  recent_movements: Movement[];
  outflow_by_day: { day: string; units: number }[];
}

export interface Paginated<T> {
  data: T[];
  meta: { page: number; per_page: number; total: number };
}
