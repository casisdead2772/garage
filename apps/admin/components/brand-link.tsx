import Image from 'next/image';
import Link from 'next/link';
import { appConfig } from '@/config/app';

export function BrandLink() {
  return (
    <Link className="flex min-h-11 min-w-0 items-center gap-3 rounded-xl px-2 no-underline" href="/" prefetch={false} aria-label={`${appConfig.name} Admin, на главную`}>
      <Image src="/passat-logo.webp" width={56} height={34} priority alt="" />
      <span className="truncate text-base font-bold tracking-[-0.02em] text-ink">{appConfig.name}</span>
      <span className="rounded-lg bg-brand-soft px-2 py-1 text-[11px] font-bold leading-none text-brand-dark">Admin</span>
    </Link>
  );
}
