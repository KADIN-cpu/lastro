import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router";
import { Button } from "@/components/ui/Button";
import { TextAreaField, TextField } from "@/components/ui/Field";
import { applyServerErrors } from "@/lib/forms";
import { AccessNotice } from "./AccessNotice";
import { useRegister } from "./api";
import { requestAccessSchema, type RequestAccessValues } from "./schema";

export function RequestAccessPage() {
  const requestAccess = useRegister();
  const [sentTo, setSentTo] = useState<string | null>(null);
  const form = useForm<RequestAccessValues>({
    resolver: zodResolver(requestAccessSchema),
    defaultValues: { name: "", email: "", password: "", confirm: "", note: "" },
  });
  const { handleSubmit, formState: { errors } } = form;

  const onSubmit = handleSubmit(async ({ confirm: _confirm, ...payload }) => {
    try {
      await requestAccess.mutateAsync(payload);
      setSentTo(payload.email);
    } catch (err) {
      applyServerErrors(err, form.setError);
    }
  });

  return (
    <main className="min-h-dvh">
      <header className="flex items-center justify-between border-b-2 border-ink px-6 py-4 lg:px-10">
        <Link to="/login" className="display text-[26px] leading-none">
          Lastro
        </Link>
        <Link to="/login" className="label text-ink underline decoration-ink/30 underline-offset-4 hover:decoration-signal">
          ← Voltar ao login
        </Link>
      </header>

      <div className="grid lg:grid-cols-[1fr_1.1fr]">
        <section className="border-b border-ink px-6 py-10 lg:border-b-0 lg:border-r lg:px-10 lg:py-14">
          <p className="label mb-3">
            <span className="text-signal">▪</span> Acesso / Novo usuário
          </p>
          <h1 className="display text-[clamp(2.6rem,6vw,5rem)]">Solicitar acesso</h1>
          <p className="mt-5 max-w-[46ch] text-[15px] text-muted">
            Crie sua senha e conte em uma linha para que você precisa do sistema. Um gestor ou
            administrador vai analisar o pedido e definir o seu perfil.
          </p>
          <ol className="mt-10 max-w-md divide-y divide-ink/15 border-y border-ink">
            {[
              ["01", "Você envia o pedido", "Nome, e-mail corporativo e senha."],
              ["02", "O responsável analisa", "Aprova com o perfil certo ou recusa."],
              ["03", "Você entra", "Com o mesmo e-mail e a senha que criou."],
            ].map(([n, title, text]) => (
              <li key={n} className="grid grid-cols-[2.5rem_1fr] gap-2 py-3">
                <span className="font-mono text-[12px] text-signal">{n}</span>
                <span>
                  <span className="block font-semibold">{title}</span>
                  <span className="text-[13px] text-muted">{text}</span>
                </span>
              </li>
            ))}
          </ol>
          <p className="mt-6 max-w-[46ch] text-[13px] text-muted">
            Tem usuário de rede da empresa? Não precisa se cadastrar: entre pela aba{" "}
            <strong className="text-ink">Rede</strong> no login e o pedido é criado sozinho.
          </p>
        </section>

        <section className="px-6 py-10 lg:px-12 lg:py-14">
          {sentTo ? (
            <div className="max-w-[440px]">
              <AccessNotice
                notice={{
                  kind: "success",
                  text: `Recebemos o pedido de ${sentTo}. Você poderá entrar assim que o responsável aprovar.`,
                }}
              />
              <Link
                to="/login"
                className="mt-6 inline-flex h-11 items-center border-2 border-ink bg-ink px-5 font-mono text-[13px] uppercase tracking-[0.08em] text-paper hover:bg-paper hover:text-ink"
              >
                Ir para o login →
              </Link>
            </div>
          ) : (
            <form onSubmit={onSubmit} noValidate className="grid max-w-[440px] gap-5">
              <TextField label="Nome completo" autoComplete="name" error={errors.name?.message} {...form.register("name")} />
              <TextField
                label="E-mail corporativo"
                type="email"
                autoComplete="email"
                error={errors.email?.message}
                {...form.register("email")}
              />
              <div className="grid gap-5 sm:grid-cols-2">
                <TextField
                  label="Crie uma senha"
                  type="password"
                  autoComplete="new-password"
                  hint="Mínimo de 8 caracteres"
                  error={errors.password?.message}
                  {...form.register("password")}
                />
                <TextField
                  label="Repita a senha"
                  type="password"
                  autoComplete="new-password"
                  error={errors.confirm?.message}
                  {...form.register("confirm")}
                />
              </div>
              <TextAreaField
                label="Setor e motivo do acesso"
                placeholder="Ex.: Auxiliar do almoxarifado da filial Campinas"
                error={errors.note?.message}
                {...form.register("note")}
              />
              {errors.root ? (
                <AccessNotice notice={{ kind: "error", text: errors.root.message ?? "" }} />
              ) : null}
              <Button type="submit" variant="signal" loading={requestAccess.isPending} className="h-12">
                Enviar pedido de acesso
              </Button>
            </form>
          )}
        </section>
      </div>
    </main>
  );
}
