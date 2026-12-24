"use client";

import { useQuery } from "@tanstack/react-query";
import { Pencil, Plus } from "lucide-react";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { SectionHeader } from "@/components/ui/card";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { pointOffersOptions, useCabinetRequest } from "@/features/cabinet/api";
import type { ReportDirty } from "@/features/cabinet/unsaved-changes";
import { errorText } from "@/lib/api-client";
import { formatOfferDuration, formatOfferPrice, priceIncludesLabel, workLevelLabel, type ServiceOffer } from "@/lib/service-offers";
import { OfferDialog } from "./offer-dialog";

function OfferItem({ pointId, offer, canEdit, onDirtyChange }: {
  pointId: string;
  offer: ServiceOffer;
  canEdit: boolean;
  onDirtyChange: ReportDirty;
}) {
  return (
    <li className="flex min-w-0 flex-col rounded-xl border border-line bg-white p-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <h4 className="min-w-0 break-words text-base font-bold text-ink">{offer.name}</h4>
        <p className="font-bold text-ink">{formatOfferPrice(offer)}</p>
      </div>
      <p className="mt-1 text-sm leading-6 text-muted">{formatOfferDuration(offer.duration_minutes)} · {priceIncludesLabel(offer.price_includes)}</p>
      <div className="mt-2 flex flex-wrap gap-2">
        {!offer.is_active && <Badge>Скрыта от клиентов</Badge>}
        {offer.work
          ? <Badge className="whitespace-normal leading-4">{workLevelLabel(offer.work.level)}: {offer.work.name_ru}</Badge>
          : <Badge tone="warning">Не выбрана работа</Badge>}
      </div>
      {offer.description && <p className="mt-3 whitespace-pre-wrap break-words text-sm leading-6 text-muted">{offer.description}</p>}
      {offer.price_conditions && <p className="mt-2 break-words text-sm leading-6 text-muted"><strong className="font-semibold text-ink">Условия:</strong> {offer.price_conditions}</p>}
      {canEdit && (
        <div className="mt-auto pt-3">
          <OfferDialog
            pointId={pointId}
            offer={offer}
            onDirtyChange={onDirtyChange}
            trigger={<Button variant="secondary" size="sm" className="min-h-11" aria-label={`Редактировать: ${offer.name}`}><Pencil className="size-4" aria-hidden="true" /> Редактировать</Button>}
          />
        </div>
      )}
    </li>
  );
}

export function OffersPanel({ pointId, canEdit, onDirtyChange }: { pointId: string; canEdit: boolean; onDirtyChange: ReportDirty }) {
  const request = useCabinetRequest();
  const offers = useQuery(pointOffersOptions(request, pointId));

  return (
    <section className="grid gap-5" aria-label="Услуги и цены">
      <SectionHeader
        as="h3"
        title="Услуги и ориентировочные цены"
        description="Активные услуги видны в публичной карточке и при онлайн-записи. Цена остаётся ориентиром до осмотра."
        action={canEdit && (
          <OfferDialog pointId={pointId} offer={null} onDirtyChange={onDirtyChange} trigger={<Button><Plus className="size-4" aria-hidden="true" /> Добавить услугу</Button>} />
        )}
      />
      {offers.isPending && (
        <div className="grid gap-3 lg:grid-cols-2" role="status">
          <span className="sr-only">Загружаем услуги и цены…</span>
          <Skeleton className="h-36" /><Skeleton className="h-36" />
        </div>
      )}
      {offers.isError && (
        <Alert action={<Button variant="secondary" size="sm" className="min-h-11" loading={offers.isFetching} onClick={() => void offers.refetch()}>Повторить</Button>}>
          Не удалось загрузить услуги. {errorText(offers.error)}
        </Alert>
      )}
      {offers.data?.length === 0 && <EmptyState title="Услуг пока нет" description={canEdit ? "Добавьте первую услугу, чтобы клиенты видели цены и могли её выбрать при записи." : undefined} />}
      {offers.data && offers.data.length > 0 && (
        <ul className="grid gap-3 lg:grid-cols-2">
          {offers.data.map((offer) => <OfferItem pointId={pointId} offer={offer} canEdit={canEdit} onDirtyChange={onDirtyChange} key={offer.id} />)}
        </ul>
      )}
    </section>
  );
}
