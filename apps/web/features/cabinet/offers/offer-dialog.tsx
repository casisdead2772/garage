"use client";

import { useIsMutating } from "@tanstack/react-query";
import { useCallback, useState, type ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { offerWriteKey } from "@/features/cabinet/api";
import type { ReportDirty } from "@/features/cabinet/unsaved-changes";
import type { ServiceOffer } from "@/lib/service-offers";
import { OfferForm } from "./offer-form";

export function OfferDialog({ pointId, offer, trigger, onDirtyChange }: {
  pointId: string;
  offer: ServiceOffer | null;
  trigger: ReactNode;
  onDirtyChange: ReportDirty;
}) {
  const saving = useIsMutating({ mutationKey: offerWriteKey(pointId) }) > 0;
  const [open, setOpen] = useState(false);
  const [dirty, setDirty] = useState(false);
  const [confirming, setConfirming] = useState(false);

  const reportDirty = useCallback<ReportDirty>((section, value) => {
    setDirty(value);
    onDirtyChange(section, value);
  }, [onDirtyChange]);

  function close() {
    setConfirming(false);
    setOpen(false);
  }

  function requestOpen(next: boolean) {
    if (next) setOpen(true);
    else if (saving) return;
    else if (dirty) setConfirming(true);
    else close();
  }

  return (
    <Dialog
      open={open}
      onOpenChange={requestOpen}
      trigger={trigger}
      title={offer ? "Редактирование услуги" : "Новая услуга"}
      className="sm:max-w-2xl"
      footer={confirming && (
        <div className="flex w-full flex-wrap items-center justify-end gap-3" role="alert">
          <p className="min-w-0 flex-1 basis-48 text-sm font-semibold">Закрыть без сохранения?</p>
          <Button variant="secondary" size="sm" className="min-h-11" autoFocus onClick={() => setConfirming(false)}>Продолжить</Button>
          <Button variant="danger" size="sm" className="min-h-11" onClick={close}>Закрыть</Button>
        </div>
      )}
    >
      <OfferForm pointId={pointId} offer={offer} onDirtyChange={reportDirty} onCancel={() => requestOpen(false)} onSaved={close} />
    </Dialog>
  );
}
