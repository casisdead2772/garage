"use client";

import { Store } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import type { ReactNode } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Select } from "@/components/ui/select";
import { EmptyState, Skeleton } from "@/components/ui/states";
import { errorText } from "@/lib/api-client";
import { serviceDisplayName, type ServiceProfilePoint } from "@/lib/service-cabinet";
import { AppealList } from "./appeals/appeal-list";
import { usePoints } from "./api";
import { ConnectSteps } from "./connect/connect-steps";

export const cabinetUrl = (path: string, pointId: string) => `${path}?point_id=${encodeURIComponent(pointId)}`;

/** Heading, choice of the service and loading states shared by the cabinet pages. */
export function CabinetPage({ pointId, title, description, children }: {
  pointId: string;
  title: string;
  description?: string;
  children: (point: ServiceProfilePoint) => ReactNode;
}) {
  const router = useRouter();
  const pathname = usePathname();
  const query = usePoints();
  const points = query.data ?? [];
  // A link to a service of somebody else must not silently open another one.
  const point = pointId ? points.find((item) => item.id === pointId) : points[0];

  if (query.data?.length === 0) {
    return (
      <div className="grid gap-6">
        <Card className="p-5 sm:p-10">
          <SectionHeader as="h1" title="Подключите свой сервис" description="Найдите его в каталоге или создайте новый. Это займёт пару минут, после чего вы сможете принимать записи." />
          <Button asChild size="lg" className="mt-6 w-full sm:w-auto"><Link href="/cabinet/connect">Подключить сервис</Link></Button>
          <ConnectSteps signedIn className="mt-8 border-t border-line pt-8" />
        </Card>
        <AppealList hideWhenEmpty />
      </div>
    );
  }

  return (
    <div className="grid min-w-0 gap-6">
      <SectionHeader as="h1" title={title} description={description} />
      {(points.length > 1 || (points.length > 0 && !point)) && (
        <Select
          className="max-w-md bg-white"
          aria-label="Сервис"
          placeholder="Выберите сервис"
          value={point?.id ?? ""}
          onValueChange={(id) => router.replace(cabinetUrl(pathname, id))}
          options={points.map((item) => ({ value: item.id, label: [serviceDisplayName(item), item.address].filter(Boolean).join(", ") }))}
        />
      )}
      {query.isPending && <div className="grid gap-4" role="status" aria-label="Загружаем сервис"><Skeleton className="h-10 w-1/2" /><Skeleton className="h-64" /></div>}
      {query.isError && (
        <Alert title="Не удалось загрузить сервисы" action={<Button variant="secondary" size="sm" className="min-h-11" loading={query.isFetching} onClick={() => void query.refetch()}>Повторить</Button>}>
          {errorText(query.error)}
        </Alert>
      )}
      {query.data && !point && (
        <EmptyState className="bg-white" icon={<Store className="size-6" />} title="Нет доступа к этому сервису" description="Выберите свой сервис выше или попросите владельца добавить вас." />
      )}
      {point && <div className="grid min-w-0 gap-6" key={point.id}>{children(point)}</div>}
    </div>
  );
}
