import { describe, expect, it } from "vitest";
import { buildQuery } from "./api";
import { formatCNPJ, formatPhone, isValidCNPJ, parseMoney, relativeTime } from "./format";

describe("parseMoney", () => {
  it.each([
    ["38,90", 3890],
    ["1.234,50", 123450],
    ["R$ 12", 1200],
    ["12.5", 1250],
    ["0,05", 5],
  ])("%s → %i centavos", (input, cents) => {
    expect(parseMoney(input)).toBe(cents);
  });

  it.each(["", "abc", "12,345", "-3,00", "1,2,3"])("rejeita %s", (input) => {
    expect(parseMoney(input)).toBeNull();
  });
});

describe("CNPJ", () => {
  it("valida dígitos verificadores como o backend", () => {
    expect(isValidCNPJ("11.222.333/0001-81")).toBe(true);
    expect(isValidCNPJ("11222333000180")).toBe(false);
    expect(isValidCNPJ("00000000000000")).toBe(false);
    expect(isValidCNPJ("123")).toBe(false);
  });

  it("aplica máscara progressivamente", () => {
    expect(formatCNPJ("1122")).toBe("11.22");
    expect(formatCNPJ("11222333000181")).toBe("11.222.333/0001-81");
    expect(formatCNPJ("11.222.333/0001-81999")).toBe("11.222.333/0001-81");
  });
});

describe("formatPhone", () => {
  it("formata celular e fixo", () => {
    expect(formatPhone("11988776655")).toBe("(11) 98877-6655");
    expect(formatPhone("1133224455")).toBe("(11) 3322-4455");
  });
});

describe("relativeTime", () => {
  const now = new Date("2026-03-10T12:00:00Z").getTime();
  it("usa rótulos curtos", () => {
    expect(relativeTime("2026-03-10T11:59:30Z", now)).toBe("agora");
    expect(relativeTime("2026-03-10T11:45:00Z", now)).toBe("15 min");
    expect(relativeTime("2026-03-10T09:00:00Z", now)).toBe("3 h");
    expect(relativeTime("2026-03-09T09:00:00Z", now)).toBe("ontem");
  });
});

describe("buildQuery", () => {
  it("omite valores vazios e falsos", () => {
    expect(buildQuery({ q: "luva", category: "", low: false, page: 2, x: undefined })).toBe("?q=luva&page=2");
    expect(buildQuery({})).toBe("");
  });
});
