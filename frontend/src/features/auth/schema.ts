import { z } from "zod";

export const requestAccessSchema = z
  .object({
    name: z.string().trim().min(2, "Informe o nome completo").max(120),
    email: z.string().trim().toLowerCase().email("E-mail inválido"),
    password: z.string().min(8, "Mínimo de 8 caracteres").max(72, "Máximo de 72 caracteres"),
    confirm: z.string(),
    note: z.string().trim().max(280, "Máximo de 280 caracteres"),
  })
  .refine((v) => v.password === v.confirm, { path: ["confirm"], message: "As senhas não conferem" });

export type RequestAccessValues = z.infer<typeof requestAccessSchema>;
