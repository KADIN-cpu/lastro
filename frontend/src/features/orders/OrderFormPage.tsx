import { zodResolver } from "@hookform/resolvers/zod";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { Link, useNavigate, useParams, useSearchParams } from "react-router";
import { Button } from "@/components/ui/Button";
import { SelectField, TextAreaField, TextField } from "@/components/ui/Field";
import { ErrorBlock, PageHeader, Section } from "@/components/ui/Page";
import { useProductOptions } from "@/features/products/api";
import { useSuppliers } from "@/features/suppliers/api";
import { applyServerErrors } from "@/lib/forms";
import { centsToInput, formatMoney, parseMoney } from "@/lib/format";
import type { PurchaseOrder } from "@/types";
import { useOrder, useSaveOrder } from "./api";
import { orderSchema, type FormInput, type FormValues } from "./schema";


/** Wrapper: loads the order when editing, renders the form when ready. */
export function OrderFormPage() {
  const { id } = useParams();
  const orderId = id ? Number(id) : undefined;
  const existing = useOrder(orderId ?? 0);
  // Selects need their options before react-hook-form applies default values.
  const suppliers = useSuppliers();
  const products = useProductOptions();
  const optionsReady = suppliers.data !== undefined && products.data !== undefined;

  if (existing.error) {
    return (
      <Section>
        <ErrorBlock error={existing.error} />
      </Section>
    );
  }
  if (!optionsReady || (orderId && !existing.data)) {
    return (
      <Section>
        <p className="label animate-pulse">Carregando formulário</p>
      </Section>
    );
  }
  return <OrderForm order={existing.data} />;
}

function OrderForm({ order }: { order?: PurchaseOrder }) {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const { data: suppliers = [] } = useSuppliers();
  const { data: products = [] } = useProductOptions();
  const save = useSaveOrder(order?.id);

  const presetProduct = Number(params.get("produto")) || 0;
  const form = useForm<FormInput, unknown, FormValues>({
    resolver: zodResolver(orderSchema),
    defaultValues: order
      ? {
          supplier_id: order.supplier_id,
          expected_at: order.expected_at?.slice(0, 10) ?? "",
          notes: order.notes,
          items: (order.items ?? []).map((it) => ({
            product_id: it.product_id,
            quantity: it.quantity,
            cost: centsToInput(it.unit_cost_cents),
          })),
        }
      : {
          supplier_id: Number(params.get("fornecedor")) || 0,
          expected_at: "",
          notes: "",
          items: [{ product_id: presetProduct, quantity: 1, cost: "" }],
        },
  });
  const { register, control, handleSubmit, setValue, formState: { errors } } = form;
  const { fields, append, remove } = useFieldArray({ control, name: "items" });
  const items = useWatch({ control, name: "items" });

  const total = (items ?? []).reduce(
    (sum, it) => sum + (Number(it?.quantity) || 0) * (parseMoney(String(it?.cost ?? "")) ?? 0),
    0,
  );

  // Pre-fill the unit cost with the product's last purchase price.
  function onProductChange(index: number, productId: number) {
    const p = products.find((x) => x.id === productId);
    if (p && !items?.[index]?.cost) setValue(`items.${index}.cost`, centsToInput(p.cost_cents));
  }

  const onSubmit = handleSubmit(async (v) => {
    try {
      const saved = await save.mutateAsync({
        supplier_id: v.supplier_id,
        notes: v.notes,
        expected_at: v.expected_at || null,
        items: v.items.map((it) => ({
          product_id: it.product_id,
          quantity: it.quantity,
          unit_cost_cents: parseMoney(it.cost) ?? 0,
        })),
      });
      navigate(`/pedidos/${saved.id}`);
    } catch (err) {
      applyServerErrors(err, form.setError);
    }
  });

  return (
    <>
      <PageHeader
        index="04"
        section={order ? `Compras / ${order.code}` : "Compras / Novo"}
        title={order ? `Editar ${order.code}` : "Novo pedido"}
        description="O pedido nasce como rascunho. Envie para aprovação quando estiver completo."
      />
      <form onSubmit={onSubmit} noValidate>
        <Section className="grid gap-5 border-b border-ink md:grid-cols-[2fr_1fr]">
          <SelectField label="Fornecedor" error={errors.supplier_id?.message} {...register("supplier_id")}>
            <option value={0}>Selecione…</option>
            {suppliers.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </SelectField>
          <TextField label="Previsão de entrega" type="date" error={errors.expected_at?.message} {...register("expected_at")} />
          <TextAreaField label="Observações" wrapperClassName="md:col-span-2" placeholder="Condições, prazo de pagamento, local de entrega…" error={errors.notes?.message} {...register("notes")} />
        </Section>

        <Section>
          <div className="mb-3 flex items-baseline justify-between">
            <h2 className="text-[17px] font-bold">Itens</h2>
            <p className="label">{fields.length} {fields.length === 1 ? "linha" : "linhas"}</p>
          </div>

          <div className="border-y border-ink">
            <div className="label hidden grid-cols-[2.4rem_1fr_7rem_9rem_9rem_2.5rem] gap-3 border-b border-ink bg-paper-2 px-3 py-2 md:grid">
              <span>#</span>
              <span>Produto</span>
              <span className="text-right">Qtd.</span>
              <span className="text-right">Custo un. (R$)</span>
              <span className="text-right">Subtotal</span>
              <span />
            </div>
            {fields.map((field, i) => {
              const row = items?.[i];
              const subtotal = (Number(row?.quantity) || 0) * (parseMoney(String(row?.cost ?? "")) ?? 0);
              const productReg = register(`items.${i}.product_id`);
              const err = errors.items?.[i];
              return (
                <div
                  key={field.id}
                  className="grid grid-cols-2 items-start gap-3 border-b border-ink/15 px-3 py-3 last:border-b-0 md:grid-cols-[2.4rem_1fr_7rem_9rem_9rem_2.5rem]"
                >
                  <span className="hidden pt-2.5 font-mono text-[12px] text-muted md:block">{String(i + 1).padStart(2, "0")}</span>
                  <SelectField
                    label="Produto"
                    wrapperClassName="col-span-2 md:col-span-1 [&>label]:md:sr-only"
                    error={err?.product_id?.message}
                    {...productReg}
                    onChange={(e) => {
                      void productReg.onChange(e);
                      onProductChange(i, Number(e.target.value));
                    }}
                  >
                    <option value={0}>Selecione…</option>
                    {products.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.sku} · {p.name}
                      </option>
                    ))}
                  </SelectField>
                  <TextField
                    label="Qtd."
                    type="number"
                    min={1}
                    wrapperClassName="[&>label]:md:sr-only"
                    className="text-right font-mono"
                    error={err?.quantity?.message}
                    {...register(`items.${i}.quantity`)}
                  />
                  <TextField
                    label="Custo un. (R$)"
                    inputMode="decimal"
                    wrapperClassName="[&>label]:md:sr-only"
                    className="text-right font-mono"
                    placeholder="0,00"
                    error={err?.cost?.message}
                    {...register(`items.${i}.cost`)}
                  />
                  <p className="pt-2.5 text-right font-mono text-[14px] max-md:col-span-1">{formatMoney(subtotal)}</p>
                  <button
                    type="button"
                    onClick={() => remove(i)}
                    disabled={fields.length === 1}
                    aria-label={`Remover item ${i + 1}`}
                    className="h-10 w-10 justify-self-end border border-ink font-mono text-[13px] hover:bg-ink hover:text-paper disabled:opacity-30"
                  >
                    ✕
                  </button>
                </div>
              );
            })}
          </div>
          {errors.items?.root?.message || errors.items?.message ? (
            <p role="alert" className="mt-2 font-mono text-[11px] text-signal-ink">▲ {errors.items?.root?.message ?? errors.items?.message}</p>
          ) : null}

          <div className="mt-4 flex flex-col-reverse gap-6 sm:flex-row sm:items-start sm:justify-between">
            <Button variant="ghost" size="sm" onClick={() => append({ product_id: 0, quantity: 1, cost: "" })}>
              + Adicionar item
            </Button>
            <div className="min-w-64 border-2 border-ink">
              <div className="flex items-baseline justify-between gap-8 bg-ink px-4 py-3 text-paper">
                <span className="font-mono text-[11px] uppercase tracking-[0.1em] text-paper/70">Total do pedido</span>
                <span className="font-mono text-[22px] font-semibold">{formatMoney(total)}</span>
              </div>
            </div>
          </div>

          {errors.root ? (
            <p role="alert" className="mt-4 border-l-4 border-signal bg-paper-2 px-3 py-2">{errors.root.message}</p>
          ) : null}

          <div className="mt-8 flex justify-end gap-3 border-t border-ink pt-5">
            <Link to={order ? `/pedidos/${order.id}` : "/pedidos"} className="inline-flex h-10 items-center border-2 border-ink px-4 font-mono text-[13px] uppercase tracking-[0.08em] hover:bg-ink hover:text-paper">
              Cancelar
            </Link>
            <Button type="submit" loading={save.isPending}>
              {order ? "Salvar alterações" : "Criar rascunho"}
            </Button>
          </div>
        </Section>
      </form>
    </>
  );
}
