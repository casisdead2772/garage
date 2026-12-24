import Link from 'next/link';

export default function NotFound() {
  return (
    <section className="empty-state">
      <p className="eyebrow">404</p>
      <h1 className="page-title">Запись не найдена</h1>
      <p>Карточка отсутствует в активном каталоге или была удалена.</p>
      <Link className="button" href="/services">Вернуться к сервисам</Link>
    </section>
  );
}
