import type { ReactNode } from 'react';
import { AdminNav, MobileNav } from '@/components/admin-nav';
import { BrandLink } from '@/components/brand-link';

export function AppShell({ signedIn, children }: { signedIn: boolean; children: ReactNode }) {
  if (!signedIn) {
    return <main id="main-content" className="mx-auto w-full min-w-0 max-w-7xl px-4 py-6 sm:px-6">{children}</main>;
  }
  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[17rem_minmax(0,1fr)]">
      <a className="fixed left-4 top-2 z-[1300] -translate-y-24 rounded-xl bg-brand px-4 py-3 text-sm font-semibold text-white focus:translate-y-0" href="#main-content">
        Перейти к содержимому
      </a>
      <aside className="sticky top-0 hidden h-dvh flex-col gap-8 overflow-y-auto border-r border-line bg-white px-4 py-6 lg:flex">
        <BrandLink />
        <AdminNav signedIn={signedIn} />
      </aside>
      <header className="sticky top-0 z-[1100] flex h-16 items-center justify-between gap-3 border-b border-line bg-white px-4 lg:hidden">
        <BrandLink />
        <MobileNav signedIn={signedIn} />
      </header>
      <main id="main-content" tabIndex={-1} className="mx-auto w-full min-w-0 max-w-7xl px-4 py-6 outline-none sm:px-6 lg:px-10 lg:py-10">
        {children}
      </main>
    </div>
  );
}
