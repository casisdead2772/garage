"use client";

import type { ReactNode } from "react";
import OpeningHours from "@/app/components/opening-hours";
import { Alert } from "@/components/ui/alert";
import { Card, SectionHeader } from "@/components/ui/card";
import { BookingHours } from "@/features/service-bookings/booking-hours";
import { canEditCard, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { CabinetPage } from "./cabinet-page";
import { LocationForm } from "./location-form";
import { OffersPanel } from "./offers/offers-panel";
import { PhonesPanel } from "./phones-panel";
import { PhotoUpload } from "./photo-upload";
import { ProfileForm } from "./profile-form";
import { SpecializationPanel } from "./specialization-panel";
import { useSectionDirty } from "./use-section-dirty";

const READ_ONLY = "Менять данные могут владелец и менеджеры сервиса.";

function ReadOnlyRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid content-start gap-1">
      <dt className="text-xs font-semibold text-muted">{label}</dt>
      <dd className="whitespace-pre-wrap break-words text-sm leading-6 text-ink">{children}</dd>
    </div>
  );
}

function CardContent({ point }: { point: ServiceProfilePoint }) {
  const reportDirty = useSectionDirty();
  const canEdit = canEditCard(point);
  return (
    <>
      {canEdit ? (
        <>
          <Card className="grid scroll-mt-40 gap-5" id="photo">
            <SectionHeader title="Фото и контакты" />
            <PhotoUpload point={point} />
            <ProfileForm point={point} part="contacts" />
          </Card>
          <Card className="scroll-mt-40" id="location"><LocationForm point={point} /></Card>
          <Card><PhonesPanel pointId={point.id} publicPhone={point.phone} /></Card>
        </>
      ) : (
        <Card className="grid gap-5">
          <Alert tone="info">{READ_ONLY}</Alert>
          <dl className="grid gap-5 sm:grid-cols-2">
            <ReadOnlyRow label="Адрес">{[point.address, point.city].filter(Boolean).join(", ")}</ReadOnlyRow>
            <ReadOnlyRow label="Телефон">{point.phone || "Не указан"}</ReadOnlyRow>
            <ReadOnlyRow label="Сайт">{point.website || "Не указан"}</ReadOnlyRow>
            <ReadOnlyRow label="Описание">{point.description || "Не добавлено"}</ReadOnlyRow>
          </dl>
        </Card>
      )}
      <Card><SpecializationPanel pointId={point.id} canEdit={canEdit} onDirtyChange={reportDirty} /></Card>
    </>
  );
}

export function CardPage({ pointId }: { pointId: string }) {
  return (
    <CabinetPage pointId={pointId} title="Карточка" description="Это видят клиенты в каталоге.">
      {(point) => <CardContent point={point} />}
    </CabinetPage>
  );
}

function OffersContent({ point }: { point: ServiceProfilePoint }) {
  const reportDirty = useSectionDirty();
  const canEdit = canEditCard(point);
  return (
    <>
      {!canEdit && <Alert tone="info">{READ_ONLY}</Alert>}
      <Card><OffersPanel pointId={point.id} canEdit={canEdit} onDirtyChange={reportDirty} /></Card>
    </>
  );
}

export function OffersPage({ pointId }: { pointId: string }) {
  return <CabinetPage pointId={pointId} title="Услуги и цены">{(point) => <OffersContent point={point} />}</CabinetPage>;
}

export function HoursPage({ pointId }: { pointId: string }) {
  return (
    <CabinetPage pointId={pointId} title="График" description="Когда сервис открыт и когда к вам можно записаться.">
      {(point) => (
        <>
          <Card>
            {canEditCard(point) ? <ProfileForm point={point} part="hours" /> : (
              <div className="grid gap-5">
                <Alert tone="info">{READ_ONLY}</Alert>
                <OpeningHours openingHours={point.opening_hours} rules={point.opening_hours_rules} fallback="Часы работы не указаны" shortLabels />
              </div>
            )}
          </Card>
          <BookingHours point={point} />
        </>
      )}
    </CabinetPage>
  );
}
