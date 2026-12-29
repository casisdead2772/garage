import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ApiError, apiRequest, errorText } from "@/lib/api-client";
import type { DeletedGarageItem, GarageVehicle, GarageVehicleDetail, GarageVehicleList, HistoryShare } from "@/lib/garage";

const garageKey = ["garage"] as const;
const vehiclesKey = [...garageKey, "vehicles"] as const;
const UNDO_MS = 10_000;

export const FILE_ERRORS = {
  409: "К одной записи можно приложить не больше 10 файлов",
  413: "Файл больше 10 МБ",
  415: "Подходят только фото JPEG или PNG и файлы PDF",
};

export function useVehicles() {
  return useQuery({
    queryKey: vehiclesKey,
    queryFn: ({ signal }) => apiRequest<GarageVehicleList>("/api/garage/vehicles", { signal, fallback: "Не удалось загрузить гараж" }),
  });
}

/** Cached per vehicle, so a late response never replaces another vehicle on screen. */
export function useVehicle(id: string) {
  return useQuery({
    queryKey: [...vehiclesKey, id],
    queryFn: ({ signal }) => apiRequest<GarageVehicleDetail>(`/api/garage/vehicles/${id}`, { signal, fallback: "Не удалось загрузить автомобиль" }),
  });
}

export function useDeletedItems() {
  return useQuery({
    queryKey: [...garageKey, "deleted"],
    queryFn: ({ signal }) => apiRequest<{ items: DeletedGarageItem[] }>("/api/garage/deleted", { signal }),
  });
}

export function useHistoryShares(vehicleId: string) {
  return useQuery({
    queryKey: [...garageKey, "shares", vehicleId],
    queryFn: ({ signal }) => apiRequest<{ items: HistoryShare[] }>(`/api/garage/vehicles/${vehicleId}/shares`, { signal, fallback: "Не удалось загрузить ссылки" }),
  });
}

export function useRefreshGarage() {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: garageKey });
}

/** Creates or updates a garage record and refreshes everything derived from it. */
export function useGarageSave<Input, Result>({ path, method, fallback, messages, onSaved }: {
  path: string;
  method: "POST" | "PATCH";
  fallback: string;
  messages?: Partial<Record<number, string>>;
  onSaved: (result: Result) => void;
}) {
  const refresh = useRefreshGarage();
  return useMutation({
    mutationFn: (input: Input) => apiRequest<Result>(path, { method, body: input, fallback, messages }),
    onSuccess: (result) => {
      onSaved(result);
      refresh();
    },
  });
}

export type FileOwner = "entries" | "fuel-entries" | "documents";

/** Saves a record and then its new files. A failed file does not undo the record: it is reported by name. */
export function useRecordSave<Input>({ owner, path, method, files, fallback, onSaved }: {
  owner: FileOwner;
  path: string;
  method: "POST" | "PATCH";
  files: File[];
  fallback: string;
  onSaved: () => void;
}) {
  const refresh = useRefreshGarage();
  return useMutation({
    mutationFn: async (input: Input) => {
      const record = await apiRequest<{ id: string }>(path, { method, body: input, fallback });
      const failures: string[] = [];
      for (const file of files) {
        const body = new FormData();
        body.append("file", file);
        try {
          await apiRequest(`/api/garage/${owner}/${record.id}/files`, { method: "POST", body, messages: FILE_ERRORS });
        } catch (reason) {
          failures.push(`${file.name}: ${errorText(reason)}`);
        }
      }
      return failures;
    },
    onSuccess: (failures) => {
      onSaved();
      if (failures.length > 0) toast.error("Запись сохранена, но не все файлы загружены", { description: failures.join(". "), duration: 15_000 });
      refresh();
    },
  });
}

export type DeletablePath = "vehicles" | "entries" | "fuel-entries" | "reminders" | "documents" | "files";

export function useRestore() {
  const refresh = useRefreshGarage();
  return useMutation({
    mutationFn: ({ kind, id }: { kind: DeletablePath; id: string }) => apiRequest<void>(`/api/garage/${kind}/${id}/restore`, {
      method: "POST",
      messages: { 404: "Вернуть уже нельзя: прошло больше 7 дней или автомобиль удалён" },
      fallback: "Не удалось вернуть. Попробуйте ещё раз",
    }),
    onSuccess: () => toast.success("Вернули на место"),
    onError: (reason) => toast.error(errorText(reason)),
    onSettled: refresh,
  });
}

/** Deletes at once and offers to undo it. */
export function useDelete({ kind, message, onDeleted }: { kind: DeletablePath; message: string; onDeleted?: () => void }) {
  const queryClient = useQueryClient();
  const refresh = useRefreshGarage();
  const restore = useRestore();
  return useMutation({
    mutationFn: (id: string) => apiRequest<unknown>(`/api/garage/${kind}/${id}`, { method: "DELETE", fallback: "Не удалось удалить. Попробуйте ещё раз" }),
    onSuccess: (_, id) => {
      onDeleted?.();
      // Leave the page of a deleted car at once instead of loading it again.
      if (kind === "vehicles") {
        queryClient.setQueryData<GarageVehicleList>(vehiclesKey, (list) => list && { ...list, items: list.items.filter((item) => item.id !== id) });
        queryClient.removeQueries({ queryKey: [...vehiclesKey, id] });
      }
      toast(message, { duration: UNDO_MS, action: { label: "Вернуть", onClick: () => restore.mutate({ kind, id }) } });
      refresh();
    },
    onError: (reason) => {
      toast.error(errorText(reason));
      // Already deleted in another tab.
      if (reason instanceof ApiError && reason.status === 404) refresh();
    },
  });
}

/** Puts a saved vehicle into the list at once, so that it can be selected before the refetch ends. */
export function useStoreVehicle() {
  const queryClient = useQueryClient();
  return (vehicle: GarageVehicle) => {
    queryClient.setQueryData<GarageVehicleList>(vehiclesKey, (list) => list && {
      ...list,
      items: list.items.some((item) => item.id === vehicle.id)
        ? list.items.map((item) => item.id === vehicle.id ? vehicle : item)
        : [...list.items, vehicle],
    });
  };
}
