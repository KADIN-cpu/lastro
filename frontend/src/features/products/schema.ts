import { z } from "zod";
import { parseMoney } from "@/lib/format";

export const productSchema = z.object({
  sku: z
    .string()
    .trim()
    .toUpperCase()
    .regex(/^[A-Z0-9][A-Z0-9-]{2,31}$/, "Use de 3 a 32 caracteres: letras, números e hífen"),
  name: z.string().trim().min(2, "Informe o nome").max(120, "Máximo de 120 caracteres"),
  category: z.string().trim().min(1, "Informe a categoria").max(60),
  unit: z.string().min(1, "Selecione a unidade"),
  min_stock: z.coerce.number({ invalid_type_error: "Número inválido" }).int("Use um número inteiro").min(0, "Não pode ser negativo"),
  cost: z.string().refine((v) => parseMoney(v) !== null, "Valor inválido. Ex.: 38,90"),
  supplier_id: z.string(),
  active: z.boolean(),
});

export type FormInput = z.input<typeof productSchema>;
export type FormValues = z.output<typeof productSchema>;
