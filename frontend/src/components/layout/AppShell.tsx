import { clsx } from "clsx";
import { useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router";
import { useAccessRequests } from "@/features/admin/api";
import { useAuth } from "@/features/auth/useAuth";
import { atLeast, roleLabel } from "@/lib/labels";
import type { Role } from "@/types";

interface NavItem {
  to: string;
  label: string;
  min?: Role;
}

const nav: { group: string; items: NavItem[] }[] = [
  {
    group: "Operação",
    items: [
      { to: "/", label: "Painel" },
      { to: "/produtos", label: "Produtos" },
      { to: "/movimentacoes", label: "Movimentações" },
    ],
  },
  {
    group: "Compras",
    items: [
      { to: "/pedidos", label: "Pedidos de compra" },
      { to: "/fornecedores", label: "Fornecedores" },
    ],
  },
  {
    group: "Controle",
    items: [
      { to: "/acessos", label: "Solicitações", min: "manager" },
      { to: "/auditoria", label: "Auditoria", min: "manager" },
      { to: "/usuarios", label: "Usuários", min: "admin" },
    ],
  },
];

export function AppShell() {
  const { user, logout } = useAuth();
  const [menuOpen, setMenuOpen] = useState(false);
  const location = useLocation();
  const { data: pending } = useAccessRequests(atLeast(user?.role, "manager"));
  const badges: Record<string, number> = { "/acessos": pending?.length ?? 0 };
  let counter = 0;

  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[248px_1fr]">
      <a
        href="#conteudo"
        className="sr-only focus:not-sr-only focus:absolute focus:left-2 focus:top-2 focus:z-50 focus:bg-signal focus:px-3 focus:py-2"
      >
        Pular para o conteúdo
      </a>

      {/* Mobile bar */}
      <div className="flex items-center justify-between border-b-2 border-ink px-4 py-3 lg:hidden">
        <Wordmark />
        <button
          type="button"
          className="label border border-ink px-3 py-1.5 text-ink"
          aria-expanded={menuOpen}
          aria-controls="menu-principal"
          onClick={() => setMenuOpen((v) => !v)}
        >
          {menuOpen ? "Fechar" : "Menu"}
        </button>
      </div>

      <aside
        id="menu-principal"
        className={clsx(
          "flex-col border-ink bg-paper lg:sticky lg:top-0 lg:flex lg:h-dvh lg:border-r-2",
          menuOpen ? "flex border-b-2" : "hidden",
        )}
      >
        <div className="hidden border-b-2 border-ink px-5 py-5 lg:block">
          <Wordmark />
          <p className="label mt-2">Estoque &amp; compras</p>
        </div>

        <nav aria-label="Principal" className="flex-1 overflow-y-auto py-2">
          {nav.map((section) => {
            const items = section.items.filter((i) => !i.min || atLeast(user?.role, i.min));
            if (items.length === 0) return null;
            return (
              <div key={section.group} className="mb-2">
                <p className="label px-5 pb-1 pt-4 text-[10px]">{section.group}</p>
                <ul>
                  {items.map((item) => {
                    counter += 1;
                    const n = String(counter).padStart(2, "0");
                    return (
                      <li key={item.to}>
                        <NavLink
                          to={item.to}
                          end={item.to === "/"}
                          onClick={() => setMenuOpen(false)}
                          className={({ isActive }) =>
                            clsx(
                              "group flex items-center gap-3 border-y border-transparent px-5 py-2 text-[14px] font-medium",
                              "transition-colors duration-75",
                              isActive
                                ? "border-ink bg-ink text-paper"
                                : "text-ink hover:border-ink/20 hover:bg-paper-2",
                            )
                          }
                        >
                          {({ isActive }) => (
                            <>
                              <span className={clsx("font-mono text-[11px]", isActive ? "text-signal" : "text-muted")}>{n}</span>
                              {item.label}
                              {badges[item.to] ? (
                                <span
                                  aria-label={`${badges[item.to]} pendentes`}
                                  className="ml-auto bg-signal px-1.5 font-mono text-[11px] font-semibold text-ink"
                                >
                                  {badges[item.to]}
                                </span>
                              ) : null}
                            </>
                          )}
                        </NavLink>
                      </li>
                    );
                  })}
                </ul>
              </div>
            );
          })}
        </nav>

        <div className="border-t-2 border-ink px-5 py-4">
          <p className="truncate text-[14px] font-semibold">{user?.name}</p>
          <p className="label mt-0.5">{user ? roleLabel[user.role] : ""}</p>
          <button
            type="button"
            onClick={logout}
            className="label mt-3 text-ink underline decoration-ink/30 underline-offset-4 hover:decoration-signal"
          >
            Sair →
          </button>
        </div>
      </aside>

      <main id="conteudo" key={location.pathname} className="min-w-0 pb-16">
        <Outlet />
      </main>
    </div>
  );
}

function Wordmark() {
  return (
    <span className="flex items-center gap-2">
      <svg width="22" height="22" viewBox="0 0 32 32" aria-hidden>
        <rect width="32" height="32" fill="#141414" />
        <rect x="7" y="6" width="5" height="20" fill="#F2F1EC" />
        <rect x="7" y="21" width="18" height="5" fill="#F2F1EC" />
        <rect x="20" y="6" width="5" height="5" fill="#E8540B" />
      </svg>
      <span className="display text-[26px] leading-none">Lastro</span>
    </span>
  );
}
