"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { CarFront, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { ApiError } from "@/lib/api-client";
import type { GarageVehicle } from "@/lib/garage";
import { useStoreVehicle, useVehicles } from "./api";
import { DeletedItems } from "./deleted-items";
import { DocumentForm } from "./document-form";
import type { Editor } from "./editor";
import { EntryForm } from "./entry-form";
import { FuelForm } from "./fuel-form";
import { LoadError } from "./load-error";
import { OdometerForm } from "./odometer-form";
import { ReminderForm } from "./reminder-form";
import { ShareForm } from "./share-form";
import { UsualReminders } from "./usual-reminders";
import { VehicleDetail, VehicleDetailSkeleton } from "./vehicle-detail";
import { VehicleForm } from "./vehicle-form";
import { VehicleList } from "./vehicle-list";

export function GarageApp() {
  const router = useRouter();
  const { data: list, error, isFetching, refetch } = useVehicles();
  const storeVehicle = useStoreVehicle();
  const [chosenId, setChosenId] = useState("");
  const [editor, setEditor] = useState<Editor | null>(null);
  const opener = useRef<Element | null>(null);

  // With data on screen the error stays inline, so an open form is not lost.
  const signedOut = !list && error instanceof ApiError && error.status === 401;
  useEffect(() => {
    if (signedOut) router.push("/login?next=%2Fgarage");
  }, [signedOut, router]);

  // The dialogs have no trigger element, so focus goes back by hand once they are unmounted.
  useEffect(() => {
    if (editor) return;
    if (opener.current instanceof HTMLElement && opener.current.isConnected) opener.current.focus();
    opener.current = null;
  }, [editor]);

  const selectedId = list?.items.find((item) => item.id === chosenId)?.id ?? list?.items[0]?.id;

  function open(next: Editor) {
    opener.current = document.activeElement;
    setEditor(next);
  }

  function close() {
    setEditor(null);
  }

  function saved(message: string) {
    close();
    toast.success(message);
  }

  function vehicleSaved(vehicle: GarageVehicle, created: boolean) {
    storeVehicle(vehicle);
    if (!created) return saved("Автомобиль сохранён");
    setChosenId(vehicle.id);
    toast.success("Автомобиль добавлен");
    setEditor({ kind: "usual", vehicle });
  }

  return (
    <>
      <SectionHeader as="h1" title="Мой гараж" description="Работы, расходы и сроки обслуживания по каждому автомобилю. Данные видны только вам." />

      <div className="mt-6 grid gap-4">
        {error && <LoadError title={list ? "Не удалось обновить список автомобилей" : "Не удалось загрузить гараж"} error={error} retrying={isFetching} onRetry={() => void refetch()} />}
        {!list && !error && <GarageSkeleton />}
        {list && !selectedId && (
          <EmptyState
            className="bg-white py-14"
            icon={<CarFront className="size-6" />}
            title="Добавьте первый автомобиль"
            description="Достаточно марки, модели и пробега. Потом предложим напоминания об обычных работах."
            action={<Button onClick={() => open({ kind: "vehicle" })}>Добавить автомобиль</Button>}
          />
        )}
        {list && selectedId && (
          <div className="grid grid-cols-[minmax(0,1fr)] items-start gap-4 lg:grid-cols-[17rem_minmax(0,1fr)]">
            <VehicleList list={list} selectedId={selectedId} onSelect={setChosenId} onAdd={() => open({ kind: "vehicle" })} />
            <VehicleDetail key={selectedId} id={selectedId} onEdit={open} />
          </div>
        )}
        {list && <Button className="w-fit" size="sm" variant="ghost" onClick={() => open({ kind: "deleted" })}><Trash2 className="size-4" aria-hidden="true" />Недавно удалённое</Button>}
      </div>

      {editor?.kind === "vehicle" && <VehicleForm vehicle={editor.vehicle} onSaved={(vehicle) => vehicleSaved(vehicle, !editor.vehicle)} onClose={close} />}
      {editor?.kind === "entry" && <EntryForm vehicle={editor.vehicle} entry={editor.entry} completed={editor.completed} onSaved={() => saved("Запись сохранена")} onClose={close} />}
      {editor?.kind === "fuel" && <FuelForm vehicle={editor.vehicle} entry={editor.entry} onSaved={() => saved("Заправка сохранена")} onClose={close} />}
      {editor?.kind === "reminder" && <ReminderForm vehicle={editor.vehicle} reminder={editor.reminder} onSaved={() => saved("Напоминание сохранено")} onClose={close} />}
      {editor?.kind === "usual" && <UsualReminders vehicle={editor.vehicle} onSaved={() => saved("Напоминания включены")} onClose={close} />}
      {editor?.kind === "odometer" && <OdometerForm vehicle={editor.vehicle} onSaved={() => saved("Пробег обновлён")} onClose={close} />}
      {editor?.kind === "document" && <DocumentForm vehicle={editor.vehicle} document={editor.document} onSaved={() => saved("Документ сохранён")} onClose={close} />}
      {editor?.kind === "share" && <ShareForm vehicle={editor.vehicle} onClose={close} />}
      {editor?.kind === "deleted" && <DeletedItems onClose={close} />}
    </>
  );
}

function GarageSkeleton() {
  return (
    <div className="grid items-start gap-4 lg:grid-cols-[17rem_minmax(0,1fr)]">
      <Skeleton className="h-48 rounded-2xl" />
      <VehicleDetailSkeleton />
    </div>
  );
}
