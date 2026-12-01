import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Button } from "@/components/ui/Button";
import { Drawer } from "@/components/ui/Drawer";
import { SelectField, TextField } from "@/components/ui/Field";
import { useSuppliers } from "@/features/suppliers/api";
import { applyServerErrors } from "@/lib/forms";
import { centsToInput, parseMoney } from "@/lib/format";
import type { Product } from "@/types";
import { useCategories, useSaveProduct } from "./api";
import { productSchema, type FormInput, type FormValues } from "./schema";

const FALLBACK_UNITS = ["UN", "CX", "PCT", "KG", "G", "L", "ML", "M", "M2", "RL"];

interface Props {
  open: boolean;
  onClose: () => void;
  product?: Product;
}

export function ProductForm({ open, onClose, product }: Props) {
  const { data: suppliers } = useSuppliers();
  const { data: meta } = useCategories();
  const save = useSaveProduct(product?.id);

  const form = useForm<FormInput, unknown, FormValues>({
    resolver: zodResolver(productSchema),
    values: {
      sku: product?.sku ?? "",
      name: product?.name ?? "",
      category: product?.category ?? "",
      unit: product?.unit ?? "UN",
      min_stock: product?.min_stock ?? 0,
      cost: product ? centsToInput(product.cost_cents) : "",
      supplier_id: product?.supplier_id ? String(product.supplier_id) : "",
      active: product?.active ?? true,
    },
  });
  const { register, handleSubmit, formState: { errors } } = form;

  const onSubmit = handleSubmit(async (v) => {
    try {
      await save.mutateAsync({
        sku: v.sku,
        name: v.name,
        category: v.category,
        unit: v.unit,
        min_stock: v.min_stock,
        cost_cents: parseMoney(v.cost) ?? 0,
        supplier_id: v.supplier_id ? Number(v.supplier_id) : null,
        active: v.active,
      });
      onClose();
    } catch (err) {
      applyServerErrors(err, form.setError, { cost_cents: "cost" });
    }
  });

  return (
    <Drawer
      open={open}
      onClose={onClose}
      kicker={product ? product.sku : "Novo cadastro"}
      title={product ? "Editar produto" : "Novo produto"}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button type="submit" form="product-form" loading={save.isPending}>
            Salvar
          </Button>
        </>
      }
    >
      {suppliers === undefined ? (
        <p className="label animate-pulse">Carregando</p>
      ) : (
        <form id="product-form" onSubmit={onSubmit} noValidate className="grid grid-cols-2 gap-x-4 gap-y-5">
          <TextField label="SKU" wrapperClassName="col-span-2 sm:col-span-1" className="font-mono uppercase" error={errors.sku?.message} {...register("sku")} />
          <SelectField label="Unidade" wrapperClassName="col-span-2 sm:col-span-1" error={errors.unit?.message} {...register("unit")}>
            {(meta?.units ?? FALLBACK_UNITS).map((u) => (
              <option key={u} value={u}>
                {u}
              </option>
            ))}
          </SelectField>
          <TextField label="Nome do produto" wrapperClassName="col-span-2" error={errors.name?.message} {...register("name")} />
          <TextField
            label="Categoria"
            wrapperClassName="col-span-2"
            list="categorias"
            hint="Escolha uma existente ou digite uma nova"
            error={errors.category?.message}
            {...register("category")}
          />
          <datalist id="categorias">
            {meta?.data.map((c) => <option key={c} value={c} />)}
          </datalist>
          <TextField
            label="Estoque mínimo"
            type="number"
            min={0}
            inputMode="numeric"
            wrapperClassName="col-span-2 sm:col-span-1"
            error={errors.min_stock?.message}
            {...register("min_stock")}
          />
          <TextField
            label="Custo unitário (R$)"
            inputMode="decimal"
            placeholder="0,00"
            wrapperClassName="col-span-2 sm:col-span-1"
            className="font-mono"
            error={errors.cost?.message}
            {...register("cost")}
          />
          <SelectField label="Fornecedor principal" wrapperClassName="col-span-2" {...register("supplier_id")}>
            <option value="">Sem fornecedor</option>
            {suppliers.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </SelectField>
          <label className="col-span-2 flex items-center gap-3 border border-ink px-3 py-3">
            <input type="checkbox" className="h-4 w-4 accent-[#141414]" {...register("active")} />
            <span>
              <span className="block text-[14px] font-medium">Produto ativo</span>
              <span className="block text-[12px] text-muted">Inativos não aceitam saída nem aparecem em novos pedidos.</span>
            </span>
          </label>
        </form>
      )}
    </Drawer>
  );
}
