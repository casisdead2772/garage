import type { Metadata } from 'next';
import Image from 'next/image';
import { LoginForm } from '@/components/login-form';
import { appConfig } from '@/config/app';

export const metadata: Metadata = { title: 'Вход администратора' };

type LoginSearchParams = Promise<{ next?: string | string[] }>;

export default async function LoginPage({ searchParams }: { searchParams: LoginSearchParams }) {
  const params = await searchParams;
  const requested = Array.isArray(params.next) ? params.next[0] : params.next;
  const nextPath = requested?.startsWith('/') && !requested.startsWith('//') ? requested : '/claims';

  return (
    <div className="admin-login">
      <section className="admin-login__intro">
        <p className="eyebrow">{appConfig.domain} · модерация</p>
        <h1 className="page-title">Модерация без самозваных владельцев</h1>
        <p className="page-lead">Войдите с аккаунтом, которому выдана роль администратора.</p>
      </section>
      <section className="auth-card">
        <Image src="/passat-logo.webp" width={140} height={85} alt="Красный Volkswagen Passat B3 в универсале" />
        <LoginForm nextPath={nextPath} />
      </section>
    </div>
  );
}
