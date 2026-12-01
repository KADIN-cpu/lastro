import { z } from "zod";

export const movementSchema = z
  .object({
    product_id: z.coerce.number().int().positive("Selecione o produto"),
    type: z.enum(["in", "out", "adjust"]),
    quantity: z.coerce.number({ invalid_type_error: "Informe a quantidade" }).int("Use um número inteiro").min(0),
    reason: z.string().trim().max(240, "Máximo de 240 caracteres"),
  })
  .superRefine((v, ctx) => {
    if (v.type !== "adjust" && v.quantity <= 0) {
      ctx.addIssue({ code: "custom", path: ["quantity"], message: "A quantidade precisa ser maior que zero" });
    }
    if (v.type === "adjust" && v.reason.length === 0) {
      ctx.addIssue({ code: "custom", path: ["reason"], message: "Explique o motivo do ajuste" });
    }
  });

export type FormInput = z.input<typeof movementSchema>;
export type FormValues = z.output<typeof movementSchema>;
