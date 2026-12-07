import type { components } from "./schema";

/** Shortcut for generated OpenAPI schema types: S<"Client"> */
export type S<K extends keyof components["schemas"]> = components["schemas"][K];

/** Fehler im Format RFC 9457 (application/problem+json) mit maschinenlesbarem `code` */
export class ApiError extends Error {
  status: number;
  code: string;
  errors: { path: string; message: string }[];
  constructor(p: {
    status: number;
    title?: string;
    detail?: string;
    code?: string;
    errors?: { location?: string; message?: string }[] | null;
  }) {
    super(p.detail || p.title || `HTTP ${p.status}`);
    this.status = p.status;
    this.code = p.code ?? "unknown";
    this.errors = (p.errors ?? []).map((e) => ({
      path: (e.location ?? "").replace(/^body\./, ""),
      message: e.message ?? "",
    }));
  }
  get demoReadOnly() {
    return this.code === "demo_read_only";
  }
  get forbidden() {
    return this.status === 403 && !this.demoReadOnly;
  }
  /** Fehlermeldung zu einem Feld, z. B. fieldError("name") */
  fieldError(name: string) {
    return this.errors.find(
      (e) => e.path === name || e.path.endsWith("." + name),
    )?.message;
  }
}

export const API_BASE = "/api/v1";

export type Query = Record<
  string,
  string | number | boolean | undefined | null
>;

export function withQuery(path: string, q?: Query) {
  if (!q) return path;
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(q))
    if (v !== undefined && v !== null && v !== "") sp.set(k, String(v));
  const s = sp.toString();
  return s ? `${path}${path.includes("?") ? "&" : "?"}${s}` : path;
}

let refreshing: Promise<boolean> | null = null;
function refreshSession() {
  refreshing ??= fetch(`${API_BASE}/auth/refresh`, {
    method: "POST",
    credentials: "same-origin",
  })
    .then((r) => r.ok)
    .catch(() => false)
    .finally(() => setTimeout(() => (refreshing = null), 0));
  return refreshing;
}

export interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  form?: FormData;
  query?: Query;
}

async function toError(res: Response) {
  const p = await res.json().catch(() => ({ status: res.status }));
  return new ApiError({ ...p, status: res.status });
}

/** Anfrage an die KanzleiPilot-API mit Cookie-Anmeldung und stillem Token-Refresh. */
export async function api<T = unknown>(
  path: string,
  opts: RequestOptions = {},
  retried = false,
): Promise<T> {
  const method = opts.method ?? "GET";
  const headers: Record<string, string> = { Accept: "application/json" };
  if (opts.body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(API_BASE + withQuery(path, opts.query), {
    method,
    headers,
    credentials: "same-origin",
    body:
      opts.form ??
      (opts.body !== undefined ? JSON.stringify(opts.body) : undefined),
  });
  if (res.status === 401 && !retried && !path.startsWith("/auth/")) {
    if (await refreshSession()) return api<T>(path, opts, true);
  }
  if (!res.ok) throw await toError(res);
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

/** Server-Sent Events über POST (fetch-Stream), z. B. für den Assistenten. */
export async function streamSSE(
  path: string,
  body: unknown,
  onEvent: (event: string, data: unknown) => void,
  signal?: AbortSignal,
) {
  const doFetch = () =>
    fetch(API_BASE + path, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "text/event-stream",
      },
      credentials: "same-origin",
      body: JSON.stringify(body),
      signal,
    });
  let res = await doFetch();
  if (res.status === 401 && (await refreshSession())) res = await doFetch();
  if (!res.ok || !res.body) throw await toError(res);
  const reader = res.body.getReader();
  const dec = new TextDecoder();
  let buf = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buf += dec.decode(value, { stream: true });
    let idx;
    while ((idx = buf.indexOf("\n\n")) >= 0) {
      const raw = buf.slice(0, idx);
      buf = buf.slice(idx + 2);
      let event = "message";
      const data: string[] = [];
      for (const line of raw.split("\n")) {
        if (line.startsWith("event:")) event = line.slice(6).trim();
        else if (line.startsWith("data:")) data.push(line.slice(5).trimStart());
      }
      if (data.length) {
        try {
          onEvent(event, JSON.parse(data.join("\n")));
        } catch {
          onEvent(event, data.join("\n"));
        }
      }
    }
  }
}

/** Downloads (PDF, ZIP, JSON) laufen direkt über den Browser, Cookies werden mitgeschickt. */
export const fileUrl = (path: string, q?: Query) =>
  API_BASE + withQuery(path, q);

export interface Paged<T> {
  items: T[] | null;
  page: number;
  per_page: number;
  total: number;
}

export const totalPages = (p: { total: number; per_page: number }) =>
  Math.max(1, Math.ceil(p.total / Math.max(1, p.per_page)));
