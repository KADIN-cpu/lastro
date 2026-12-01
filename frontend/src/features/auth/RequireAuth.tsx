import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router";
import type { Role } from "@/types";
import { atLeast } from "@/lib/labels";
import { useAuth } from "./useAuth";

export function RequireAuth({ children, role }: { children: ReactNode; role?: Role }) {
  const { status, user } = useAuth();
  const location = useLocation();

  if (status === "checking") {
    return (
      <div className="grid min-h-dvh place-items-center">
        <p className="label animate-pulse">Verificando sessão</p>
      </div>
    );
  }
  if (status === "anonymous") {
    return <Navigate to="/login" replace state={{ from: location.pathname + location.search }} />;
  }
  if (role && !atLeast(user?.role, role)) {
    return <Navigate to="/" replace />;
  }
  return children;
}
