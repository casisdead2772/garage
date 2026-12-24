"use client";

import { useRouter } from "next/navigation";
import { appConfig } from "../../config/app";
import { useState } from "react";

async function errorMessage(response: Response, fallback: string) {
  const body = await response.json().catch(() => null) as { error?: { message?: string } } | null;
  return body?.error?.message || fallback;
}

const inputClasses = "min-h-13 w-full rounded-xl border border-line bg-white px-4 py-3 text-base font-normal text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-4 focus:ring-brand/10 disabled:cursor-not-allowed disabled:bg-canvas";
const otpInputClasses = "min-h-16 w-full rounded-xl border border-line bg-white px-4 py-3 text-center text-2xl font-bold tracking-[0.55em] text-ink outline-none transition placeholder:tracking-[0.35em] placeholder:text-muted/50 hover:border-muted/50 focus:border-brand focus:ring-4 focus:ring-brand/10 disabled:cursor-not-allowed disabled:bg-canvas";
const primaryButtonClasses = "inline-flex min-h-12 w-full items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-semibold text-white transition-colors hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";

export default function LoginForm({ nextPath }: { nextPath: string }) {
  const router = useRouter();
  const [phone, setPhone] = useState<string>(appConfig.regional.phonePrefix);
  const [challengeId, setChallengeId] = useState("");
  const [testCode, setTestCode] = useState("");
  const [code, setCode] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function requestCode(event: React.FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      const response = await fetch("/api/auth/otp/request", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ phone }),
      });
      if (!response.ok) throw new Error(await errorMessage(response, "Не удалось запросить код"));
      const body = await response.json() as { challenge_id: string; test_code?: string };
      setChallengeId(body.challenge_id);
      setTestCode(body.test_code ?? "");
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось запросить код");
    } finally {
      setLoading(false);
    }
  }

  async function verifyCode(event: React.FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      const response = await fetch("/api/auth/otp/verify", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ challenge_id: challengeId, code }),
      });
      if (!response.ok) throw new Error(await errorMessage(response, "Код не подошёл или истёк"));
      router.replace(nextPath);
      router.refresh();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось войти");
      setLoading(false);
    }
  }

  if (challengeId) {
    return (
      <form className="grid gap-6" onSubmit={verifyCode}>
        <div>
          <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Подтверждение номера</p>
          <h2 className="mt-3 text-2xl font-bold tracking-[-0.025em] sm:text-3xl">Введите код</h2>
          <p className="mt-3 break-words text-sm leading-6 text-muted">Запрос для номера <span className="font-medium text-ink">{phone}</span> принят. Код действует 10 минут.</p>
        </div>
        {testCode && (
          <p className="rounded-xl border border-brand/10 bg-brand-soft px-4 py-3 text-center text-sm text-brand-dark">
            Код для локальной разработки: <strong className="font-bold tracking-[0.12em]">{testCode}</strong>
          </p>
        )}
        <label className="grid gap-2 text-sm font-semibold text-ink">
          <span>Шесть цифр</span>
          <input
            className={otpInputClasses}
            value={code}
            onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, 6))}
            inputMode="numeric"
            autoComplete="one-time-code"
            placeholder="••••••"
            maxLength={6}
            required
            autoFocus
            disabled={loading}
          />
        </label>
        {error && <p className="rounded-xl border border-brand/10 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark" role="alert">{error}</p>}
        <button className={primaryButtonClasses} type="submit" disabled={loading || code.length !== 6}>
          {loading ? "Проверяем…" : "Войти"}
        </button>
        <button
          className="inline-flex min-h-11 items-center justify-center justify-self-center rounded-lg px-3 text-sm font-semibold text-brand underline decoration-brand/30 underline-offset-4 transition-colors hover:text-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/15 disabled:cursor-not-allowed disabled:text-muted"
          type="button"
          onClick={() => { setChallengeId(""); setCode(""); setError(""); }}
          disabled={loading}
        >
          Изменить номер
        </button>
      </form>
    );
  }

  return (
    <form className="grid gap-6" onSubmit={requestCode}>
      <div>
        <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Вход в аккаунт</p>
        <h2 className="mt-3 text-2xl font-bold tracking-[-0.025em] sm:text-3xl">Вход по номеру телефона</h2>
        <p className="mt-3 text-sm leading-6 text-muted">Аккаунт создаётся после первого подтверждения. Пароль не нужен.</p>
      </div>
      <label className="grid gap-2 text-sm font-semibold text-ink">
        <span>Номер в международном формате</span>
        <input
          className={inputClasses}
          type="tel"
          value={phone}
          onChange={(event) => setPhone(event.target.value)}
          autoComplete="tel"
          placeholder={appConfig.regional.phoneExample}
          required
          disabled={loading}
        />
      </label>
      {error && <p className="rounded-xl border border-brand/10 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark" role="alert">{error}</p>}
      <button className={primaryButtonClasses} type="submit" disabled={loading}>
        {loading ? "Запрашиваем…" : "Получить код"}
      </button>
      <p className="text-center text-xs leading-5 text-muted">Код будет отправлен на указанный номер.</p>
    </form>
  );
}
