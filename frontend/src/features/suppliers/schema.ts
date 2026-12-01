import { z } from "zod";
import { isValidCNPJ } from "@/lib/format";

export const supplierSchema = z.object({
  name: z.string().trim().min(2, "Informe a razão social").max(120),
  cnpj: z.string().refine(isValidCNPJ, "CNPJ inválido"),
  email: z.union([z.literal(""), z.string().trim().email("E-mail inválido")]),
  phone: z
    .string()
    .transform((v) => v.replace(/\D/g, ""))
    .refine((v) => v === "" || v.length === 10 || v.length === 11, "Telefone com DDD"),
  contact_name: z.string().trim().max(80),
  lead_days: z.coerce.number().int().min(0, "Mínimo 0").max(365, "Máximo 365"),
});

export type FormInput = z.input<typeof supplierSchema>;
export type FormValues = z.output<typeof supplierSchema>;
