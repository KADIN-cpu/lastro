import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { ErrorBlock, PageHeader, Section } from "@/components/ui/Page";
import { Tag } from "@/components/ui/Tag";
import { useAuth } from "@/features/auth/useAuth";
import { ApiError } from "@/lib/api";
import { formatDateTime, relativeTime } from "@/lib/format";
import { atLeast, providerLabel, roleLabel } from "@/lib/labels";
import type { Role, User } from "@/types";
import { useAccessRequests, useReviewAccess } from "./api";

const providerHelp: Record<User["provider"], string> = {
  local: "Criou senha no formulário de solicitação",
  ldap: "Entrou com usuário de rede (Active Directory)",
  entra: "Entrou com conta Microsoft (Entra ID)",
};

export function AccessRequestsPage() {
  const { data, error, isPending, refetch } = useAccessRequests();

  return (
    <>
      <PageHeader
        index="06"
        section="Controle"
        title="Solicitações"
        description="Pessoas que pediram acesso ou entraram pela primeira vez com a conta da rede ou da Microsoft. Ninguém entra no sistema antes de ser aprovado aqui."
      />
      <Section>
        {error ? (
          <ErrorBlock error={error} onRetry={() => refetch()} />
        ) : isPending || !data ? (
          <div className="h-40 animate-pulse border-y border-ink bg-paper-2" />
        ) : data.length === 0 ? (
          <div className="border-y border-ink py-14 text-center">
            <p className="label mb-2">Fila vazia</p>
            <p className="text-[15px] font-semibold">Nenhuma solicitação aguardando análise.</p>
          </div>
        ) : (
          <ul className="border-t border-ink">
            {data.map((u) => (
              <RequestRow key={u.id} user={u} />
            ))}
          </ul>
        )}
      </Section>
    </>
  );
}

function RequestRow({ user }: { user: User }) {
  const { user: me } = useAuth();
  const review = useReviewAccess();
  const [role, setRole] = useState<Role>("operator");
  const [error, setError] = useState<string | null>(null);
  const grantable = (Object.keys(roleLabel) as Role[]).filter((r) => r !== "admin" || atLeast(me?.role, "admin"));

  async function decide(approve: boolean) {
    if (!approve && !window.confirm(`Recusar o acesso de ${user.name}?`)) return;
    setError(null);
    try {
      await review.mutateAsync({ id: user.id, approve, role: approve ? role : undefined });
    } catch (err) {
      setError(err instanceof ApiError ? (Object.values(err.fields)[0] ?? err.message) : "Falha ao salvar a decisão.");
    }
  }

  return (
    <li className="grid gap-4 border-b border-ink py-5 lg:grid-cols-[1fr_auto] lg:items-center">
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-[17px] font-semibold">{user.name}</span>
          <Tag tone={user.provider === "local" ? "outline" : "ink"}>{providerLabel[user.provider]}</Tag>
          <span className="font-mono text-[12px] text-muted" title={formatDateTime(user.created_at)}>
            {relativeTime(user.created_at)}
          </span>
        </div>
        <p className="mt-1 font-mono text-[13px]">{user.email}</p>
        <p className="mt-2 max-w-[70ch] text-[14px]">
          {user.access_note ? <>“{user.access_note}”</> : <span className="text-muted">Sem observação.</span>}
        </p>
        <p className="mt-1 text-[12px] text-muted">{providerHelp[user.provider]}</p>
        {error ? (
          <p role="alert" className="mt-2 font-mono text-[11px] text-signal-ink">
            ▲ {error}
          </p>
        ) : null}
      </div>

      <div className="flex flex-wrap items-end gap-3">
        <label className="flex flex-col gap-1.5">
          <span className="label text-ink">Perfil</span>
          <select
            value={role}
            onChange={(e) => setRole(e.target.value as Role)}
            className="h-10 border border-ink bg-paper px-3 text-[14px]"
          >
            {grantable.map((r) => (
              <option key={r} value={r}>
                {roleLabel[r]}
              </option>
            ))}
          </select>
        </label>
        <Button variant="danger" onClick={() => decide(false)} disabled={review.isPending}>
          Recusar
        </Button>
        <Button
          variant="signal"
          onClick={() => decide(true)}
          loading={review.isPending && review.variables?.approve === true}
          disabled={review.isPending}
        >
          Aprovar
        </Button>
      </div>
    </li>
  );
}
