import { clsx } from "clsx";
import { useState } from "react";
import { useNavigate, useSearchParams } from "react-router";
import { Button } from "@/components/ui/Button";
import { SearchInput, SelectField } from "@/components/ui/Field";
import { ErrorBlock, PageHeader, Pagination, Section, Toolbar } from "@/components/ui/Page";
import { EmptyRow, SkeletonRows, Table, Td, Th, Tr } from "@/components/ui/Table";
import { Tag } from "@/components/ui/Tag";
import { useCan } from "@/features/auth/useAuth";
import { api } from "@/lib/api";
import { formatInt, formatMoney } from "@/lib/format";
import { useDebouncedValue } from "@/lib/useDebouncedValue";
import { useCategories, useProducts } from "./api";
import { ProductForm } from "./ProductForm";

export function ProductsPage() {
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const canEdit = useCan("manager");
  const [creating, setCreating] = useState(false);
  const [exporting, setExporting] = useState(false);

  const [search, setSearch] = useState(params.get("q") ?? "");
  const q = useDebouncedValue(search, 300);
  const category = params.get("category") ?? "";
  const low = params.get("low") === "true";
  const page = Number(params.get("page") ?? 1);

  const filters = { q, category, low, page };
  const { data, error, isPending, isPlaceholderData, refetch } = useProducts(filters);
  const { data: meta } = useCategories();

  function setParam(key: string, value: string | null) {
    setParams((prev) => {
      const next = new URLSearchParams(prev);
      if (value) next.set(key, value);
      else next.delete(key);
      if (key !== "page") next.delete("page");
      return next;
    });
  }

  async function exportCsv() {
    setExporting(true);
    try {
      await api.download("/products/export.csv", { q, category, low });
    } finally {
      setExporting(false);
    }
  }

  return (
    <>
      <PageHeader
        index="02"
        section="Operação"
        title="Produtos"
        description="Catálogo do almoxarifado com saldo, mínimo e custo de reposição. Clique em um item para ver o histórico."
        actions={
          <>
            <Button variant="ghost" onClick={exportCsv} loading={exporting}>
              Exportar CSV
            </Button>
            {canEdit ? <Button onClick={() => setCreating(true)}>+ Novo produto</Button> : null}
          </>
        }
      />

      <Section>
        <Toolbar>
          <SearchInput
            label="Buscar por nome ou SKU"
            className="w-full sm:w-80"
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setParam("q", e.target.value || null);
            }}
          />
          <SelectField
            label="Categoria"
            wrapperClassName="w-48"
            value={category}
            onChange={(e) => setParam("category", e.target.value || null)}
          >
            <option value="">Todas</option>
            {meta?.data.map((c) => (
              <option key={c} value={c}>
                {c}
              </option>
            ))}
          </SelectField>
          <button
            type="button"
            aria-pressed={low}
            onClick={() => setParam("low", low ? null : "true")}
            className={clsx(
              "h-10 border border-ink px-3 font-mono text-[12px] uppercase tracking-[0.08em]",
              low ? "bg-signal text-ink" : "hover:bg-paper-2",
            )}
          >
            {low ? "■" : "□"} Só abaixo do mínimo
          </button>
        </Toolbar>

        {error ? (
          <ErrorBlock error={error} onRetry={() => refetch()} />
        ) : (
          <div className={clsx("transition-opacity", isPlaceholderData && "opacity-60")}>
            <Table>
              <thead>
                <tr>
                  <Th>SKU</Th>
                  <Th>Produto</Th>
                  <Th className="hidden md:table-cell">Categoria</Th>
                  <Th align="right">Saldo</Th>
                  <Th align="right" className="hidden sm:table-cell">Mínimo</Th>
                  <Th align="right" className="hidden lg:table-cell">Custo</Th>
                  <Th align="right" className="hidden lg:table-cell">Valor</Th>
                </tr>
              </thead>
              <tbody>
                {isPending || !data ? (
                  <SkeletonRows cols={7} />
                ) : data.data.length === 0 ? (
                  <EmptyRow cols={7} title="Nenhum produto encontrado">
                    Ajuste a busca ou os filtros.
                  </EmptyRow>
                ) : (
                  data.data.map((p) => {
                    const below = p.active && p.quantity <= p.min_stock;
                    return (
                      <Tr key={p.id} interactive onClick={() => navigate(`/produtos/${p.id}`)}>
                        <Td mono className="whitespace-nowrap">
                          <a
                            href={`/produtos/${p.id}`}
                            onClick={(e) => {
                              e.preventDefault();
                              navigate(`/produtos/${p.id}`);
                            }}
                            className="hover:underline"
                          >
                            {p.sku}
                          </a>
                        </Td>
                        <Td>
                          <span className={clsx("font-medium", !p.active && "text-muted line-through")}>{p.name}</span>
                          {!p.active ? <Tag tone="muted" className="ml-2">Inativo</Tag> : null}
                        </Td>
                        <Td className="hidden text-muted md:table-cell">{p.category}</Td>
                        <Td align="right" mono>
                          <span className={clsx(below && "bg-signal px-1.5 py-0.5 font-semibold")}>{formatInt(p.quantity)}</span>{" "}
                          <span className="text-muted">{p.unit}</span>
                        </Td>
                        <Td align="right" mono className="hidden text-muted sm:table-cell">
                          {formatInt(p.min_stock)}
                        </Td>
                        <Td align="right" mono className="hidden lg:table-cell">
                          {formatMoney(p.cost_cents)}
                        </Td>
                        <Td align="right" mono className="hidden lg:table-cell">
                          {formatMoney(p.quantity * p.cost_cents)}
                        </Td>
                      </Tr>
                    );
                  })
                )}
              </tbody>
            </Table>
            {data ? (
              <Pagination
                page={data.meta.page}
                perPage={data.meta.per_page}
                total={data.meta.total}
                onChange={(p) => setParam("page", String(p))}
              />
            ) : null}
          </div>
        )}
      </Section>

      <ProductForm open={creating} onClose={() => setCreating(false)} />
    </>
  );
}
