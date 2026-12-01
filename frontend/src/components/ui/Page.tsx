import { clsx } from "clsx";
import type { ReactNode } from "react";
import { formatInt } from "@/lib/format";
import { Button } from "./Button";

interface PageHeaderProps {
  index: string;
  section: string;
  title: string;
  description?: ReactNode;
  actions?: ReactNode;
}

/**
 * Masthead used on every screen: mono coordinates on top, condensed title,
 * one-line description and actions aligned to the right edge.
 */
export function PageHeader({ index, section, title, description, actions }: PageHeaderProps) {
  return (
    <header className="border-b border-ink">
      <div className="flex items-center justify-between border-b border-ink/15 px-6 py-2 lg:px-10">
        <p className="label">
          <span className="text-signal">▪</span> {index} / {section}
        </p>
      </div>
      <div className="flex flex-col gap-5 px-6 pb-6 pt-7 lg:flex-row lg:items-end lg:justify-between lg:px-10">
        <div className="max-w-2xl">
          <h1 className="display text-[clamp(2.4rem,5vw,4rem)]">{title}</h1>
          {description ? <p className="mt-3 max-w-[60ch] text-[15px] text-muted">{description}</p> : null}
        </div>
        {actions ? <div className="flex flex-wrap items-center gap-3">{actions}</div> : null}
      </div>
    </header>
  );
}

export function Section({ children, className }: { children: ReactNode; className?: string }) {
  return <section className={clsx("px-6 py-6 lg:px-10", className)}>{children}</section>;
}

export function Toolbar({ children }: { children: ReactNode }) {
  return <div className="mb-4 flex flex-wrap items-end gap-3">{children}</div>;
}

interface PaginationProps {
  page: number;
  perPage: number;
  total: number;
  onChange: (page: number) => void;
}

export function Pagination({ page, perPage, total, onChange }: PaginationProps) {
  const pages = Math.max(1, Math.ceil(total / perPage));
  const from = total === 0 ? 0 : (page - 1) * perPage + 1;
  const to = Math.min(page * perPage, total);
  return (
    <nav aria-label="Paginação" className="mt-4 flex items-center justify-between">
      <p className="label">
        {formatInt(from)}–{formatInt(to)} de {formatInt(total)}
      </p>
      <div className="flex items-center gap-2">
        <Button variant="ghost" size="sm" onClick={() => onChange(page - 1)} disabled={page <= 1}>
          ← Anterior
        </Button>
        <span className="label w-16 text-center text-ink">
          {page}/{pages}
        </span>
        <Button variant="ghost" size="sm" onClick={() => onChange(page + 1)} disabled={page >= pages}>
          Próxima →
        </Button>
      </div>
    </nav>
  );
}

export function ErrorBlock({ error, onRetry }: { error: Error; onRetry?: () => void }) {
  return (
    <div role="alert" className="border-2 border-ink bg-paper-2 p-5">
      <p className="label mb-1 text-signal-ink">Falha ao carregar</p>
      <p className="font-semibold">{error.message}</p>
      {onRetry ? (
        <Button variant="ghost" size="sm" className="mt-3" onClick={onRetry}>
          Tentar de novo
        </Button>
      ) : null}
    </div>
  );
}
