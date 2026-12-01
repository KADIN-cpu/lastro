import { zodResolver } from "@hookform/resolvers/zod";
import { clsx } from "clsx";
import { useRef, useState } from "react";
import { useForm, type Resolver } from "react-hook-form";
import { Link, Navigate, useLocation, useNavigate } from "react-router";
import { z } from "zod";
import { Button } from "@/components/ui/Button";
import { TextField } from "@/components/ui/Field";
import { ApiError } from "@/lib/api";
import { ENTRA_LOGIN_URL, useProviders } from "./api";
import { AccessNotice, type Notice } from "./AccessNotice";
import { useAuth } from "./useAuth";

type Method = "password" | "directory";

const passwordSchema = z.object({
  login: z.string().trim().min(1, "Informe o e-mail").email("E-mail inválido"),
  password: z.string().min(1, "Informe a senha"),
});
const directorySchema = z.object({
  login: z.string().trim().min(1, "Informe o usuário de rede"),
  password: z.string().min(1, "Informe a senha da rede"),
});
type FormValues = z.infer<typeof passwordSchema>;

const demo: Record<Method, { login: string; password: string; note: string }[]> = {
  password: [
    { login: "estoque@lastro.dev", password: "lastro123", note: "Estoquista" },
    { login: "gestor@lastro.dev", password: "lastro123", note: "Gestor" },
    { login: "admin@lastro.dev", password: "lastro123", note: "Administrador" },
    { login: "bruno.azevedo@lastro.dev", password: "lastro123", note: "Aguardando aprovação" },
  ],
  directory: [
    { login: "ana.souza", password: "Lastro@2026", note: "Aprovada" },
    { login: "carlos.mendes", password: "Lastro@2026", note: "Aguardando aprovação" },
    { login: "bruna.lima", password: "Lastro@2026", note: "Primeiro acesso" },
  ],
};

export function LoginPage() {
  const { status, login, loginWithDirectory } = useAuth();
  const { data: providers } = useProviders();
  const navigate = useNavigate();
  const location = useLocation();
  const [method, setMethod] = useState<Method>("password");
  const [notice, setNotice] = useState<Notice | null>(null);
  // The resolver reads the current tab, so one form serves both methods.
  const methodRef = useRef<Method>("password");
  const resolver: Resolver<FormValues> = (values, context, options) =>
    zodResolver(methodRef.current === "password" ? passwordSchema : directorySchema)(values, context, options);

  const directoryEnabled = providers?.ldap.enabled ?? false;
  const directoryLabel = providers?.ldap.label || "AD";

  const {
    register,
    handleSubmit,
    setValue,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver,
    defaultValues: { login: "", password: "" },
  });

  if (status === "authenticated") return <Navigate to="/" replace />;

  function switchMethod(next: Method) {
    methodRef.current = next;
    setMethod(next);
    setNotice(null);
    reset({ login: "", password: "" });
  }

  const onSubmit = handleSubmit(async ({ login: id, password }) => {
    setNotice(null);
    try {
      if (method === "password") await login(id, password);
      else await loginWithDirectory(id, password);
      const from = (location.state as { from?: string } | null)?.from ?? "/";
      navigate(from, { replace: true });
    } catch (err) {
      if (err instanceof ApiError && err.code === "pending_approval") {
        setNotice({
          kind: "pending",
          text:
            method === "directory"
              ? "Sua conta da rede foi reconhecida e o pedido de acesso foi registrado. Assim que um gestor aprovar, é só entrar de novo."
              : "Seu cadastro ainda está em análise. Assim que um gestor aprovar, você consegue entrar.",
        });
      } else if (err instanceof ApiError && err.code === "access_denied") {
        setNotice({ kind: "denied", text: err.message });
      } else {
        setNotice({ kind: "error", text: err instanceof ApiError ? err.message : "Não foi possível entrar." });
      }
    }
  });

  return (
    <main className="grid min-h-dvh lg:grid-cols-[1.15fr_1fr]">
      <section className="relative hidden flex-col justify-between border-r-2 border-ink bg-ink p-10 text-paper lg:flex">
        <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-paper/60">
          <span className="text-signal">▪</span> Lastro · Almoxarifado / Compras
        </p>
        <div>
          <p className="display text-[clamp(4rem,9vw,8.5rem)] text-paper">
            Cada item
            <br />
            tem um
            <br />
            <span className="text-signal">lastro.</span>
          </p>
          <p className="mt-8 max-w-[44ch] text-[15px] text-paper/70">
            Entradas, saídas, inventário e pedidos de compra num registro só. Toda alteração fica
            assinada por quem fez e quando fez.
          </p>
        </div>
        <dl className="grid grid-cols-3 border-t border-paper/25 pt-5 font-mono text-[11px] uppercase tracking-[0.1em]">
          {[
            ["Acesso", "Senha, AD ou Microsoft"],
            ["Novos usuários", "Com aprovação"],
            ["Auditoria", "Completa"],
          ].map(([k, v]) => (
            <div key={k}>
              <dt className="text-paper/50">{k}</dt>
              <dd className="mt-1 text-paper">{v}</dd>
            </div>
          ))}
        </dl>
      </section>

      <section className="flex flex-col justify-center px-6 py-12 sm:px-12">
        <div className="mx-auto w-full max-w-[400px]">
          <p className="display mb-1 text-[40px] lg:hidden">Lastro</p>
          <p className="label mb-6">Acesso restrito</p>
          <h1 className="mb-6 text-[26px] font-bold leading-tight">Entrar no sistema</h1>

          {directoryEnabled ? (
            <div role="tablist" aria-label="Forma de acesso" className="mb-6 grid grid-cols-2 border border-ink">
              {(
                [
                  ["password", "Conta Lastro"],
                  ["directory", `Rede · ${directoryLabel}`],
                ] as const
              ).map(([value, label], i) => (
                <button
                  key={value}
                  type="button"
                  role="tab"
                  aria-selected={method === value}
                  onClick={() => switchMethod(value)}
                  className={clsx(
                    "h-10 font-mono text-[12px] uppercase tracking-[0.08em]",
                    i > 0 && "border-l border-ink",
                    method === value ? "bg-ink text-paper" : "hover:bg-paper-2",
                  )}
                >
                  {label}
                </button>
              ))}
            </div>
          ) : null}

          <form onSubmit={onSubmit} noValidate className="flex flex-col gap-5">
            {method === "password" ? (
              <TextField
                key="email"
                label="E-mail corporativo"
                type="email"
                autoComplete="username"
                error={errors.login?.message}
                {...register("login")}
              />
            ) : (
              <TextField
                key="user"
                label="Usuário de rede"
                autoComplete="username"
                placeholder={`nome.sobrenome ou ${directoryLabel}\\nome.sobrenome`}
                hint="O mesmo usuário e senha que você usa para entrar no computador."
                error={errors.login?.message}
                {...register("login")}
              />
            )}
            <TextField
              label={method === "password" ? "Senha" : "Senha da rede"}
              type="password"
              autoComplete="current-password"
              error={errors.password?.message}
              {...register("password")}
            />
            {notice ? <AccessNotice notice={notice} /> : null}
            <Button type="submit" variant="signal" loading={isSubmitting} className="mt-1 h-12">
              Entrar →
            </Button>
          </form>

          <div className="my-6 flex items-center gap-3">
            <span className="h-px flex-1 bg-ink/20" />
            <span className="label">ou</span>
            <span className="h-px flex-1 bg-ink/20" />
          </div>

          {providers?.entra.enabled ? (
            <a
              href={ENTRA_LOGIN_URL}
              className="flex h-11 items-center justify-center gap-2 border-2 border-ink font-mono text-[13px] font-medium uppercase tracking-[0.08em] hover:bg-ink hover:text-paper"
            >
              Entrar com Microsoft
            </a>
          ) : (
            <div>
              <button
                type="button"
                disabled
                className="flex h-11 w-full items-center justify-center border-2 border-ink/30 font-mono text-[13px] uppercase tracking-[0.08em] text-muted"
              >
                Entrar com Microsoft
              </button>
              <p className="mt-1.5 text-[12px] text-muted">
                Desativado neste ambiente. Preencha <code className="font-mono">ENTRA_*</code> no .env para ligar.
              </p>
            </div>
          )}

          <p className="mt-6 text-[14px]">
            Ainda não tem acesso?{" "}
            <Link to="/solicitar-acesso" className="font-semibold underline decoration-signal decoration-2 underline-offset-4">
              Solicitar acesso
            </Link>
          </p>

          <div className="mt-10 border-t border-ink pt-4">
            <p className="label mb-3">
              Contas de demonstração · {method === "password" ? "senha lastro123" : `diretório ${directoryLabel}`}
            </p>
            <ul className="divide-y divide-ink/15 border-y border-ink/15">
              {demo[method].map((acc) => (
                <li key={acc.login}>
                  <button
                    type="button"
                    onClick={() => {
                      setValue("login", acc.login);
                      setValue("password", acc.password);
                      setNotice(null);
                    }}
                    className="flex w-full items-center justify-between gap-3 px-1 py-2 text-left text-[13px] hover:bg-paper-2"
                  >
                    <span className="truncate font-mono">{acc.login}</span>
                    <span className="label shrink-0">{acc.note}</span>
                  </button>
                </li>
              ))}
            </ul>
            {method === "directory" ? (
              <p className="mt-2 text-[12px] text-muted">Senha de todos: Lastro@2026</p>
            ) : null}
          </div>
        </div>
      </section>
    </main>
  );
}
