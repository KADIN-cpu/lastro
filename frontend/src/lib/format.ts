const brl = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });
const integer = new Intl.NumberFormat("pt-BR");
const dateTime = new Intl.DateTimeFormat("pt-BR", { dateStyle: "short", timeStyle: "short" });
const dateOnly = new Intl.DateTimeFormat("pt-BR", { dateStyle: "short", timeZone: "UTC" });

export const formatMoney = (cents: number) => brl.format(cents / 100);
export const formatInt = (n: number) => integer.format(n);
export const formatDateTime = (iso: string) => dateTime.format(new Date(iso));

/** Dates without time (YYYY-MM-DD from the API) must not shift by timezone. */
export const formatDate = (iso: string) => dateOnly.format(new Date(iso));

/**
 * Parses what people actually type in a Brazilian money field:
 * "38,90", "1.234,50", "R$ 12", "12.5". Returns cents, or null if invalid.
 */
export function parseMoney(input: string): number | null {
  let s = input.replace(/R\$|\s/g, "");
  if (s === "") return null;
  if (s.includes(",")) s = s.replace(/\./g, "").replace(",", ".");
  if (!/^\d+(\.\d{1,2})?$/.test(s)) return null;
  return Math.round(Number(s) * 100);
}

export const centsToInput = (cents: number) => (cents / 100).toFixed(2).replace(".", ",");

export function formatCNPJ(digits: string) {
  const d = digits.replace(/\D/g, "").slice(0, 14);
  return d
    .replace(/^(\d{2})(\d)/, "$1.$2")
    .replace(/^(\d{2})\.(\d{3})(\d)/, "$1.$2.$3")
    .replace(/\.(\d{3})(\d)/, ".$1/$2")
    .replace(/(\d{4})(\d)/, "$1-$2");
}

export function formatPhone(digits: string) {
  const d = digits.replace(/\D/g, "");
  if (d.length === 11) return d.replace(/(\d{2})(\d{5})(\d{4})/, "($1) $2-$3");
  if (d.length === 10) return d.replace(/(\d{2})(\d{4})(\d{4})/, "($1) $2-$3");
  return digits;
}

/** Same algorithm as the backend (domain/cnpj.go). */
export function isValidCNPJ(value: string) {
  const c = value.replace(/\D/g, "");
  if (c.length !== 14 || /^(\d)\1+$/.test(c)) return false;
  const digit = (base: string) => {
    const weights = base.length === 12 ? [5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2] : [6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2];
    const sum = weights.reduce((acc, w, i) => acc + Number(base[i]) * w, 0);
    const rest = sum % 11;
    return rest < 2 ? 0 : 11 - rest;
  };
  const first = digit(c.slice(0, 12));
  const second = digit(c.slice(0, 12) + first);
  return c.endsWith(`${first}${second}`);
}

/** "3 min", "2 h", "ontem", "12/03" — compact enough for a table cell. */
export function relativeTime(iso: string, now = Date.now()) {
  const diff = Math.round((now - new Date(iso).getTime()) / 1000);
  if (diff < 60) return "agora";
  if (diff < 3600) return `${Math.floor(diff / 60)} min`;
  if (diff < 86_400) return `${Math.floor(diff / 3600)} h`;
  if (diff < 172_800) return "ontem";
  return new Intl.DateTimeFormat("pt-BR", { day: "2-digit", month: "2-digit" }).format(new Date(iso));
}

export const padIndex = (n: number) => String(n).padStart(2, "0");
