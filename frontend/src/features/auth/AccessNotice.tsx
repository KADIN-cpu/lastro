import { clsx } from "clsx";

export interface Notice {
  kind: "pending" | "denied" | "error" | "success";
  text: string;
}

const titles: Record<Notice["kind"], string> = {
  pending: "Aguardando aprovação",
  denied: "Acesso não liberado",
  error: "Não foi possível entrar",
  success: "Solicitação enviada",
};

export function AccessNotice({ notice }: { notice: Notice }) {
  const strong = notice.kind === "pending" || notice.kind === "success";
  return (
    <div
      role={notice.kind === "error" || notice.kind === "denied" ? "alert" : "status"}
      className={clsx("border-l-4 px-4 py-3", strong ? "border-signal bg-paper-2" : "border-ink bg-paper-2")}
    >
      <p className={clsx("label mb-1", strong ? "text-signal-ink" : "text-ink")}>{titles[notice.kind]}</p>
      <p className="text-[14px] leading-snug">{notice.text}</p>
    </div>
  );
}
