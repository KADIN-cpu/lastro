import { createBrowserRouter, Link } from "react-router";
import { AppShell } from "@/components/layout/AppShell";
import { AccessRequestsPage } from "@/features/admin/AccessRequestsPage";
import { AuditPage } from "@/features/admin/AuditPage";
import { UsersPage } from "@/features/admin/UsersPage";
import { LoginPage } from "@/features/auth/LoginPage";
import { RequestAccessPage } from "@/features/auth/RequestAccessPage";
import { RequireAuth } from "@/features/auth/RequireAuth";
import { SsoCallbackPage } from "@/features/auth/SsoCallbackPage";
import { DashboardPage } from "@/features/dashboard/DashboardPage";
import { MovementsPage } from "@/features/movements/MovementsPage";
import { OrderDetailPage } from "@/features/orders/OrderDetailPage";
import { OrderFormPage } from "@/features/orders/OrderFormPage";
import { OrdersPage } from "@/features/orders/OrdersPage";
import { ProductDetailPage } from "@/features/products/ProductDetailPage";
import { ProductsPage } from "@/features/products/ProductsPage";
import { SuppliersPage } from "@/features/suppliers/SuppliersPage";

function NotFound() {
  return (
    <div className="px-6 py-16 lg:px-10">
      <p className="label mb-3">Erro 404</p>
      <h1 className="display text-[clamp(3rem,8vw,6rem)]">Prateleira vazia.</h1>
      <p className="mt-4 text-muted">Esta página não existe ou foi movida.</p>
      <Link to="/" className="label mt-6 inline-block text-ink underline underline-offset-4">
        ← Voltar ao painel
      </Link>
    </div>
  );
}

export const router = createBrowserRouter([
  { path: "/login", element: <LoginPage /> },
  { path: "/login/sso", element: <SsoCallbackPage /> },
  { path: "/solicitar-acesso", element: <RequestAccessPage /> },
  {
    element: (
      <RequireAuth>
        <AppShell />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <DashboardPage /> },
      { path: "produtos", element: <ProductsPage /> },
      { path: "produtos/:id", element: <ProductDetailPage /> },
      { path: "movimentacoes", element: <MovementsPage /> },
      { path: "pedidos", element: <OrdersPage /> },
      { path: "pedidos/novo", element: <OrderFormPage /> },
      { path: "pedidos/:id", element: <OrderDetailPage /> },
      { path: "pedidos/:id/editar", element: <OrderFormPage /> },
      { path: "fornecedores", element: <SuppliersPage /> },
      {
        path: "acessos",
        element: (
          <RequireAuth role="manager">
            <AccessRequestsPage />
          </RequireAuth>
        ),
      },
      {
        path: "auditoria",
        element: (
          <RequireAuth role="manager">
            <AuditPage />
          </RequireAuth>
        ),
      },
      {
        path: "usuarios",
        element: (
          <RequireAuth role="admin">
            <UsersPage />
          </RequireAuth>
        ),
      },
      { path: "*", element: <NotFound /> },
    ],
  },
]);
