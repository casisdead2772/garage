"use client";

import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";

export default function ErrorPage({ retry }: { error: Error & { digest?: string }; retry: () => void }) {
  return (
    <main id="main" className="grid min-h-screen place-items-center bg-canvas px-4 py-12 text-ink sm:px-6">
      <Card className="w-full max-w-2xl p-7 text-center sm:p-12" role="alert">
        <h1 className="text-3xl font-extrabold leading-tight tracking-[-0.035em] sm:text-4xl">Не удалось открыть страницу</h1>
        <p className="mx-auto mt-4 max-w-md leading-7 text-muted">Попробуйте загрузить её ещё раз или вернитесь в каталог.</p>
        <div className="mt-7 flex flex-col justify-center gap-3 sm:flex-row">
          <Button onClick={() => retry()}>Повторить</Button>
          <Button asChild variant="secondary"><Link href="/">Открыть каталог</Link></Button>
        </div>
      </Card>
    </main>
  );
}
