import { z } from "zod";
import { parseMoney } from "@/lib/format";

export const orderSchema = z.object({
  supplier_id: z.coerce.number().int().positive("Selecione o fornecedor"),
  expected_at: z.string(),
  notes: z.string().trim().max(500, "Máximo de 500 caracteres"),
  items: z
    .array(
      z.object({
        product_id: z.coerce.number().int().positive("Selecione o produto"),
        quantity: z.coerce.number().int("Inteiro").positive("Maior que zero"),
        cost: z.string().refine((v) => parseMoney(v) !== null, "Valor inválido"),
      }),
    )
    .min(1, "Adicione ao menos um item")
    .superRefine((items, ctx) => {
      const seen = new Set<number>();
      items.forEach((it, i) => {
        if (seen.has(it.product_id)) {
          ctx.addIssue({ code: "custom", path: [i, "product_id"], message: "Produto repetido" });
        }
        seen.add(it.product_id);
      });
    }),
});

export type FormInput = z.input<typeof orderSchema>;
export type FormValues = z.output<typeof orderSchema>;
