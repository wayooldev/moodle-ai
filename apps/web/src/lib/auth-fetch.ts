import { env } from "@/env";

type TokenGetter = () => Promise<string | null | undefined>;

let tokenGetter: TokenGetter | null = null;
let nativeFetch: typeof fetch | null = null;

export function registerAuthTokenGetter(getter: TokenGetter) {
  tokenGetter = getter;
}

function resolveUrl(input: RequestInfo | URL): string {
  const raw =
    typeof input === "string"
      ? input
      : input instanceof URL
        ? input.href
        : input.url;
  if (raw.startsWith("/api/") && env.apiBaseUrl) {
    return `${env.apiBaseUrl}${raw}`;
  }
  return raw;
}

export async function authFetch(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<Response> {
  const base = nativeFetch ?? fetch.bind(globalThis);
  const headers = new Headers(init?.headers);
  const url = resolveUrl(input);
  const isApi = url.includes("/api/");
  if (isApi && tokenGetter && !headers.has("Authorization")) {
    const token = await tokenGetter();
    if (token) headers.set("Authorization", `Bearer ${token}`);
  }
  const target =
    typeof input === "string" || input instanceof URL
      ? url
      : new Request(url, input);
  return base(target, { ...init, headers });
}

export function installAuthFetchPatch() {
  if (typeof window === "undefined" || nativeFetch) return;
  nativeFetch = window.fetch.bind(window);
  window.fetch = ((input: RequestInfo | URL, init?: RequestInit) =>
    authFetch(input, init)) as typeof fetch;
}
