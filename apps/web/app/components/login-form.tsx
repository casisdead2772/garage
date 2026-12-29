"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, Input, PhoneInput } from "@/components/ui/field";
import { appConfig } from "@/config/app";
import { apiRequest, errorText } from "@/lib/api-client";
import { fullPhone } from "@/lib/phone";

// The API sends at most one code per phone in this interval.
const RESEND_SECONDS = 30;

type Challenge = { challenge_id: string; test_code?: string };

const PHONE_HELP = `Введите номер в международном формате, например ${appConfig.regional.phoneExample}`;
const TOO_MANY = "Слишком много запросов кода. Подождите минуту. Если не поможет, попробуйте снова через час";

function requestChallenge(phone: string): Promise<Challenge> {
  return apiRequest<Challenge>("/api/auth/otp/request", {
    method: "POST",
    body: { phone },
    messages: { 400: PHONE_HELP, 429: TOO_MANY, 503: "Сейчас не получается отправить код. Попробуйте позже" },
    fallback: "Не удалось запросить код. Попробуйте ещё раз",
  });
}

function useCountdown() {
  const [endsAt, setEndsAt] = useState(0);
  const [secondsLeft, setSecondsLeft] = useState(0);

  useEffect(() => {
    if (!endsAt) return;
    const timer = setInterval(() => {
      const left = Math.max(0, Math.ceil((endsAt - Date.now()) / 1000));
      setSecondsLeft(left);
      if (left === 0) clearInterval(timer);
    }, 500);
    return () => clearInterval(timer);
  }, [endsAt]);

  function start(seconds: number) {
    setEndsAt(Date.now() + seconds * 1000);
    setSecondsLeft(seconds);
  }
  return { secondsLeft, start };
}

type LoginFormProps = {
  initialPhone?: string;
  /** The heading is dropped where the surrounding dialog already has one. */
  compact?: boolean;
} & (
  /** Where to go after sign-in, or what to do instead of leaving the page. */
  | { nextPath: string; onSuccess?: never }
  | { nextPath?: never; onSuccess: () => void }
);

export default function LoginForm({ nextPath, onSuccess, initialPhone, compact = false }: LoginFormProps) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const codeInput = useRef<HTMLInputElement>(null);
  const [phone, setPhone] = useState<string>(initialPhone || appConfig.regional.phonePrefix);
  const [challenge, setChallenge] = useState<Challenge | null>(null);
  const [code, setCode] = useState("");
  const [pending, setPending] = useState<"request" | "verify" | null>(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const { secondsLeft, start } = useCountdown();

  async function requestCode(event?: FormEvent) {
    event?.preventDefault();
    if (pending) return;
    setPending("request");
    setError("");
    setNotice("");
    try {
      const next = await requestChallenge(fullPhone(phone));
      if (challenge?.challenge_id === next.challenge_id) {
        setNotice("Код уже отправлен. Введите последний полученный.");
      } else if (challenge) {
        setCode("");
        setNotice("Запросили новый код. Прежний больше не нужен.");
      }
      setChallenge(next);
      start(RESEND_SECONDS);
      codeInput.current?.focus();
    } catch (reason) {
      setError(errorText(reason, "Не удалось запросить код. Попробуйте ещё раз"));
    } finally {
      setPending(null);
    }
  }

  async function verifyCode(event: FormEvent) {
    event.preventDefault();
    if (!challenge || pending) return;
    setPending("verify");
    setError("");
    setNotice("");
    try {
      await apiRequest("/api/auth/otp/verify", {
        method: "POST",
        body: { challenge_id: challenge.challenge_id, code },
        messages: { 400: "Код не подошёл или истёк. Проверьте цифры или запросите новый", 403: "Этот аккаунт заблокирован" },
        fallback: "Не удалось войти. Попробуйте ещё раз",
      });
      // Nothing cached for a previous account may be shown to this one.
      queryClient.clear();
      if (onSuccess) {
        onSuccess();
        return;
      }
      router.replace(nextPath);
      router.refresh();
    } catch (reason) {
      setError(errorText(reason, "Не удалось войти. Попробуйте ещё раз"));
      setPending(null);
    }
  }

  if (!challenge) {
    return (
      <form className="grid gap-6" onSubmit={requestCode}>
        <div>
          {!compact && <h1 className="mb-3 text-2xl font-bold tracking-[-0.025em] sm:text-3xl">Вход по номеру телефона</h1>}
          <p className="text-sm leading-6 text-muted">Пароль не нужен: пришлём код на этот номер. Если аккаунта ещё нет, он появится после подтверждения.</p>
        </div>
        <Field label="Номер телефона" hint={`С кодом страны, например ${appConfig.regional.phoneExample}`}>
          <PhoneInput value={phone} onChange={(event) => setPhone(event.target.value)} autoComplete="tel" required readOnly={pending !== null} />
        </Field>
        {error && <Alert>{error}</Alert>}
        <Button type="submit" block loading={pending !== null}>{pending ? "Запрашиваем…" : "Получить код"}</Button>
      </form>
    );
  }

  return (
    <form className="grid gap-6" onSubmit={verifyCode}>
      <div>
        {!compact && <h1 className="mb-3 text-2xl font-bold tracking-[-0.025em] sm:text-3xl">Введите код</h1>}
        <p className="break-words text-sm leading-6 text-muted">Код для номера <span className="font-semibold text-ink">{phone}</span> действует 10 минут.</p>
      </div>
      {challenge.test_code && <Alert tone="info">Код для локальной разработки: <strong className="tracking-[0.12em]">{challenge.test_code}</strong></Alert>}
      <Field label="Шесть цифр из сообщения">
        <Input
          ref={codeInput}
          className="min-h-16 text-center text-2xl font-bold tracking-[0.4em] sm:text-2xl"
          value={code}
          onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
          inputMode="numeric"
          autoComplete="one-time-code"
          required
          autoFocus
          readOnly={pending !== null}
        />
      </Field>
      {error && <Alert>{error}</Alert>}
      {notice && <Alert tone="success">{notice}</Alert>}
      <Button type="submit" block loading={pending === "verify"} disabled={pending !== null || code.length !== 6}>{pending === "verify" ? "Проверяем…" : "Войти"}</Button>
      <div className="flex flex-col gap-2 sm:flex-row sm:justify-between">
        <Button className="min-h-11" size="sm" variant="ghost" disabled={pending !== null} onClick={() => { setChallenge(null); setCode(""); setError(""); setNotice(""); }}>Изменить номер</Button>
        <Button className="min-h-11 tabular-nums" size="sm" variant="ghost" loading={pending === "request"} disabled={pending !== null || secondsLeft > 0} onClick={() => void requestCode()}>
          {secondsLeft > 0 ? `Новый код через ${secondsLeft} с` : "Отправить код ещё раз"}
        </Button>
      </div>
    </form>
  );
}
