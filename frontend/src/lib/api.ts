const BASE_URL = import.meta.env.VITE_API_URL ?? "/api/v1";
const SESSION_KEY = "lastro.session";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: Record<string, string>;

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

export const session = {
  get(): string | null {
    try {
      return localStorage.getItem(SESSION_KEY);
    } catch {
      return null;
    }
  },
  set(token: string) {
    localStorage.setItem(SESSION_KEY, token);
  },
  clear() {
    localStorage.removeItem(SESSION_KEY);
  },
};

// Lets the auth layer react to a 401 from any request (expired token).
let onUnauthorized: () => void = () => {};
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn;
}

type Query = Record<string, string | number | boolean | undefined | null>;

export function buildQuery(params: Query = {}): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== null && value !== "" && value !== false) {
      search.set(key, String(value));
    }
  }
  const qs = search.toString();
  return qs ? `?${qs}` : "";
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = { Accept: "application/json" };
  const token = session.get();
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";

  const res = await fetch(BASE_URL + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  // A failed sign-in also answers 401; only an expired session should log out.
  if (res.status === 401 && !/^\/auth\/(login|ldap|register)/.test(path)) {
    session.clear();
    onUnauthorized();
  }

  if (!res.ok) {
    const payload = await res.json().catch(() => null);
    const err = payload?.error;
    throw new ApiError(
      res.status,
      err?.code ?? "http_error",
      err?.message ?? "Não foi possível falar com o servidor.",
      err?.fields,
    );
  }

  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

export const api = {
  get: <T>(path: string, query?: Query) => request<T>("GET", path + buildQuery(query)),
  post: <T>(path: string, body?: unknown) => request<T>("POST", path, body ?? {}),
  put: <T>(path: string, body: unknown) => request<T>("PUT", path, body),
  patch: <T>(path: string, body: unknown) => request<T>("PATCH", path, body),

  /** Downloads a file (e.g. CSV export) with the auth header attached. */
  async download(path: string, query?: Query) {
    const res = await fetch(BASE_URL + path + buildQuery(query), {
      headers: { Authorization: `Bearer ${session.get() ?? ""}` },
    });
    if (!res.ok) throw new ApiError(res.status, "download_failed", "Falha ao gerar o arquivo.");
    const disposition = res.headers.get("Content-Disposition") ?? "";
    const filename = /filename="([^"]+)"/.exec(disposition)?.[1] ?? "export.csv";
    const url = URL.createObjectURL(await res.blob());
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
  },
};
