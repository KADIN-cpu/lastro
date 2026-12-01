import { zodResolver } from "@hookform/resolvers/zod";
import { clsx } from "clsx";
import { useForm, useWatch } from "react-hook-form";
import { Button } from "@/components/ui/Button";
import { Drawer } from "@/components/ui/Drawer";
import { SelectField, TextField } from "@/components/ui/Field";
import { useProductOptions } from "@/features/products/api";
import { applyServerErrors } from "@/lib/forms";
import { formatInt } from "@/lib/format";
import type { MovementType, Product } from "@/types";
import { useRecordMovement } from "./api";
import { movementSchema, type FormInput, type FormValues } from "./schema";


const types: { value: MovementType; label: string; help: string }[] = [
  { value: "out", label: "Saída", help: "Material retirado do almoxarifado" },
  { value: "in", label: "Entrada", help: "Material recebido fora de pedido" },
  { value: "adjust", label: "Inventário", help: "Corrige o saldo para a contagem física" },
];

interface Props {
  open: boolean;
  onClose: () => void;
  product?: Product;
}

export function MovementForm({ open, onClose, product }: Props) {
  const { data: options = [] } = useProductOptions();
  const record = useRecordMovement();
  const form = useForm<FormInput, unknown, FormValues>({
    resolver: zodResolver(movementSchema),
    defaultValues: { product_id: product?.id ?? 0, type: "out", quantity: 0, reason: "" },
  });
  const { register, handleSubmit, control, reset, formState: { errors } } = form;
  const type = useWatch({ control, name: "type" });
  const productId = Number(useWatch({ control, name: "product_id" }));
  const quantity = Number(useWatch({ control, name: "quantity" }) || 0);
  const selected = product ?? options.find((p) => p.id === productId);

  const projected =
    selected === undefined
      ? null
      : type === "in"
        ? selected.quantity + quantity
        : type === "out"
          ? selected.quantity - quantity
          : quantity;

  const close = () => {
    reset();
    onClose();
  };

  const onSubmit = handleSubmit(async (v) => {
    try {
      await record.mutateAsync(v);
      close();
    } catch (err) {
      applyServerErrors(err, form.setError);
    }
  });

  return (
    <Drawer
      open={open}
      onClose={close}
      kicker={product ? product.sku : "Lançamento"}
      title="Registrar movimentação"
      footer={
        <>
          <Button variant="ghost" onClick={close}>
            Cancelar
          </Button>
          <Button type="submit" form="movement-form" loading={record.isPending}>
            Registrar
          </Button>
        </>
      }
    >
      <form id="movement-form" onSubmit={onSubmit} noValidate className="flex flex-col gap-5">
        <fieldset>
          <legend className="label mb-2 text-ink">Tipo</legend>
          <div className="grid grid-cols-3 border border-ink">
            {types.map((t, i) => (
              <label
                key={t.value}
                className={clsx(
                  "cursor-pointer px-3 py-3 has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-signal",
                  i > 0 && "border-l border-ink",
                  type === t.value ? "bg-ink text-paper" : "hover:bg-paper-2",
                )}
              >
                <input type="radio" value={t.value} className="sr-only" {...register("type")} />
                <span className="block font-mono text-[12px] uppercase tracking-[0.08em]">{t.label}</span>
                <span className={clsx("mt-1 block text-[11px] leading-snug", type === t.value ? "text-paper/70" : "text-muted")}>
                  {t.help}
                </span>
              </label>
            ))}
          </div>
        </fieldset>

        {product ? (
          <input type="hidden" {...register("product_id")} />
        ) : (
          <SelectField label="Produto" error={errors.product_id?.message} {...register("product_id")}>
            <option value={0}>Selecione…</option>
            {options.map((p) => (
              <option key={p.id} value={p.id}>
                {p.sku} · {p.name}
              </option>
            ))}
          </SelectField>
        )}

        <TextField
          label={type === "adjust" ? "Quantidade contada na prateleira" : "Quantidade"}
          type="number"
          min={0}
          inputMode="numeric"
          className="font-mono text-[18px]"
          error={errors.quantity?.message}
          {...register("quantity")}
        />

        <TextField
          label={type === "adjust" ? "Motivo do ajuste" : "Motivo / destino (opcional)"}
          placeholder={type === "out" ? "Ex.: Requisição manutenção" : type === "in" ? "Ex.: Devolução da obra" : "Ex.: Inventário mensal"}
          error={errors.reason?.message}
          {...register("reason")}
        />

        {selected ? (
          <div className="grid grid-cols-2 border border-ink">
            <div className="px-4 py-3">
              <p className="label">Saldo atual</p>
              <p className="mt-1 font-mono text-[20px]">
                {formatInt(selected.quantity)} <span className="text-[12px] text-muted">{selected.unit}</span>
              </p>
            </div>
            <div className={clsx("border-l border-ink px-4 py-3", projected !== null && projected < 0 && "bg-signal")}>
              <p className="label text-ink">Saldo após lançamento</p>
              <p className="mt-1 font-mono text-[20px] font-semibold">
                {projected === null ? "—" : formatInt(projected)}{" "}
                <span className="text-[12px] font-normal text-muted">{selected.unit}</span>
              </p>
            </div>
          </div>
        ) : null}

        {type === "in" ? (
          <p className="text-[13px] text-muted">
            Recebimentos de pedidos de compra entram sozinhos ao confirmar o recebimento. Use esta opção
            só para entradas avulsas.
          </p>
        ) : null}

        {errors.root ? (
          <p role="alert" className="border-l-4 border-signal bg-paper-2 px-3 py-2 text-[14px]">
            {errors.root.message}
          </p>
        ) : null}
      </form>
    </Drawer>
  );
}
