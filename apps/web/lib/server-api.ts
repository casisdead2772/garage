import { appConfig } from "../config/app";
import type { AutoServicePoint } from "./auto-service-points";

const API_TIMEOUT_MS = 5000;

export async function getAutoServicePoint(id: string): Promise<AutoServicePoint | null> {
  const apiBase = appConfig.api.internalUrl;
  const response = await fetch(
    `${apiBase.replace(/\/+$/, "")}/api/v1/auto-service-points/${encodeURIComponent(id)}`,
    { cache: "no-store", signal: AbortSignal.timeout(API_TIMEOUT_MS) },
  );
  if (response.status === 404) return null;
  if (!response.ok) throw new Error("Auto service point request failed");
  return (await response.json()) as AutoServicePoint;
}
