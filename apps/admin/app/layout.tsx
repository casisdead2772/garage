import type { Metadata } from 'next';
import { appConfig } from '@/config/app';
import { AppShell } from '@/components/app-shell';
import './globals.css';

export const metadata: Metadata = {
  title: {
    default: `${appConfig.domain} admin`,
    template: `%s · ${appConfig.domain} admin`,
  },
  description: `Панель администратора платформы ${appConfig.name}`,
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang={appConfig.regional.language}>
      <body>
        <AppShell>{children}</AppShell>
      </body>
    </html>
  );
}
