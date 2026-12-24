"use client";

import { useQuery } from "@tanstack/react-query";
import { MapPin, Plus, Search } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { useCabinetRequest } from "@/features/cabinet/api";
import { errorText } from "@/lib/api-client";
import { CATEGORY_LABELS } from "@/lib/auto-service-points";
import type { ClaimablePoint } from "@/lib/service-cabinet";
import { CreateServiceForm } from "./create-service-form";
import { PhoneClaim } from "./phone-claim";

type SearchResult = { items: ClaimablePoint[]; phone_claims_available: boolean };

const connectUrl = (params: Record<string, string>) => `/cabinet/connect?${new URLSearchParams(params)}`;

function ResultCard({ point }: { point: ClaimablePoint }) {
  return (
    <Card className="grid gap-4 sm:grid-cols-[1fr_auto] sm:items-center">
      <div className="min-w-0">
        <h2 className="break-words font-bold">{point.name}</h2>
        <p className="mt-1 flex items-start gap-1.5 text-sm text-muted"><MapPin className="mt-0.5 size-4 shrink-0" aria-hidden="true" />{[point.address, point.city].filter(Boolean).join(", ")}</p>
        <p className="mt-1 text-sm text-muted">{[CATEGORY_LABELS[point.category], ...point.phones.map((phone) => phone.masked)].join(" · ")}</p>
        {point.ownership === "owned" && <Badge className="mt-2">Уже есть владелец</Badge>}
      </div>
      {point.ownership === "yours"
        ? <Button asChild variant="secondary"><Link href={`/cabinet?point_id=${point.id}`}>Открыть кабинет</Link></Button>
        : <Button asChild><Link href={connectUrl({ point: point.id })}>Это мой сервис</Link></Button>}
    </Card>
  );
}

function SearchStep({ query }: { query: string }) {
  const request = useCabinetRequest();
  const router = useRouter();
  const [text, setText] = useState(query);
  const [hint, setHint] = useState("");
  const results = useQuery({
    queryKey: ["cabinet", "claimable-search", query],
    enabled: query !== "",
    queryFn: ({ signal }) => request<SearchResult>(`/api/service/claimable-points?q=${encodeURIComponent(query)}`, { signal }),
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    const next = text.trim();
    setHint(next.length < 2 ? "Введите хотя бы два символа" : "");
    if (next.length >= 2) router.push(connectUrl({ q: next }));
  }

  return (
    <div className="grid gap-6">
      <SectionHeader as="h1" title="Подключите свой сервис" description="Сначала поищем его в каталоге: возможно, карточка уже есть." />
      <form className="grid gap-3 sm:grid-cols-[1fr_auto]" onSubmit={submit} role="search">
        <Input className="min-h-14 sm:text-base" value={text} onChange={(event) => setText(event.target.value)} placeholder="Название, телефон или адрес" aria-label="Название, телефон или адрес сервиса" maxLength={200} autoFocus={!query} enterKeyHint="search" />
        <Button type="submit" size="lg" loading={results.isFetching}>{!results.isFetching && <Search className="size-4" aria-hidden="true" />}Найти</Button>
      </form>
      {hint && <Alert tone="info">{hint}</Alert>}
      {results.isLoading && <div role="status" aria-label="Ищем сервис"><Skeleton className="h-28" /></div>}
      {results.isError && <Alert action={<Button size="sm" variant="secondary" className="min-h-11" onClick={() => void results.refetch()}>Повторить</Button>}>{errorText(results.error)}</Alert>}
      {results.data && (
        <section className="grid gap-3" aria-label="Результаты поиска">
          <p className="text-sm text-muted" role="status">{results.data.items.length > 0 ? "Выберите свой сервис:" : "Ничего не нашли. Попробуйте другое слово или номер либо создайте новый сервис."}</p>
          {results.data.items.map((point) => <ResultCard point={point} key={point.id} />)}
        </section>
      )}
      <div className="border-t border-line pt-6">
        <p className="mb-3 text-sm leading-6 text-muted">Нет в каталоге? Создайте карточку сами, это одна короткая форма.</p>
        <Button asChild variant="secondary" size="lg" block>
          <Link href={connectUrl({ new: "1", ...(query && { q: query }) })}><Plus className="size-5 shrink-0" aria-hidden="true" />Моего сервиса здесь нет — создать новый</Link>
        </Button>
      </div>
    </div>
  );
}

/** The step lives in the address, so Back, reload and sign-in return to the same place. */
export function ConnectApp({ query, pointId, creating }: { query: string; pointId: string; creating: boolean }) {
  if (pointId) return <PhoneClaim pointId={pointId} key={pointId} />;
  if (creating) return <CreateServiceForm query={query} />;
  return <SearchStep query={query} key={query} />;
}
