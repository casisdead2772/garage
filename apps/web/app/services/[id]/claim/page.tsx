import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import ClaimForm from "../../../components/claim-form";
import SiteFooter from "../../../components/site-footer";
import SiteHeader from "../../../components/site-header";
import { CATEGORY_LABELS, displayName } from "../../../../lib/auto-service-points";
import { currentUser } from "../../../../lib/auth";
import { getAutoServicePoint } from "../../../../lib/server-api";

export const metadata: Metadata = { title: "Заявка на управление карточкой" };

export default async function ClaimPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const [point, user] = await Promise.all([getAutoServicePoint(id), currentUser()]);
  if (!point) notFound();
  const path = `/services/${id}/claim`;

  return (
    <>
      <SiteHeader />
      <main id="main" className="min-h-screen bg-canvas py-6 text-ink sm:py-8 lg:py-12">
        <div className="mx-auto w-[calc(100%-2rem)] max-w-6xl sm:w-[calc(100%-3rem)]">
          <nav className="flex min-w-0 flex-wrap items-center gap-2 text-sm text-muted" aria-label="Хлебные крошки">
            <Link className="max-w-full overflow-hidden text-ellipsis whitespace-nowrap font-medium transition-colors hover:text-brand" href={`/services/${id}`}>
              {displayName(point)}
            </Link>
            <span className="text-line" aria-hidden="true">/</span>
            <span aria-current="page">Управление карточкой</span>
          </nav>

          <div className="mt-8 grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_minmax(380px,0.9fr)] lg:gap-12 xl:gap-16">
            <section className="lg:pt-5">
              <p className="text-xs font-bold uppercase tracking-[0.12em] text-brand">
                {CATEGORY_LABELS[point.category]} · {point.city}
              </p>
              <h1 className="mt-4 text-3xl font-extrabold leading-tight tracking-[-0.035em] sm:text-4xl lg:text-[44px]">
                Заявка на управление
              </h1>
              <h2 className="mt-4 text-xl font-semibold leading-7 text-ink">{displayName(point)}</h2>
              <p className="mt-5 max-w-xl text-base leading-7 text-muted">
                Мы проверим связь заявителя с компанией. Только после одобрения появятся
                членство владельца и доступ к редактированию.
              </p>
              <ul className="mt-7 grid max-w-xl gap-4 text-sm leading-6 text-muted">
                {[
                  "Никакого автоматического присваивания карточки.",
                  "Решение и комментарий администратора сохраняются в аудите.",
                  "Файлы доказательств будут добавлены отдельным защищённым этапом.",
                ].map((fact) => (
                  <li className="flex items-start gap-3" key={fact}>
                    <span className="mt-0.5 inline-flex size-5 shrink-0 items-center justify-center rounded-full bg-success-soft text-xs font-bold text-success" aria-hidden="true">✓</span>
                    <span>{fact}</span>
                  </li>
                ))}
              </ul>
              {user && (
                <p className="mt-7 inline-flex max-w-full flex-wrap rounded-xl border border-line bg-white px-4 py-3 text-sm text-muted">
                  Вы вошли как <strong className="ml-1 break-all font-semibold text-ink">{user.phone}</strong>
                </p>
              )}
            </section>

            <section className="rounded-3xl border border-line bg-white p-5 shadow-card sm:p-7 lg:p-8">
              {point.claim_status === "claimed" ? (
                <div role="status">
                  <span className="inline-flex size-11 items-center justify-center rounded-full bg-success-soft text-xl text-success" aria-hidden="true">✓</span>
                  <h2 className="mt-5 text-2xl font-bold tracking-[-0.025em]">У карточки уже есть владелец</h2>
                  <p className="mt-3 text-sm leading-6 text-muted">Если вы сотрудник сервиса, владелец должен добавить вас в члены команды.</p>
                  <Link className="mt-5 inline-flex min-h-11 items-center font-semibold text-brand underline decoration-brand/30 underline-offset-4 transition-colors hover:text-brand-dark" href={`/services/${id}`}>
                    Вернуться к карточке
                  </Link>
                </div>
              ) : (
                <ClaimForm pointId={id} nextPath={path} loggedIn={Boolean(user)} />
              )}
            </section>
          </div>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
