"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

type ClaimResult = { id: string; status: string; version: number };

const fieldClasses = "min-h-13 w-full rounded-xl border border-line bg-white px-4 py-3 text-[15px] font-normal text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-4 focus:ring-brand/10 disabled:cursor-not-allowed disabled:bg-canvas";
const primaryButtonClasses = "inline-flex min-h-12 w-full items-center justify-center rounded-xl border border-brand bg-brand px-5 py-3 text-center text-sm font-semibold text-white transition-colors hover:border-brand-dark hover:bg-brand-dark focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-brand/20 disabled:cursor-not-allowed disabled:border-line disabled:bg-line disabled:text-muted";

export default function ClaimForm({ pointId, nextPath, loggedIn }: { pointId: string; nextPath: string; loggedIn: boolean }) {
  const router = useRouter();
  const [method, setMethod] = useState("company_phone");
  const [comment, setComment] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [claim, setClaim] = useState<ClaimResult | null>(null);

  async function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!loggedIn) {
      router.push(`/login?next=${encodeURIComponent(nextPath)}`);
      return;
    }
    setLoading(true);
    setError("");
    try {
      const response = await fetch(`/api/auto-service-points/${pointId}/claims`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ verification_method: method, comment }),
      });
      if (response.status === 401) {
        router.push(`/login?next=${encodeURIComponent(nextPath)}`);
        return;
      }
      const body = await response.json().catch(() => null) as ClaimResult & { error?: { message?: string } } | null;
      if (!response.ok) throw new Error(body?.error?.message || "Не удалось отправить заявку");
      setClaim(body);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Не удалось отправить заявку");
    } finally {
      setLoading(false);
    }
  }

  if (claim) {
    return (
      <section role="status">
        <span className="inline-flex size-11 items-center justify-center rounded-full bg-success-soft text-xl text-success" aria-hidden="true">✓</span>
        <p className="mt-5 text-xs font-bold uppercase tracking-[0.12em] text-success">Заявка принята</p>
        <h2 className="mt-2 text-2xl font-bold leading-8 tracking-[-0.025em]">Теперь её проверит администратор</h2>
        <p className="mt-3 text-sm leading-6 text-muted">Доступ к редактированию не выдан автоматически. После решения статус карточки изменится.</p>
        <dl className="mt-6 grid gap-4 rounded-2xl bg-canvas p-4">
          <div className="grid gap-1">
            <dt className="text-xs font-medium text-muted">Номер заявки</dt>
            <dd className="break-all font-mono text-xs leading-5 text-ink">{claim.id}</dd>
          </div>
          <div className="grid gap-1">
            <dt className="text-xs font-medium text-muted">Статус</dt>
            <dd className="text-sm font-semibold text-ink">На проверке</dd>
          </div>
        </dl>
      </section>
    );
  }

  return (
    <form className="grid gap-5" onSubmit={submit}>
      <div>
        <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">Проверка владельца</p>
        <h2 className="mt-2 text-2xl font-bold tracking-[-0.025em]">Подтвердите связь с сервисом</h2>
      </div>
      <label className="grid gap-2 text-sm font-semibold text-ink">
        <span>Как подтвердить право управления</span>
        <select className={fieldClasses} value={method} onChange={(event) => setMethod(event.target.value)} disabled={loading}>
          <option value="company_phone">По телефону компании</option>
          <option value="manual">Ручная проверка администратором</option>
        </select>
      </label>
      <label className="grid gap-2 text-sm font-semibold text-ink">
        <span>Комментарий для проверки</span>
        <textarea
          className="min-h-32 w-full resize-y rounded-xl border border-line bg-white px-4 py-3 text-[15px] font-normal leading-6 text-ink outline-none transition placeholder:text-muted/70 hover:border-muted/50 focus:border-brand focus:ring-4 focus:ring-brand/10 disabled:cursor-not-allowed disabled:bg-canvas"
          value={comment}
          onChange={(event) => setComment(event.target.value)}
          maxLength={2000}
          rows={5}
          placeholder="Укажите вашу роль в компании и данные, которые помогут сверить карточку"
          disabled={loading}
        />
      </label>
      <label className="flex cursor-pointer items-start gap-3 text-sm font-normal leading-6 text-muted">
        <input className="mt-1 size-4 shrink-0 accent-brand" type="checkbox" required disabled={loading} />
        <span>Подтверждаю, что имею право представлять эту точку обслуживания</span>
      </label>
      {error && <p className="rounded-xl border border-brand/10 bg-brand-soft px-4 py-3 text-sm leading-6 text-brand-dark" role="alert">{error}</p>}
      <button className={primaryButtonClasses} type="submit" disabled={loading}>
        {loading ? "Отправляем…" : loggedIn ? "Отправить на проверку" : "Войти и продолжить"}
      </button>
      <p className="text-xs leading-5 text-muted">Заявка не даёт доступ автоматически. Повторная активная заявка для того же аккаунта будет отклонена.</p>
    </form>
  );
}
