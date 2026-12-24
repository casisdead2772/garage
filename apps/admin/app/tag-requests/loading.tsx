export default function TagRequestsLoading() {
  return (
    <section className="empty-state empty-state--large" role="status" aria-live="polite">
      <p className="eyebrow">Модерация</p>
      <h1 className="page-title">Загружаем специализации и марки…</h1>
      <p>Получаем очередь заявок из API.</p>
    </section>
  );
}
