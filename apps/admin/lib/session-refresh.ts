import type { AuthResponse } from "./auth";
import { appConfig } from "@/config/app";

const REFRESH_SKEW_MS = 30_000;
const REUSE_MS = 10_000;

// The API accepts each refresh token once. Parallel requests of one browser
// share the same exchange, including requests that arrive just after it.
// This covers a single server process; several replicas need a grace period in the API.
const shared = globalThis as typeof globalThis & { __garageRefreshes?: Map<string, Promise<AuthResponse | null>> };
const refreshes = (shared.__garageRefreshes ??= new Map());

export function accessNeedsRefresh(token: string | undefined): boolean {
  const parts = token?.split(".") ?? [];
  if (parts.length !== 3) return true;
  try {
    const claims = JSON.parse(Buffer.from(parts[1] ?? "", "base64url").toString("utf8")) as { exp?: unknown };
    return typeof claims.exp !== "number" || claims.exp * 1000 <= Date.now() + REFRESH_SKEW_MS;
  } catch {
    return true;
  }
}

async function exchange(refreshToken: string): Promise<AuthResponse | null> {
  try {
    const response = await fetch(`${appConfig.api.internalUrl.replace(/\/+$/, "")}/api/v1/auth/refresh`, {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ refresh_token: refreshToken }),
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    return response.ok ? ((await response.json()) as AuthResponse) : null;
  } catch {
    return null;
  }
}

export function refreshSession(refreshToken: string): Promise<AuthResponse | null> {
  const current = refreshes.get(refreshToken);
  if (current) return current;
  const pending = exchange(refreshToken);
  refreshes.set(refreshToken, pending);
  void pending.then((auth) => {
    if (!auth) refreshes.delete(refreshToken);
    else setTimeout(() => refreshes.delete(refreshToken), REUSE_MS).unref?.();
  });
  return pending;
}
