import Link from "next/link";
import SiteFooter from "@/app/components/site-footer";
import SiteHeader from "@/app/components/site-header";
import { Button } from "@/components/ui/button";
import { Plate } from "@/components/ui/plate";

export default function NotFound() {
  return (
    <>
      <SiteHeader />
      <main id="main" className="grid min-h-[70vh] place-items-center bg-canvas px-4 py-12 text-ink sm:px-6">
        <div className="w-full max-w-2xl text-center">
          <Plate size="lg" aria-hidden="true">404</Plate>
          <h1 className="mt-8 text-3xl font-extrabold leading-tight tracking-[-0.035em] sm:text-4xl">Страница не найдена</h1>
          <p className="mx-auto mt-4 max-w-md leading-7 text-muted">Проверьте адрес. Если вы искали автосервис, его карточку могли удалить или ещё не опубликовать.</p>
          <Button asChild className="mt-7"><Link href="/">Открыть каталог</Link></Button>
        </div>
      </main>
      <SiteFooter />
    </>
  );
}
