import Image from 'next/image';
import Link from 'next/link';
import { SidebarNav } from '@/components/sidebar-nav';
import { appConfig } from '@/config/app';

export function AppShell({ children }: { children: React.ReactNode }) {
  return (
    <div className="shell">
      <a className="skip-link" href="#main-content">Перейти к содержимому</a>
      <header className="topbar">
        <Link className="brand" href="/" aria-label={`${appConfig.domain} admin — на главную`}>
          <Image src="/passat-logo.webp" width={140} height={85} priority alt="Красный Volkswagen Passat B3 в универсале" />
          <span className="brand-domain">{appConfig.domain}</span>
          <span className="brand-name">Admin</span>
        </Link>
        <span className="environment-label">Локальный контур</span>
        <SidebarNav />
      </header>
      <main id="main-content" className="content">{children}</main>
    </div>
  );
}
