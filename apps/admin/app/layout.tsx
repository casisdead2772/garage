import type { Metadata } from 'next';
import { appConfig } from '@/config/app';
import { Onest } from 'next/font/google';
import { Toaster } from '@/components/ui/toaster';
import { AppShell } from '@/components/app-shell';
import { adminAccess } from '@/lib/auth';
import './globals.css';

const onest = Onest({ subsets: ['latin', 'cyrillic'], variable: '--font-onest', display: 'swap' });

export const metadata: Metadata = {
  title: {
    default: `${appConfig.domain} admin`,
    template: `%s · ${appConfig.domain} admin`,
  },
  description: `Панель администратора платформы ${appConfig.name}`,
};

export default async function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang={appConfig.regional.language} className={onest.variable}>
      <body>
        <AppShell signedIn={(await adminAccess()).status === 'admin'}>{children}</AppShell>
        <Toaster />
      </body>
    </html>
  );
}
