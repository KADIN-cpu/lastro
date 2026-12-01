import { clsx } from "clsx";
import { useState } from "react";
import { Link, useParams } from "react-router";
import { Button } from "@/components/ui/Button";
import { ErrorBlock, Pagination, Section } from "@/components/ui/Page";
import { EmptyRow, SkeletonRows, Table, Td, Th } from "@/components/ui/Table";
import { Delta, MovementTag, Tag } from "@/components/ui/Tag";
import { useCan } from "@/features/auth/useAuth";
import { MovementForm } from "@/features/movements/MovementForm";
import { formatDateTime, formatInt, formatMoney } from "@/lib/format";
import { useProduct, useProductMovements } from "./api";
import { ProductForm } from "./ProductForm";

export function ProductDetailPage() {
  const id = Number(useParams().id);
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState(false);
  const [moving, setMoving] = useState(false);
  const canEdit = useCan("manager");
  const { data: product, error, refetch } = useProduct(id);
  const history = useProductMovements(id, page);

  if (error) {
    return (
      <Section>
        <ErrorBlock error={error} onRetry={() => refetch()} />
      </Section>
    );
  }

  const below = product ? product.active && product.quantity <= product.min_stock : false;

  return (
    <>
      <header className="border-b border-ink">
        <div className="flex items-center gap-2 border-b border-ink/15 px-6 py-2 lg:px-10">
          <Link to="/produtos" className="label hover:text-ink">
            ← Produtos
          </Link>
          <span className="label">/ {product?.sku ?? "…"}</span>
        </div>
        <div className="flex flex-col gap-5 px-6 pb-6 pt-7 lg:flex-row lg:items-end lg:justify-between lg:px-10">
          <div>
            <p className="mb-2 flex flex-wrap items-center gap-2">
              <span className="font-mono text-[13px]">{product?.sku}</span>
              {product && !product.active ? <Tag tone="muted">Inativo</Tag> : null}
              {below ? <Tag tone="signal">Abaixo do mínimo</Tag> : null}
            </p>
            <h1 className="display max-w-4xl text-[clamp(2rem,4.2vw,3.5rem)]">{product?.name ?? " "}</h1>
          </div>
          <div className="flex gap-3">
            {canEdit ? (
              <Button variant="ghost" onClick={() => setEditing(true)} disabled={!product}>
                Editar
              </Button>
            ) : null}
            <Button onClick={() => setMoving(true)} disabled={!product}>
              Movimentar
            </Button>
          </div>
        </div>
      </header>

      <dl className="grid grid-cols-2 gap-px border-b border-ink bg-ink md:grid-cols-4">
        {[
          { label: "Saldo", value: product ? `${formatInt(product.quantity)} ${product.unit}` : "", alert: below },
          { label: "Estoque mínimo", value: product ? `${formatInt(product.min_stock)} ${product.unit}` : "" },
          { label: "Custo unitário", value: product ? formatMoney(product.cost_cents) : "" },
          { label: "Valor em estoque", value: product ? formatMoney(product.quantity * product.cost_cents) : "" },
        ].map((c) => (
          <div key={c.label} className={clsx("px-6 py-4 lg:px-10", c.alert ? "bg-signal" : "bg-paper")}>
            <dt className={clsx("label", c.alert && "text-ink")}>{c.label}</dt>
            <dd className="mt-2 font-mono text-[22px] font-medium">{c.value || "—"}</dd>
          </div>
        ))}
      </dl>

      <div className="grid xl:grid-cols-[1fr_320px]">
        <Section className="xl:border-r xl:border-ink">
          <h2 className="mb-3 text-[17px] font-bold">Histórico de movimentações</h2>
          <Table>
            <thead>
              <tr>
                <Th>Data</Th>
                <Th>Tipo</Th>
                <Th>Motivo</Th>
                <Th align="right">Qtd.</Th>
                <Th align="right">Saldo</Th>
                <Th className="hidden md:table-cell">Responsável</Th>
              </tr>
            </thead>
            <tbody>
              {history.isPending || !history.data ? (
                <SkeletonRows cols={6} rows={5} />
              ) : history.data.data.length === 0 ? (
                <EmptyRow cols={6} title="Nenhuma movimentação ainda" />
              ) : (
                history.data.data.map((m) => (
                  <tr key={m.id}>
                    <Td mono className="whitespace-nowrap text-muted">{formatDateTime(m.created_at)}</Td>
                    <Td><MovementTag type={m.type} /></Td>
                    <Td className="max-w-[280px] truncate">
                      {m.purchase_order_id ? (
                        <Link to={`/pedidos/${m.purchase_order_id}`} className="underline decoration-ink/30 underline-offset-4 hover:decoration-signal">
                          {m.reason}
                        </Link>
                      ) : (
                        m.reason || <span className="text-muted">—</span>
                      )}
                    </Td>
                    <Td align="right"><Delta value={m.delta} /></Td>
                    <Td align="right" mono>{formatInt(m.balance_after)}</Td>
                    <Td className="hidden text-muted md:table-cell">{m.user_name}</Td>
                  </tr>
                ))
              )}
            </tbody>
          </Table>
          {history.data ? (
            <Pagination page={page} perPage={history.data.meta.per_page} total={history.data.meta.total} onChange={setPage} />
          ) : null}
        </Section>

        <aside className="border-t border-ink px-6 py-6 xl:border-t-0 lg:px-8">
          <h2 className="label mb-3 text-ink">Ficha</h2>
          <dl className="divide-y divide-ink/15 border-y border-ink text-[14px]">
            {[
              ["Categoria", product?.category],
              ["Unidade", product?.unit],
              ["Fornecedor", product?.supplier_name ?? "Não definido"],
              ["Cadastrado em", product ? formatDateTime(product.created_at) : ""],
              ["Atualizado em", product ? formatDateTime(product.updated_at) : ""],
            ].map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4 py-2.5">
                <dt className="text-muted">{k}</dt>
                <dd className="text-right font-medium">{v}</dd>
              </div>
            ))}
          </dl>
          {product?.supplier_id ? (
            <Link
              to={`/pedidos/novo?fornecedor=${product.supplier_id}&produto=${product.id}`}
              className="mt-5 block border-2 border-ink px-4 py-3 font-mono text-[12px] uppercase tracking-[0.08em] hover:bg-ink hover:text-paper"
            >
              Comprar deste fornecedor →
            </Link>
          ) : null}
        </aside>
      </div>

      {product ? (
        <>
          <ProductForm open={editing} onClose={() => setEditing(false)} product={product} />
          <MovementForm open={moving} onClose={() => setMoving(false)} product={product} />
        </>
      ) : null}
    </>
  );
}
