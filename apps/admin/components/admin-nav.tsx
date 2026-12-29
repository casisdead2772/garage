'use client';

import { LoaderCircle, LogIn, Menu } from 'lucide-react';
import Link, { useLinkStatus } from 'next/link';
import { usePathname } from 'next/navigation';
import { useState } from 'react';
import { LogoutButton } from '@/components/logout-button';
import { Button } from '@/components/ui/button';
import { Sheet } from '@/components/ui/dialog';
import { cn } from '@/lib/cn';
import { NAV_ITEMS } from '@/lib/nav';

/** The pages are not prefetched, so the link itself shows that the click was accepted. */
function LinkProgress() {
  const { pending } = useLinkStatus();
  return pending ? <LoaderCircle className="ml-auto size-4 animate-spin" aria-hidden="true" /> : null;
}

export function AdminNav({ signedIn, onNavigate }: { signedIn: boolean; onNavigate?: () => void }) {
  const pathname = usePathname();

  return (
    <div className="flex flex-1 flex-col justify-between gap-8">
      <nav aria-label="Основная навигация">
        <ul className="grid gap-1">
          {NAV_ITEMS.map(({ href, label, icon: Icon }) => {
            const active = href === '/' ? pathname === '/' : pathname === href || pathname.startsWith(`${href}/`);
            return (
              <li key={href}>
                <Link
                  href={href}
                  prefetch={false}
                  onClick={onNavigate}
                  aria-current={active ? 'page' : undefined}
                  className={cn(
                    'flex min-h-11 items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold no-underline transition-colors',
                    active ? 'bg-brand-soft text-brand-dark' : 'text-muted hover:bg-canvas hover:text-ink',
                  )}
                >
                  <Icon className="size-5 shrink-0" aria-hidden="true" />
                  {label}
                  <LinkProgress />
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
      {signedIn ? (
        <LogoutButton />
      ) : (
        <Button asChild variant="secondary" size="sm" block className="min-h-11">
          <Link href="/login" prefetch={false} onClick={onNavigate}><LogIn className="size-4" aria-hidden="true" />Войти</Link>
        </Button>
      )}
    </div>
  );
}

export function MobileNav({ signedIn }: { signedIn: boolean }) {
  const [open, setOpen] = useState(false);
  return (
    <Sheet
      open={open}
      onOpenChange={setOpen}
      title="Меню"
      trigger={<Button variant="ghost" size="icon" aria-label="Открыть меню"><Menu className="size-6" aria-hidden="true" /></Button>}
    >
      <div className="flex min-h-full flex-col">
        <AdminNav signedIn={signedIn} onNavigate={() => setOpen(false)} />
      </div>
    </Sheet>
  );
}
