import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Navigate, useLocation, useNavigate } from "react-router";
import { z } from "zod";
import { Button } from "@/components/ui/Button";
import { TextField } from "@/components/ui/Field";
import { ApiError } from "@/lib/api";
import { useAuth } from "./useAuth";

const schema = z.object({
  email: z.string().trim().min(1, "Informe o e-mail").email("E-mail inválido"),
  password: z.string().min(1, "Informe a senha"),
});
type FormValues = z.infer<typeof schema>;

const demoAccounts = [
  { email: "estoque@lastro.dev", role: "Estoquista" },
  { email: "gestor@lastro.dev", role: "Gestor" },
  { email: "admin@lastro.dev", role: "Administrador" },
];

export function LoginPage() {
  const { status, login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    setValue,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({ resolver: zodResolver(schema) });

  if (status === "authenticated") return <Navigate to="/" replace />;

  const onSubmit = handleSubmit(async ({ email, password }) => {
    setFormError(null);
    try {
      await login(email, password);
      const from = (location.state as { from?: string } | null)?.from ?? "/";
      navigate(from, { replace: true });
    } catch (err) {
      setFormError(err instanceof ApiError ? err.message : "Não foi possível entrar.");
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
            ["Saldo", "Em tempo real"],
            ["Compras", "Com aprovação"],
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
        <div className="mx-auto w-full max-w-[380px]">
          <p className="display mb-1 text-[40px] lg:hidden">Lastro</p>
          <p className="label mb-6">Acesso restrito</p>
          <h1 className="mb-8 text-[26px] font-bold leading-tight">Entrar no sistema</h1>

          <form onSubmit={onSubmit} noValidate className="flex flex-col gap-5">
            <TextField
              label="E-mail corporativo"
              type="email"
              autoComplete="username"
              error={errors.email?.message}
              {...register("email")}
            />
            <TextField
              label="Senha"
              type="password"
              autoComplete="current-password"
              error={errors.password?.message}
              {...register("password")}
            />
            {formError ? (
              <p role="alert" className="border-l-4 border-signal bg-paper-2 px-3 py-2 text-[14px]">
                {formError}
              </p>
            ) : null}
            <Button type="submit" variant="signal" loading={isSubmitting} className="mt-2 h-12">
              Entrar →
            </Button>
          </form>

          <div className="mt-10 border-t border-ink pt-4">
            <p className="label mb-3">Contas de demonstração · senha lastro123</p>
            <ul className="divide-y divide-ink/15 border-y border-ink/15">
              {demoAccounts.map((acc) => (
                <li key={acc.email}>
                  <button
                    type="button"
                    onClick={() => {
                      setValue("email", acc.email);
                      setValue("password", "lastro123");
                    }}
                    className="flex w-full items-center justify-between px-1 py-2 text-left text-[13px] hover:bg-paper-2"
                  >
                    <span className="font-mono">{acc.email}</span>
                    <span className="label">{acc.role}</span>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>
    </main>
  );
}
