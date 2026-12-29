import type { Metadata } from 'next';
import Image from 'next/image';
import { redirect } from 'next/navigation';
import { LoginForm } from '@/components/login-form';
import { Alert } from '@/components/ui/alert';
import { Card } from '@/components/ui/card';
import { appConfig } from '@/config/app';
import { adminAccess } from '@/lib/auth';
import { safeNextPath } from '@/lib/safe-next';
import { testLogin } from '@/lib/test-login';

export const metadata: Metadata = { title: 'Вход администратора' };

export default async function LoginPage({ searchParams }: { searchParams: Promise<{ next?: string | string[] }> }) {
  const { next } = await searchParams;
  const nextPath = safeNextPath(next, '/');
  const access = await adminAccess();
  if (access.status === 'admin') redirect(nextPath);
  const test = testLogin();

  return (
    <div className="mx-auto w-full max-w-md py-4 sm:py-12">
      <Image className="mb-6 h-auto w-20 mix-blend-multiply" src="/passat-logo.webp" width={80} height={49} priority alt={appConfig.name} />
      <h1 className="text-2xl font-bold tracking-[-0.03em] sm:text-3xl">Вход администратора</h1>
      <p className="mb-6 mt-2 text-sm leading-6 text-muted">Пришлём код на номер, которому выдана роль администратора.</p>
      {access.status === 'forbidden' && (
        <Alert tone="warning" className="mb-4">Вы вошли как {access.phone}, но у этого номера нет роли администратора.</Alert>
      )}
      {test && (
        <Alert tone="info" title="Тестовый вход" className="mb-4">
          Телефон: <strong>{test.phone}</strong><br />Код: <strong>{test.code}</strong>
        </Alert>
      )}
      <Card><LoginForm nextPath={nextPath} test={test} /></Card>
    </div>
  );
}
