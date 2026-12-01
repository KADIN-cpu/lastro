import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "@/components/ui/Button";
import { Drawer } from "@/components/ui/Drawer";
import { SelectField, TextField } from "@/components/ui/Field";
import { ErrorBlock, PageHeader, Section } from "@/components/ui/Page";
import { SkeletonRows, Table, Td, Th } from "@/components/ui/Table";
import { Tag } from "@/components/ui/Tag";
import { useAuth } from "@/features/auth/useAuth";
import { applyServerErrors } from "@/lib/forms";
import { formatDate } from "@/lib/format";
import { providerLabel, roleLabel } from "@/lib/labels";
import type { Role } from "@/types";
import { useCreateUser, useUpdateUser, useUsers } from "./api";

const roles = Object.keys(roleLabel) as Role[];

const userSchema = z.object({
  name: z.string().trim().min(2, "Informe o nome"),
  email: z.string().trim().toLowerCase().email("E-mail inválido"),
  password: z.string().min(8, "Mínimo de 8 caracteres"),
  role: z.enum(["operator", "manager", "admin"]),
});
type UserForm = z.infer<typeof userSchema>;

export function UsersPage() {
  const { user: me } = useAuth();
  const { data, error, isPending, refetch } = useUsers();
  const update = useUpdateUser();
  const [creating, setCreating] = useState(false);

  return (
    <>
      <PageHeader
        index="08"
        section="Controle"
        title="Usuários"
        description="Estoquista lança movimentações e pedidos. Gestor também aprova compras e mantém cadastros. Administrador gerencia acessos."
        actions={<Button onClick={() => setCreating(true)}>+ Novo usuário</Button>}
      />
      <Section>
        {error ? (
          <ErrorBlock error={error} onRetry={() => refetch()} />
        ) : (
          <Table>
            <thead>
              <tr>
                <Th>Nome</Th>
                <Th className="hidden md:table-cell">E-mail</Th>
                <Th className="hidden sm:table-cell">Login</Th>
                <Th>Perfil</Th>
                <Th className="hidden lg:table-cell">Desde</Th>
                <Th align="right">Acesso</Th>
              </tr>
            </thead>
            <tbody>
              {isPending || !data ? (
                <SkeletonRows cols={6} rows={3} />
              ) : (
                data.map((u) => {
                  const self = u.id === me?.id;
                  return (
                    <tr key={u.id} className={u.active ? undefined : "text-muted"}>
                      <Td className="font-medium">
                        {u.name} {self ? <Tag className="ml-2">Você</Tag> : null}
                        {u.status === "rejected" ? <Tag tone="muted" className="ml-2">Recusado</Tag> : null}
                      </Td>
                      <Td mono className="hidden md:table-cell">{u.email}</Td>
                      <Td className="hidden sm:table-cell">
                        <Tag tone={u.provider === "local" ? "outline" : "ink"}>{providerLabel[u.provider]}</Tag>
                      </Td>
                      <Td>
                        <label className="sr-only" htmlFor={`role-${u.id}`}>Perfil de {u.name}</label>
                        <select
                          id={`role-${u.id}`}
                          value={u.role}
                          disabled={self || update.isPending}
                          onChange={(e) => update.mutate({ id: u.id, role: e.target.value as Role })}
                          className="h-8 border border-ink bg-paper px-2 text-[13px] disabled:border-transparent disabled:bg-transparent"
                        >
                          {roles.map((r) => (
                            <option key={r} value={r}>{roleLabel[r]}</option>
                          ))}
                        </select>
                      </Td>
                      <Td mono className="hidden text-muted lg:table-cell">{formatDate(u.created_at)}</Td>
                      <Td align="right">
                        {self || u.status === "rejected" ? (
                          <span className="label">—</span>
                        ) : (
                          <Button
                            size="sm"
                            variant={u.active ? "danger" : "ghost"}
                            disabled={update.isPending}
                            onClick={() => update.mutate({ id: u.id, active: !u.active })}
                          >
                            {u.active ? "Bloquear" : "Reativar"}
                          </Button>
                        )}
                      </Td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </Table>
        )}
      </Section>
      {creating ? <NewUserDrawer onClose={() => setCreating(false)} /> : null}
    </>
  );
}

function NewUserDrawer({ onClose }: { onClose: () => void }) {
  const create = useCreateUser();
  const form = useForm<UserForm>({
    resolver: zodResolver(userSchema),
    defaultValues: { name: "", email: "", password: "", role: "operator" },
  });
  const { register, handleSubmit, formState: { errors } } = form;

  const onSubmit = handleSubmit(async (v) => {
    try {
      await create.mutateAsync(v);
      onClose();
    } catch (err) {
      applyServerErrors(err, form.setError);
    }
  });

  return (
    <Drawer
      open
      onClose={onClose}
      kicker="Acesso"
      title="Novo usuário"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="user-form" loading={create.isPending}>Criar acesso</Button>
        </>
      }
    >
      <form id="user-form" onSubmit={onSubmit} noValidate className="flex flex-col gap-5">
        <TextField label="Nome completo" error={errors.name?.message} {...register("name")} />
        <TextField label="E-mail" type="email" autoComplete="off" error={errors.email?.message} {...register("email")} />
        <TextField label="Senha inicial" type="password" autoComplete="new-password" hint="Compartilhe por um canal seguro." error={errors.password?.message} {...register("password")} />
        <SelectField label="Perfil" error={errors.role?.message} {...register("role")}>
          {roles.map((r) => (
            <option key={r} value={r}>{roleLabel[r]}</option>
          ))}
        </SelectField>
        {errors.root ? <p role="alert" className="border-l-4 border-signal bg-paper-2 px-3 py-2">{errors.root.message}</p> : null}
      </form>
    </Drawer>
  );
}
