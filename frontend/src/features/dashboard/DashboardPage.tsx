import { clsx } from "clsx";
import { Link } from "react-router";
import { ErrorBlock, PageHeader } from "@/components/ui/Page";
import { Delta, MovementTag } from "@/components/ui/Tag";
import { useAuth } from "@/features/auth/useAuth";
import { useDashboard } from "@/features/admin/api";
import { formatInt, formatMoney, relativeTime } from "@/lib/format";
import type { Dashboard } from "@/types";
import { OutflowChart } from "./OutflowChart";

function greeting(date = new Date()) {
  const h = date.getHours();
  if (h < 12) return "Bom dia";
  if (h < 18) return "Boa tarde";
  return "Boa noite";
}

export function DashboardPage() {
  const { user } = useAuth();
  const { data, error, refetch, isPending } = useDashboard();
  const firstName = user?.name.split(" ")[0] ?? "";

  return (
    <>
      <PageHeader
        index="01"
        section="Operação"
        title="Painel"
        description={`${greeting()}, ${firstName}. Este é o estado do almoxarifado agora.`}
      />

      {error ? (
        <div className="px-6 py-6 lg:px-10">
          <ErrorBlock error={error} onRetry={() => refetch()} />
        </div>
      ) : (
        <>
          <KpiBand data={data} loading={isPending} />

          <div className="grid border-b border-ink xl:grid-cols-[1.25fr_1fr]">
            <section className="border-b border-ink xl:border-b-0 xl:border-r">
              <SectionHead index="A" title="Reposição necessária" link={{ to: "/produtos?low=true", label: "Ver todos" }} />
              <LowStockList data={data} />
            </section>
            <section>
              <SectionHead index="B" title="Saída de material · 14 dias" />
              <div className="px-6 pb-6 lg:px-10">
                {data ? <OutflowChart days={data.outflow_by_day} /> : <div className="h-[220px] animate-pulse bg-paper-2" />}
              </div>
            </section>
          </div>

          <section>
            <SectionHead index="C" title="Últimas movimentações" link={{ to: "/movimentacoes", label: "Histórico completo" }} />
            <RecentMovements data={data} />
          </section>
        </>
      )}
    </>
  );
}

function SectionHead({ index, title, link }: { index: string; title: string; link?: { to: string; label: string } }) {
  return (
    <div className="flex items-baseline justify-between gap-4 px-6 pb-3 pt-6 lg:px-10">
      <h2 className="flex items-baseline gap-3 text-[17px] font-bold">
        <span className="font-mono text-[11px] text-muted">{index}</span>
        {title}
      </h2>
      {link ? (
        <Link to={link.to} className="label text-ink underline decoration-ink/30 underline-offset-4 hover:decoration-signal">
          {link.label} →
        </Link>
      ) : null}
    </div>
  );
}

function KpiBand({ data, loading }: { data?: Dashboard; loading: boolean }) {
  const cells = [
    { label: "Valor em estoque", value: data ? formatMoney(data.stock_value_cents) : "", note: data ? `${formatInt(data.active_products)} itens ativos` : "" },
    { label: "Abaixo do mínimo", value: data ? formatInt(data.below_minimum) : "", note: "itens para repor", alert: (data?.below_minimum ?? 0) > 0 },
    { label: "Aguardando aprovação", value: data ? formatInt(data.pending_approval) : "", note: "pedidos de compra" },
    { label: "A receber", value: data ? formatInt(data.awaiting_delivery) : "", note: "pedidos aprovados" },
    { label: "Movimentações hoje", value: data ? formatInt(data.movements_today) : "", note: "entradas, saídas e ajustes" },
  ];
  return (
    <dl className="grid grid-cols-2 gap-px border-b border-ink bg-ink md:grid-cols-6 xl:grid-cols-[1.7fr_1fr_1fr_1fr_1fr]">
      {cells.map((c, i) => (
        <div
          key={c.label}
          className={clsx(
            "flex flex-col justify-between gap-6 px-6 py-5 lg:px-8 xl:col-span-1",
            i === 0 ? "col-span-2 md:col-span-3" : i === 1 ? "md:col-span-3" : "md:col-span-2",
            c.alert ? "bg-signal" : "bg-paper",
          )}
        >
          <dt className={clsx("label", c.alert && "text-ink")}>{c.label}</dt>
          <dd>
            {loading ? (
              <span className="block h-9 w-28 animate-pulse bg-paper-3" />
            ) : (
              <span className="display block whitespace-nowrap text-[clamp(1.9rem,2.8vw,2.75rem)]">{c.value}</span>
            )}
            <span className={clsx("mt-1 block text-[12px]", c.alert ? "text-ink" : "text-muted")}>{c.note}</span>
          </dd>
        </div>
      ))}
    </dl>
  );
}

function LowStockList({ data }: { data?: Dashboard }) {
  if (!data) return <div className="mx-6 mb-6 h-64 animate-pulse bg-paper-2 lg:mx-10" />;
  if (data.low_stock.length === 0) {
    return <p className="px-6 pb-8 text-muted lg:px-10">Nenhum item abaixo do mínimo. Estoque em dia.</p>;
  }
  return (
    <ol className="border-t border-ink">
      {data.low_stock.map((p) => {
        const ratio = p.min_stock === 0 ? 1 : Math.min(p.quantity / p.min_stock, 1);
        return (
          <li key={p.id} className="border-b border-ink/15 last:border-b-0">
            <Link
              to={`/produtos/${p.id}`}
              className="grid grid-cols-[1fr_auto] items-center gap-x-6 gap-y-2 px-6 py-3 hover:bg-paper-2 lg:px-10"
            >
              <span className="min-w-0">
                <span className="block truncate font-medium">{p.name}</span>
                <span className="font-mono text-[11px] text-muted">{p.sku}</span>
              </span>
              <span className="text-right font-mono text-[13px]">
                <strong className={clsx(p.quantity === 0 && "text-signal-ink")}>{formatInt(p.quantity)}</strong>
                <span className="text-muted"> / {formatInt(p.min_stock)} {p.unit}</span>
              </span>
              <span aria-hidden className="col-span-2 block h-1.5 bg-paper-3">
                <span className="block h-full bg-signal" style={{ width: `${Math.max(ratio * 100, 2)}%` }} />
              </span>
            </Link>
          </li>
        );
      })}
    </ol>
  );
}

function RecentMovements({ data }: { data?: Dashboard }) {
  if (!data) return <div className="mx-6 h-48 animate-pulse bg-paper-2 lg:mx-10" />;
  return (
    <div className="overflow-x-auto border-t border-ink">
      <table className="w-full text-[14px]">
        <tbody>
          {data.recent_movements.map((m) => (
            <tr key={m.id} className="border-b border-ink/15">
              <td className="hidden w-24 whitespace-nowrap py-2.5 pl-6 font-mono text-[12px] text-muted sm:table-cell lg:pl-10">
                {relativeTime(m.created_at)}
              </td>
              <td className="hidden w-32 py-2.5 sm:table-cell">
                <MovementTag type={m.type} />
              </td>
              <td className="py-2.5 pl-6 pr-4 sm:pl-0">
                <Link to={`/produtos/${m.product_id}`} className="font-medium hover:underline">
                  {m.product_name}
                </Link>
                <span className="block text-[13px] text-muted sm:ml-2 sm:inline sm:text-[14px]">{m.reason}</span>
              </td>
              <td className="py-2.5 pr-4 text-right">
                <Delta value={m.delta} />
              </td>
              <td className="hidden whitespace-nowrap py-2.5 pr-6 text-right text-[13px] text-muted md:table-cell lg:pr-10">
                {m.user_name}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
