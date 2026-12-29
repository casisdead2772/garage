"use client";

import { queryOptions, useIsMutating, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useCallback } from "react";
import { ApiError, apiRequest } from "@/lib/api-client";
import type {
  CabinetSpecializationTagListResponse,
  ServicePointListResponse,
  ServicePointTagListResponse,
  ServiceProfilePoint,
} from "@/lib/service-cabinet";
import type { ServiceOfferListResponse } from "@/lib/service-offers";

type RequestOptions = Parameters<typeof apiRequest>[1];
type CabinetRequest = <T>(path: string, options?: RequestOptions) => Promise<T>;

export const pointsKey = ["cabinet", "points"] as const;

export const pointPath = (pointId: string) => `/api/service/points/${encodeURIComponent(pointId)}`;
export const pointTagsKey = (pointId: string) => ["cabinet", "point-tags", pointId] as const;
export const pointOffersKey = (pointId: string) => ["cabinet", "point-offers", pointId] as const;
/** Shared by profile and photo writes: both check the same updated_at. */
export const pointWriteKey = (pointId: string) => ["cabinet", "point-write", pointId] as const;
export const offerWriteKey = (pointId: string) => ["cabinet", "offer-write", pointId] as const;

/** apiRequest that sends the user to sign in when the session is over. */
export function useCabinetRequest(): CabinetRequest {
  const router = useRouter();
  return useCallback(async <T,>(path: string, options?: RequestOptions) => {
    try {
      return await apiRequest<T>(path, options);
    } catch (reason) {
      if (reason instanceof ApiError && reason.status === 401) router.replace(`/login?next=${encodeURIComponent(window.location.pathname + window.location.search)}`);
      throw reason;
    }
  }, [router]);
}

export function usePoints() {
  const request = useCabinetRequest();
  return useQuery({
    queryKey: pointsKey,
    queryFn: async ({ signal }) => (await request<ServicePointListResponse>("/api/service/points", { signal })).items,
  });
}

export function useRequestableTags() {
  const request = useCabinetRequest();
  return useQuery({
    queryKey: ["cabinet", "requestable-tags"],
    queryFn: async ({ signal }) => {
      const [works, makes] = await Promise.all([
        request<CabinetSpecializationTagListResponse>("/api/service/specialization-tags", { signal }),
        request<CabinetSpecializationTagListResponse>("/api/service/vehicle-makes", { signal }),
      ]);
      return [...works.items, ...makes.items];
    },
  });
}

export function usePointTags(pointId: string) {
  const request = useCabinetRequest();
  return useQuery({
    queryKey: pointTagsKey(pointId),
    queryFn: async ({ signal }) => (await request<ServicePointTagListResponse>(`${pointPath(pointId)}/tags`, { signal })).items,
  });
}

export function pointOffersOptions(request: CabinetRequest, pointId: string) {
  return queryOptions({
    queryKey: pointOffersKey(pointId),
    queryFn: async ({ signal }) => (await request<ServiceOfferListResponse>(`${pointPath(pointId)}/services`, { signal })).items,
  });
}

/** Stops list reads that started before the write, so they cannot bring back old data. */
export async function replaceCachedPoint(client: QueryClient, point: ServiceProfilePoint) {
  await client.cancelQueries({ queryKey: pointsKey });
  client.setQueryData<ServiceProfilePoint[]>(pointsKey, (points) => points?.map((item) => item.id === point.id ? point : item));
}

/** Reloads one point after a conflict. Returns false when that fails. */
export function useReloadPoint(pointId: string) {
  const client = useQueryClient();
  const request = useCabinetRequest();
  return useCallback(async () => {
    try {
      await replaceCachedPoint(client, await request<ServiceProfilePoint>(pointPath(pointId)));
      return true;
    } catch {
      return false;
    }
  }, [client, pointId, request]);
}

export function usePointWriting(pointId: string): boolean {
  return useIsMutating({ mutationKey: pointWriteKey(pointId) }) > 0;
}
