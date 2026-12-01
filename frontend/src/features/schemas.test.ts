import { describe, expect, it } from "vitest";
import { requestAccessSchema } from "./auth/schema";
import { movementSchema } from "./movements/schema";
import { orderSchema } from "./orders/schema";
import { productSchema } from "./products/schema";
import { supplierSchema } from "./suppliers/schema";

describe("productSchema", () => {
  const base = { sku: " fix-m8 ", name: "Parafuso", category: "Fixação", unit: "UN", min_stock: "10", cost: "0,38", supplier_id: "", active: true };

  it("normaliza SKU e converte números", () => {
    const out = productSchema.parse(base);
    expect(out.sku).toBe("FIX-M8");
    expect(out.min_stock).toBe(10);
  });

  it("recusa custo mal formatado", () => {
    const res = productSchema.safeParse({ ...base, cost: "dez reais" });
    expect(res.success).toBe(false);
  });
});

describe("movementSchema", () => {
  it("exige motivo em ajuste de inventário", () => {
    const res = movementSchema.safeParse({ product_id: 1, type: "adjust", quantity: 5, reason: "" });
    expect(res.success).toBe(false);
    expect(res.error?.issues[0]?.path).toEqual(["reason"]);
  });

  it("aceita contagem zero no ajuste, mas não saída zero", () => {
    expect(movementSchema.safeParse({ product_id: 1, type: "adjust", quantity: 0, reason: "quebra" }).success).toBe(true);
    expect(movementSchema.safeParse({ product_id: 1, type: "out", quantity: 0, reason: "" }).success).toBe(false);
  });
});

describe("supplierSchema", () => {
  it("valida CNPJ e limpa telefone", () => {
    const out = supplierSchema.parse({
      name: "Ferragens Ltda",
      cnpj: "11.222.333/0001-81",
      email: "",
      phone: "(11) 3322-4455",
      contact_name: "",
      lead_days: "5",
    });
    expect(out.phone).toBe("1133224455");
    expect(out.lead_days).toBe(5);
  });
});

describe("orderSchema", () => {
  it("aponta produto repetido na linha certa", () => {
    const res = orderSchema.safeParse({
      supplier_id: "2",
      expected_at: "",
      notes: "",
      items: [
        { product_id: "1", quantity: "3", cost: "10,00" },
        { product_id: "1", quantity: "1", cost: "10,00" },
      ],
    });
    expect(res.success).toBe(false);
    expect(res.error?.issues[0]?.path).toEqual(["items", 1, "product_id"]);
  });
});

describe("requestAccessSchema", () => {
  const base = { name: "Bruno Azevedo", email: " Bruno@Lastro.dev ", password: "segura123", confirm: "segura123", note: "" };

  it("normaliza o e-mail", () => {
    expect(requestAccessSchema.parse(base).email).toBe("bruno@lastro.dev");
  });

  it("acusa senhas diferentes no campo de confirmação", () => {
    const res = requestAccessSchema.safeParse({ ...base, confirm: "outra123" });
    expect(res.success).toBe(false);
    expect(res.error?.issues[0]?.path).toEqual(["confirm"]);
  });

  it("exige 8 caracteres", () => {
    expect(requestAccessSchema.safeParse({ ...base, password: "curta", confirm: "curta" }).success).toBe(false);
  });
});
