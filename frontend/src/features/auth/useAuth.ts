import { use } from "react";
import { AuthContext } from "./AuthProvider";
import { atLeast } from "@/lib/labels";
import type { Role } from "@/types";

export function useAuth() {
  const ctx = use(AuthContext);
  if (!ctx) throw new Error("useAuth precisa estar dentro de <AuthProvider>");
  return ctx;
}

/** True when the signed-in user has at least the given role. */
export function useCan(min: Role) {
  const { user } = useAuth();
  return atLeast(user?.role, min);
}
