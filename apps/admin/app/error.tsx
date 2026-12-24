'use client';

export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <section className="error-panel" role="alert">
      <p className="eyebrow">Ошибка загрузки</p>
      <h1 className="page-title">Не удалось открыть раздел</h1>
      <p className="page-lead">API временно недоступен или вернул неожиданный ответ.</p>
      <button className="button" type="button" onClick={reset}>Повторить запрос</button>
    </section>
  );
}
