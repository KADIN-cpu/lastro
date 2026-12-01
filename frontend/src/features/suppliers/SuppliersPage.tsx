import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Button } from "@/components/ui/Button";
import { Drawer } from "@/components/ui/Drawer";
import { SearchInput, TextField } from "@/components/ui/Field";
import { ErrorBlock, PageHeader, Section, Toolbar } from "@/components/ui/Page";
import { EmptyRow, SkeletonRows, Table, Td, Th, Tr } from "@/components/ui/Table";
import { useCan } from "@/features/auth/useAuth";
import { applyServerErrors } from "@/lib/forms";
import { formatCNPJ, formatPhone } from "@/lib/format";
import { useDebouncedValue } from "@/lib/useDebouncedValue";
import type { Supplier } from "@/types";
import { useSaveSupplier, useSuppliers } from "./api";
import { supplierSchema, type FormInput, type FormValues } from "./schema";


export function SuppliersPage() {
  const [search, setSearch] = useState("");
  const q = useDebouncedValue(search);
  const { data, error, isPending, refetch } = useSuppliers(q);
  const canEdit = useCan("manager");
  const [editing, setEditing] = useState<Supplier | "new" | null>(null);

  return (
    <>
      <PageHeader
        index="05"
        section="Compras"
        title="Fornecedores"
        description="Cadastro com CNPJ validado e prazo médio de entrega, usado para prever a chegada dos pedidos."
        actions={canEdit ? <Button onClick={() => setEditing("new")}>+ Novo fornecedor</Button> : null}
      />
      <Section>
        <Toolbar>
          <SearchInput label="Buscar por nome ou CNPJ" className="w-full sm:w-80" value={search} onChange={(e) => setSearch(e.target.value)} />
        </Toolbar>
        {error ? (
          <ErrorBlock error={error} onRetry={() => refetch()} />
        ) : (
          <Table>
            <thead>
              <tr>
                <Th>Razão social</Th>
                <Th>CNPJ</Th>
                <Th className="hidden md:table-cell">Contato</Th>
                <Th className="hidden lg:table-cell">Telefone</Th>
                <Th align="right">Prazo</Th>
              </tr>
            </thead>
            <tbody>
              {isPending || !data ? (
                <SkeletonRows cols={5} rows={4} />
              ) : data.length === 0 ? (
                <EmptyRow cols={5} title="Nenhum fornecedor encontrado" />
              ) : (
                data.map((s) => (
                  <Tr key={s.id} interactive={canEdit} onClick={canEdit ? () => setEditing(s) : undefined}>
                    <Td className="font-medium">{s.name}</Td>
                    <Td mono className="whitespace-nowrap">{formatCNPJ(s.cnpj)}</Td>
                    <Td className="hidden md:table-cell">
                      {s.contact_name || "—"}
                      {s.email ? <span className="block text-[12px] text-muted">{s.email}</span> : null}
                    </Td>
                    <Td mono className="hidden whitespace-nowrap lg:table-cell">{s.phone ? formatPhone(s.phone) : "—"}</Td>
                    <Td align="right" mono>{s.lead_days} d</Td>
                  </Tr>
                ))
              )}
            </tbody>
          </Table>
        )}
      </Section>
      {editing ? (
        <SupplierForm supplier={editing === "new" ? undefined : editing} onClose={() => setEditing(null)} />
      ) : null}
    </>
  );
}

function SupplierForm({ supplier, onClose }: { supplier?: Supplier; onClose: () => void }) {
  const save = useSaveSupplier(supplier?.id);
  const form = useForm<FormInput, unknown, FormValues>({
    resolver: zodResolver(supplierSchema),
    defaultValues: {
      name: supplier?.name ?? "",
      cnpj: supplier ? formatCNPJ(supplier.cnpj) : "",
      email: supplier?.email ?? "",
      phone: supplier?.phone ? formatPhone(supplier.phone) : "",
      contact_name: supplier?.contact_name ?? "",
      lead_days: supplier?.lead_days ?? 7,
    },
  });
  const { register, handleSubmit, setValue, formState: { errors } } = form;

  const onSubmit = handleSubmit(async (v) => {
    try {
      await save.mutateAsync({ ...v, cnpj: v.cnpj.replace(/\D/g, "") });
      onClose();
    } catch (err) {
      applyServerErrors(err, form.setError);
    }
  });

  const cnpjField = register("cnpj");

  return (
    <Drawer
      open
      onClose={onClose}
      kicker={supplier ? formatCNPJ(supplier.cnpj) : "Novo cadastro"}
      title={supplier ? "Editar fornecedor" : "Novo fornecedor"}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="supplier-form" loading={save.isPending}>Salvar</Button>
        </>
      }
    >
      <form id="supplier-form" onSubmit={onSubmit} noValidate className="grid grid-cols-2 gap-x-4 gap-y-5">
        <TextField label="Razão social" wrapperClassName="col-span-2" error={errors.name?.message} {...register("name")} />
        <TextField
          label="CNPJ"
          inputMode="numeric"
          placeholder="00.000.000/0000-00"
          wrapperClassName="col-span-2 sm:col-span-1"
          className="font-mono"
          error={errors.cnpj?.message}
          {...cnpjField}
          onChange={(e) => {
            setValue("cnpj", formatCNPJ(e.target.value), { shouldValidate: Boolean(errors.cnpj) });
          }}
        />
        <TextField
          label="Prazo de entrega (dias)"
          type="number"
          min={0}
          wrapperClassName="col-span-2 sm:col-span-1"
          error={errors.lead_days?.message}
          {...register("lead_days")}
        />
        <TextField label="Contato" wrapperClassName="col-span-2" error={errors.contact_name?.message} {...register("contact_name")} />
        <TextField label="E-mail" type="email" wrapperClassName="col-span-2 sm:col-span-1" error={errors.email?.message} {...register("email")} />
        <TextField label="Telefone" type="tel" placeholder="(11) 99999-0000" wrapperClassName="col-span-2 sm:col-span-1" error={errors.phone?.message} {...register("phone")} />
        {errors.root ? <p role="alert" className="col-span-2 border-l-4 border-signal bg-paper-2 px-3 py-2">{errors.root.message}</p> : null}
      </form>
    </Drawer>
  );
}
