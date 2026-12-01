import { useState } from "react";
import { Link } from "react-router";
import { ErrorBlock, PageHeader, Pagination, Section } from "@/components/ui/Page";
import { SkeletonRows, Table, Td, Th } from "@/components/ui/Table";
import { formatDateTime } from "@/lib/format";
import type { AuditEntry } from "@/types";
import { useAudit } from "./api";

const actionLabel: Record<string, string> = {
  "product.created": "cadastrou o produto",
  "product.updated": "alterou o produto",
  "movement.created": "movimentou o estoque de",
  "supplier.created": "cadastrou o fornecedor",
  "supplier.updated": "alterou o fornecedor",
  "order.created": "criou o pedido",
  "order.updated": "editou o pedido",
  "order.submitted": "enviou para aprovação o pedido",
  "order.approved": "aprovou o pedido",
  "order.draft": "devolveu para ajuste o pedido",
  "order.received": "recebeu o pedido",
  "order.cancelled": "cancelou o pedido",
  "user.created": "criou o usuário",
  "user.updated": "alterou o usuário",
};

function target(e: AuditEntry) {
  switch (e.entity) {
    case "product":
      return { to: `/produtos/${e.entity_id}`, label: `produto #${e.entity_id}` };
    case "purchase_order":
      return { to: `/pedidos/${e.entity_id}`, label: `PC-${String(e.entity_id).padStart(5, "0")}` };
    case "supplier":
      return { to: "/fornecedores", label: `fornecedor #${e.entity_id}` };
    default:
      return { to: "/usuarios", label: `usuário #${e.entity_id}` };
  }
}

export function AuditPage() {
  const [page, setPage] = useState(1);
  const { data, error, isPending, refetch } = useAudit(page);

  return (
    <>
      <PageHeader
        index="07"
        section="Controle"
        title="Auditoria"
        description="Quem fez o quê e quando. Os registros são gravados na mesma transação da alteração e não podem ser editados."
      />
      <Section>
        {error ? (
          <ErrorBlock error={error} onRetry={() => refetch()} />
        ) : (
          <>
            <Table>
              <thead>
                <tr>
                  <Th>Quando</Th>
                  <Th>Evento</Th>
                  <Th className="hidden lg:table-cell">Detalhe</Th>
                </tr>
              </thead>
              <tbody>
                {isPending || !data ? (
                  <SkeletonRows cols={3} rows={10} />
                ) : (
                  data.data.map((e) => {
                    const t = target(e);
                    return (
                      <tr key={e.id}>
                        <Td mono className="w-40 whitespace-nowrap text-muted">{formatDateTime(e.created_at)}</Td>
                        <Td>
                          <strong className="font-semibold">{e.user_name ?? "Sistema"}</strong>{" "}
                          {actionLabel[e.action] ?? e.action}{" "}
                          <Link to={t.to} className="font-mono text-[13px] underline decoration-ink/30 underline-offset-4 hover:decoration-signal">
                            {t.label}
                          </Link>
                        </Td>
                        <Td mono className="hidden max-w-[360px] truncate text-[12px] text-muted lg:table-cell">
                          {Object.entries(e.detail ?? {})
                            .filter(([, v]) => v !== null && typeof v !== "object")
                            .map(([k, v]) => `${k}=${String(v)}`)
                            .join("  ")}
                        </Td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </Table>
            {data ? <Pagination page={page} perPage={data.meta.per_page} total={data.meta.total} onChange={setPage} /> : null}
          </>
        )}
      </Section>
    </>
  );
}
