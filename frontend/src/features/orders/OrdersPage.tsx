import { clsx } from "clsx";
import { useNavigate, useSearchParams, Link } from "react-router";
import { ErrorBlock, PageHeader, Pagination, Section, Toolbar } from "@/components/ui/Page";
import { EmptyRow, SkeletonRows, Table, Td, Th, Tr } from "@/components/ui/Table";
import { OrderStatusTag } from "@/components/ui/Tag";
import { formatDate, formatMoney, relativeTime } from "@/lib/format";
import { orderStatusLabel } from "@/lib/labels";
import type { OrderStatus } from "@/types";
import { useOrders } from "./api";

const tabs: (OrderStatus | "")[] = ["", "submitted", "approved", "draft", "received", "cancelled"];

export function OrdersPage() {
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const status = (params.get("status") ?? "") as OrderStatus | "";
  const page = Number(params.get("page") ?? 1);
  const { data, error, isPending, refetch } = useOrders({ status, page });

  return (
    <>
      <PageHeader
        index="04"
        section="Compras"
        title="Pedidos de compra"
        description="Rascunho → aprovação do gestor → recebimento. Ao receber, o saldo entra no estoque automaticamente."
        actions={
          <Link
            to="/pedidos/novo"
            className="inline-flex h-10 items-center border-2 border-ink bg-ink px-4 font-mono text-[13px] font-medium uppercase tracking-[0.08em] text-paper shadow-[var(--shadow-hard-signal)] hover:bg-paper hover:text-ink"
          >
            + Novo pedido
          </Link>
        }
      />
      <Section>
        <Toolbar>
          <div role="tablist" aria-label="Filtrar por status" className="flex flex-wrap border border-ink">
            {tabs.map((t, i) => (
              <button
                key={t || "all"}
                role="tab"
                aria-selected={status === t}
                onClick={() => setParams(t ? { status: t } : {})}
                className={clsx(
                  "h-10 px-3 font-mono text-[12px] uppercase tracking-[0.06em]",
                  i > 0 && "border-l border-ink",
                  status === t ? "bg-ink text-paper" : "hover:bg-paper-2",
                )}
              >
                {t ? orderStatusLabel[t] : "Todos"}
              </button>
            ))}
          </div>
        </Toolbar>

        {error ? (
          <ErrorBlock error={error} onRetry={() => refetch()} />
        ) : (
          <>
            <Table>
              <thead>
                <tr>
                  <Th>Pedido</Th>
                  <Th>Fornecedor</Th>
                  <Th>Status</Th>
                  <Th align="right" className="hidden sm:table-cell">Itens</Th>
                  <Th align="right">Total</Th>
                  <Th className="hidden md:table-cell">Previsão</Th>
                  <Th className="hidden lg:table-cell">Criado</Th>
                </tr>
              </thead>
              <tbody>
                {isPending || !data ? (
                  <SkeletonRows cols={7} />
                ) : data.data.length === 0 ? (
                  <EmptyRow cols={7} title="Nenhum pedido neste status" />
                ) : (
                  data.data.map((o) => (
                    <Tr key={o.id} interactive onClick={() => navigate(`/pedidos/${o.id}`)}>
                      <Td mono className="whitespace-nowrap font-medium">
                        <Link to={`/pedidos/${o.id}`} className="hover:underline" onClick={(e) => e.stopPropagation()}>
                          {o.code}
                        </Link>
                      </Td>
                      <Td>{o.supplier_name}</Td>
                      <Td><OrderStatusTag status={o.status} /></Td>
                      <Td align="right" mono className="hidden sm:table-cell">{o.item_count}</Td>
                      <Td align="right" mono>{formatMoney(o.total_cents)}</Td>
                      <Td mono className="hidden text-muted md:table-cell">{o.expected_at ? formatDate(o.expected_at) : "—"}</Td>
                      <Td className="hidden whitespace-nowrap text-muted lg:table-cell">
                        {relativeTime(o.created_at)} · {o.created_by_name.split(" ")[0]}
                      </Td>
                    </Tr>
                  ))
                )}
              </tbody>
            </Table>
            {data ? (
              <Pagination
                page={page}
                perPage={data.meta.per_page}
                total={data.meta.total}
                onChange={(p) => setParams({ ...(status ? { status } : {}), page: String(p) })}
              />
            ) : null}
          </>
        )}
      </Section>
    </>
  );
}
