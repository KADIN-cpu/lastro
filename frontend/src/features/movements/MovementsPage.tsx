import { clsx } from "clsx";
import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/Button";
import { ErrorBlock, PageHeader, Pagination, Section, Toolbar } from "@/components/ui/Page";
import { EmptyRow, SkeletonRows, Table, Td, Th } from "@/components/ui/Table";
import { Delta, MovementTag } from "@/components/ui/Tag";
import { formatDateTime, formatInt } from "@/lib/format";
import type { MovementType } from "@/types";
import { useMovements } from "./api";
import { MovementForm } from "./MovementForm";

const filters: { value: MovementType | ""; label: string }[] = [
  { value: "", label: "Todas" },
  { value: "in", label: "Entradas" },
  { value: "out", label: "Saídas" },
  { value: "adjust", label: "Ajustes" },
];

export function MovementsPage() {
  const [type, setType] = useState<MovementType | "">("");
  const [page, setPage] = useState(1);
  const [open, setOpen] = useState(false);
  const { data, error, isPending, refetch } = useMovements({ type, page });

  return (
    <>
      <PageHeader
        index="03"
        section="Operação"
        title="Movimentações"
        description="Livro-razão do estoque. Cada linha é imutável: correções entram como um novo ajuste, nunca editando o passado."
        actions={<Button onClick={() => setOpen(true)}>+ Registrar</Button>}
      />
      <Section>
        <Toolbar>
          <div role="tablist" aria-label="Filtrar por tipo" className="flex border border-ink">
            {filters.map((f, i) => (
              <button
                key={f.value}
                role="tab"
                aria-selected={type === f.value}
                onClick={() => {
                  setType(f.value);
                  setPage(1);
                }}
                className={clsx(
                  "h-10 px-4 font-mono text-[12px] uppercase tracking-[0.08em]",
                  i > 0 && "border-l border-ink",
                  type === f.value ? "bg-ink text-paper" : "hover:bg-paper-2",
                )}
              >
                {f.label}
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
                  <Th>Data</Th>
                  <Th>Tipo</Th>
                  <Th>Produto</Th>
                  <Th className="hidden lg:table-cell">Motivo</Th>
                  <Th align="right">Qtd.</Th>
                  <Th align="right">Saldo</Th>
                  <Th className="hidden md:table-cell">Responsável</Th>
                </tr>
              </thead>
              <tbody>
                {isPending || !data ? (
                  <SkeletonRows cols={7} />
                ) : data.data.length === 0 ? (
                  <EmptyRow cols={7} title="Nenhuma movimentação neste filtro" />
                ) : (
                  data.data.map((m) => (
                    <tr key={m.id}>
                      <Td mono className="whitespace-nowrap text-muted">{formatDateTime(m.created_at)}</Td>
                      <Td><MovementTag type={m.type} /></Td>
                      <Td>
                        <Link to={`/produtos/${m.product_id}`} className="font-medium hover:underline">
                          {m.product_name}
                        </Link>
                        <span className="ml-2 font-mono text-[11px] text-muted">{m.product_sku}</span>
                      </Td>
                      <Td className="hidden max-w-[260px] truncate text-muted lg:table-cell">{m.reason || "—"}</Td>
                      <Td align="right"><Delta value={m.delta} /></Td>
                      <Td align="right" mono>{formatInt(m.balance_after)}</Td>
                      <Td className="hidden text-muted md:table-cell">{m.user_name}</Td>
                    </tr>
                  ))
                )}
              </tbody>
            </Table>
            {data ? (
              <Pagination page={page} perPage={data.meta.per_page} total={data.meta.total} onChange={setPage} />
            ) : null}
          </>
        )}
      </Section>
      <MovementForm open={open} onClose={() => setOpen(false)} />
    </>
  );
}
