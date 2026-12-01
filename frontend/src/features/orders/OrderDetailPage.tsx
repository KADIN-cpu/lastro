import { clsx } from "clsx";
import { useState } from "react";
import { Link, useParams } from "react-router";
import { Button, type ButtonProps } from "@/components/ui/Button";
import { ErrorBlock, Section } from "@/components/ui/Page";
import { Table, Td, Th } from "@/components/ui/Table";
import { OrderStatusTag } from "@/components/ui/Tag";
import { useAuth } from "@/features/auth/useAuth";
import { ApiError } from "@/lib/api";
import { formatDate, formatDateTime, formatInt, formatMoney } from "@/lib/format";
import { atLeast } from "@/lib/labels";
import type { OrderStatus, PurchaseOrder, Role } from "@/types";
import { useOrder, useOrderAction, type OrderAction } from "./api";

interface ActionDef {
  action: OrderAction;
  label: string;
  min: Role;
  variant: ButtonProps["variant"];
  confirm?: string;
}

// Mirrors the state machine in backend/internal/domain/order.go.
const actionsByStatus: Record<OrderStatus, ActionDef[]> = {
  draft: [
    { action: "cancel", label: "Cancelar pedido", min: "operator", variant: "danger", confirm: "Cancelar este rascunho?" },
    { action: "submit", label: "Enviar para aprovação", min: "operator", variant: "primary" },
  ],
  submitted: [
    { action: "reject", label: "Devolver para ajuste", min: "manager", variant: "ghost" },
    { action: "cancel", label: "Cancelar", min: "manager", variant: "danger", confirm: "Cancelar este pedido?" },
    { action: "approve", label: "Aprovar compra", min: "manager", variant: "signal" },
  ],
  approved: [
    { action: "cancel", label: "Cancelar", min: "manager", variant: "danger", confirm: "Cancelar um pedido já aprovado?" },
    {
      action: "receive",
      label: "Confirmar recebimento",
      min: "operator",
      variant: "signal",
      confirm: "Confirmar que todos os itens chegaram? O saldo será lançado no estoque.",
    },
  ],
  received: [],
  cancelled: [],
};

const steps: { status: OrderStatus; label: string }[] = [
  { status: "draft", label: "Rascunho" },
  { status: "submitted", label: "Aprovação" },
  { status: "approved", label: "Aprovado" },
  { status: "received", label: "Recebido" },
];
const stepIndex: Record<OrderStatus, number> = { draft: 0, submitted: 1, approved: 2, received: 3, cancelled: -1 };

export function OrderDetailPage() {
  const id = Number(useParams().id);
  const { user } = useAuth();
  const { data: order, error, refetch } = useOrder(id);
  const mutation = useOrderAction(id);
  const [actionError, setActionError] = useState<string | null>(null);

  if (error) {
    return (
      <Section>
        <ErrorBlock error={error} onRetry={() => refetch()} />
      </Section>
    );
  }
  if (!order) return <Section><p className="label animate-pulse">Carregando pedido</p></Section>;

  const available = actionsByStatus[order.status].filter((a) => atLeast(user?.role, a.min));

  async function run(def: ActionDef) {
    if (def.confirm && !window.confirm(def.confirm)) return;
    setActionError(null);
    try {
      await mutation.mutateAsync(def.action);
    } catch (err) {
      setActionError(err instanceof ApiError ? err.message : "Não foi possível concluir a ação.");
    }
  }

  return (
    <>
      <header className="border-b border-ink">
        <div className="flex items-center gap-2 border-b border-ink/15 px-6 py-2 lg:px-10">
          <Link to="/pedidos" className="label hover:text-ink">← Pedidos</Link>
          <span className="label">/ {order.code}</span>
        </div>
        <div className="flex flex-col gap-5 px-6 pb-6 pt-7 lg:flex-row lg:items-end lg:justify-between lg:px-10">
          <div>
            <div className="mb-3"><OrderStatusTag status={order.status} /></div>
            <h1 className="display text-[clamp(2.4rem,5vw,4rem)]">{order.code}</h1>
            <p className="mt-2 text-[17px] font-medium">{order.supplier_name}</p>
          </div>
          <div className="flex flex-wrap gap-3">
            {order.status === "draft" ? (
              <Link
                to={`/pedidos/${order.id}/editar`}
                className="inline-flex h-10 items-center border-2 border-ink px-4 font-mono text-[13px] uppercase tracking-[0.08em] hover:bg-ink hover:text-paper"
              >
                Editar
              </Link>
            ) : null}
            {available.map((def) => (
              <Button
                key={def.action}
                variant={def.variant}
                loading={mutation.isPending && mutation.variables === def.action}
                disabled={mutation.isPending}
                onClick={() => run(def)}
              >
                {def.label}
              </Button>
            ))}
          </div>
        </div>
        {actionError ? (
          <p role="alert" className="mx-6 mb-5 border-l-4 border-signal bg-paper-2 px-3 py-2 lg:mx-10">{actionError}</p>
        ) : null}
      </header>

      <Progress order={order} />

      <div className="grid xl:grid-cols-[1fr_320px]">
        <Section className="xl:border-r xl:border-ink">
          <h2 className="mb-3 text-[17px] font-bold">Itens</h2>
          <Table>
            <thead>
              <tr>
                <Th>SKU</Th>
                <Th>Produto</Th>
                <Th align="right">Qtd.</Th>
                <Th align="right">Custo un.</Th>
                <Th align="right">Subtotal</Th>
              </tr>
            </thead>
            <tbody>
              {(order.items ?? []).map((it) => (
                <tr key={it.id}>
                  <Td mono>
                    <Link to={`/produtos/${it.product_id}`} className="hover:underline">{it.product_sku}</Link>
                  </Td>
                  <Td>{it.product_name}</Td>
                  <Td align="right" mono>{formatInt(it.quantity)} <span className="text-muted">{it.unit}</span></Td>
                  <Td align="right" mono>{formatMoney(it.unit_cost_cents)}</Td>
                  <Td align="right" mono>{formatMoney(it.quantity * it.unit_cost_cents)}</Td>
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr className="bg-ink text-paper">
                <td colSpan={4} className="px-3 py-3 font-mono text-[11px] uppercase tracking-[0.1em] text-paper/70">Total</td>
                <td className="px-3 py-3 text-right font-mono text-[18px] font-semibold">{formatMoney(order.total_cents)}</td>
              </tr>
            </tfoot>
          </Table>
          {order.notes ? (
            <div className="mt-6 border-l-2 border-ink pl-4">
              <p className="label mb-1">Observações</p>
              <p className="max-w-[65ch] whitespace-pre-line">{order.notes}</p>
            </div>
          ) : null}
        </Section>

        <aside className="border-t border-ink px-6 py-6 xl:border-t-0 lg:px-8">
          <h2 className="label mb-3 text-ink">Registro</h2>
          <dl className="divide-y divide-ink/15 border-y border-ink text-[14px]">
            {[
              ["Criado por", `${order.created_by_name}`, formatDateTime(order.created_at)],
              ["Aprovado por", order.approved_by_name ?? "—", order.approved_at ? formatDateTime(order.approved_at) : ""],
              ["Previsão", order.expected_at ? formatDate(order.expected_at) : "Não informada", ""],
              ["Recebido em", order.received_at ? formatDateTime(order.received_at) : "—", ""],
            ].map(([k, v, sub]) => (
              <div key={k} className="py-2.5">
                <dt className="text-muted">{k}</dt>
                <dd className="font-medium">
                  {v}
                  {sub ? <span className="block font-mono text-[12px] font-normal text-muted">{sub}</span> : null}
                </dd>
              </div>
            ))}
          </dl>
        </aside>
      </div>
    </>
  );
}

function Progress({ order }: { order: PurchaseOrder }) {
  const current = stepIndex[order.status];
  if (order.status === "cancelled") {
    return (
      <div className="border-b border-ink bg-paper-2 px-6 py-3 lg:px-10">
        <p className="label text-ink">Pedido cancelado · nenhum saldo foi lançado</p>
      </div>
    );
  }
  return (
    <ol className="grid grid-cols-4 border-b border-ink" aria-label="Etapas do pedido">
      {steps.map((s, i) => (
        <li
          key={s.status}
          aria-current={i === current ? "step" : undefined}
          className={clsx(
            "border-ink px-4 py-3 lg:px-6",
            i > 0 && "border-l",
            i < current && "bg-paper-2",
            i === current && "bg-ink text-paper",
          )}
        >
          <span className={clsx("font-mono text-[11px]", i === current ? "text-signal" : "text-muted")}>
            {String(i + 1).padStart(2, "0")} {i < current ? "✓" : ""}
          </span>
          <span className="block text-[13px] font-medium">{s.label}</span>
        </li>
      ))}
    </ol>
  );
}
