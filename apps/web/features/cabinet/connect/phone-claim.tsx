"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Phone } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { toast } from "sonner";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Card, SectionHeader } from "@/components/ui/card";
import { Field, Input } from "@/components/ui/field";
import { Skeleton } from "@/components/ui/states";
import { pointsKey, useCabinetRequest } from "@/features/cabinet/api";
import { ApiError, errorText } from "@/lib/api-client";
import type { ClaimablePhone, ClaimablePoint } from "@/lib/service-cabinet";

type Challenge = { challenge_id: string; resend_in: number; test_code?: string };

const OWNED = "У этого сервиса уже появился владелец";

function AppealLink({ pointId, label }: { pointId: string; label: string }) {
  return <Button asChild variant="secondary" block><Link href={`/cabinet/appeals/new?point=${encodeURIComponent(pointId)}`}>{label}</Link></Button>;
}

function CodeForm({ point, phone, challenge, sending, onResend, onBack }: {
  point: ClaimablePoint;
  phone: ClaimablePhone;
  challenge: Challenge;
  sending: boolean;
  onResend: () => void;
  onBack: () => void;
}) {
  const request = useCabinetRequest();
  const client = useQueryClient();
  const router = useRouter();
  const [code, setCode] = useState("");
  const [wait, setWait] = useState(challenge.resend_in);
  useEffect(() => {
    const timer = setInterval(() => setWait((left) => Math.max(0, left - 1)), 1000);
    return () => clearInterval(timer);
  }, []);

  const verify = useMutation({
    mutationFn: () => request(`/api/service/claimable-points/${point.id}/verify`, {
      method: "POST",
      body: { challenge_id: challenge.challenge_id, code },
      messages: {
        400: "Код не подошёл или устарел. Проверьте цифры или запросите новый",
        409: OWNED,
        429: "Слишком много неверных попыток. Запросите новый код",
      },
    }),
    onSuccess: async () => {
      toast.success("Готово, сервис ваш");
      await client.invalidateQueries({ queryKey: pointsKey });
      router.replace(`/cabinet?point_id=${point.id}`);
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    verify.mutate();
  }

  return (
    <form className="grid gap-5" onSubmit={submit}>
      <p className="text-sm leading-6">Отправили код на номер <strong className="whitespace-nowrap">{phone.masked}</strong>. Он действует 10 минут.</p>
      {challenge.test_code && <Alert tone="info">Код для локальной разработки: <strong className="tracking-[0.12em]">{challenge.test_code}</strong></Alert>}
      <Field label="Код из сообщения">
        <Input
          className="min-h-16 text-center text-2xl font-bold tracking-[0.4em] sm:text-2xl"
          value={code}
          onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
          inputMode="numeric"
          autoComplete="one-time-code"
          autoFocus
          required
        />
      </Field>
      {verify.isError && <Alert>{errorText(verify.error)}</Alert>}
      <Button type="submit" block loading={verify.isPending} disabled={code.length !== 6}>Подтвердить</Button>
      <div className="flex flex-col gap-2 sm:flex-row sm:justify-between">
        <Button variant="ghost" onClick={onBack}>Другой номер</Button>
        <Button variant="ghost" className="tabular-nums" loading={sending} disabled={wait > 0} onClick={onResend}>{wait > 0 ? `Новый код через ${wait} с` : "Отправить код ещё раз"}</Button>
      </div>
    </form>
  );
}

export function PhoneClaim({ pointId }: { pointId: string }) {
  const request = useCabinetRequest();
  const path = `/api/service/claimable-points/${encodeURIComponent(pointId)}`;
  const query = useQuery({
    queryKey: ["cabinet", "claimable", pointId, "claim"],
    queryFn: () => request<{ item: ClaimablePoint; phone_claims_available: boolean }>(path, { messages: { 400: "Сервис не найден", 404: "Сервис не найден" } }),
  });
  const [sent, setSent] = useState<{ phone: ClaimablePhone; challenge: Challenge } | null>(null);
  const send = useMutation({
    mutationFn: (target: ClaimablePhone) => request<Challenge>(`${path}/code`, {
      method: "POST",
      body: { phone_id: target.id },
      messages: {
        409: OWNED,
        429: "Код уже отправляли. Подождите минуту. Если не поможет, попробуйте через час",
        503: "Сейчас не получается отправить код. Можно подтвердить сервис документами",
      },
    }),
    onSuccess: (challenge, phone) => setSent({ phone, challenge }),
    onError: (reason) => { if (reason instanceof ApiError && reason.status === 409) void query.refetch(); },
  });

  const back = <Link className="inline-flex min-h-11 w-fit items-center gap-2 text-sm font-semibold text-muted hover:text-ink" href="/cabinet/connect"><ArrowLeft className="size-4" aria-hidden="true" />Выбрать другой сервис</Link>;

  if (query.isPending) return <Skeleton className="h-80" />;
  if (query.isError) return <div className="grid gap-4">{back}<Alert>{errorText(query.error)}</Alert></div>;

  const { item: point, phone_claims_available: available } = query.data;
  const canUsePhone = point.ownership === "free" && available && point.phones.length > 0;
  return (
    <div className="grid gap-4">
      {back}
      <SectionHeader as="h1" title={point.name} description={[point.address, point.city].filter(Boolean).join(", ")} />
      <Card className="grid gap-5">
        {point.ownership === "yours" && (
          <>
            <p className="font-semibold">Этот сервис уже ваш.</p>
            <Button asChild block><Link href={`/cabinet?point_id=${point.id}`}>Открыть кабинет</Link></Button>
          </>
        )}
        {point.ownership === "owned" && (
          <>
            <div>
              <h2 className="text-xl font-bold">У сервиса уже есть владелец</h2>
              <p className="mt-2 text-sm leading-6 text-muted">Если вы здесь работаете, попросите владельца пригласить вас по номеру телефона. Если сервис на самом деле ваш, отправьте обращение с документами.</p>
            </div>
            <AppealLink pointId={point.id} label="Это мой сервис, есть документы" />
          </>
        )}
        {point.ownership === "free" && !canUsePhone && (
          <>
            <p className="text-sm leading-6">{point.phones.length === 0 ? "В карточке нет телефона, на который можно отправить код." : "Подтверждение по телефону сейчас недоступно."} Подтвердите сервис документами.</p>
            <AppealLink pointId={point.id} label="Подтвердить документами" />
          </>
        )}
        {canUsePhone && sent && (
          <CodeForm key={sent.challenge.challenge_id} point={point} phone={sent.phone} challenge={sent.challenge} sending={send.isPending} onResend={() => send.mutate(sent.phone)} onBack={() => setSent(null)} />
        )}
        {canUsePhone && !sent && (
          <>
            <div>
              <h2 className="text-xl font-bold">Куда отправить код?</h2>
              <p className="mt-2 text-sm leading-6 text-muted">Это номера из карточки. Введите полученный код, и сервис станет вашим.</p>
            </div>
            <ul className="grid gap-2">
              {point.phones.map((item) => (
                <li key={item.id}>
                  <Button size="lg" block className="h-auto flex-wrap whitespace-normal" loading={send.isPending && send.variables.id === item.id} disabled={send.isPending} onClick={() => send.mutate(item)}>
                    <Phone className="size-5" aria-hidden="true" />
                    <span className="tabular-nums">{item.masked}</span>
                    {item.label && <span className="text-sm font-normal">{item.label}</span>}
                  </Button>
                </li>
              ))}
            </ul>
            <AppealLink pointId={point.id} label="Нет доступа к этим номерам" />
          </>
        )}
        {send.isError && <Alert>{errorText(send.error)}</Alert>}
      </Card>
    </div>
  );
}
