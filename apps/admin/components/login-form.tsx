'use client';

import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { Alert } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Field, Input, PhoneInput } from '@/components/ui/field';
import { appConfig } from '@/config/app';
import { apiRequest, errorText } from '@/lib/api-client';
import type { TestLogin } from '@/lib/test-login';

export function LoginForm({ nextPath, test }: { nextPath: string; test: TestLogin | null }) {
  const router = useRouter();
  const [phone, setPhone] = useState<string>(test?.phone ?? appConfig.regional.phonePrefix);
  const [challengeId, setChallengeId] = useState('');
  const [testCode, setTestCode] = useState('');
  const [code, setCode] = useState(test?.code ?? '');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  async function requestCode(event: React.FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError('');
    try {
      const body = await apiRequest<{ challenge_id: string; test_code?: string }>('/api/auth/otp/request', {
        method: 'POST',
        body: { phone },
        messages: { 400: `Введите номер в международном формате, например ${appConfig.regional.phoneExample}` },
      });
      setChallengeId(body.challenge_id);
      setTestCode(body.test_code ?? '');
    } catch (reason) {
      setError(errorText(reason));
    } finally {
      setLoading(false);
    }
  }

  async function verifyCode(event: React.FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError('');
    try {
      await apiRequest('/api/auth/otp/verify', {
        method: 'POST',
        body: { challenge_id: challengeId, code },
        messages: { 400: 'Код не подошёл или истёк', 403: 'Этот аккаунт заблокирован' },
      });
      router.replace(nextPath);
      router.refresh();
    } catch (reason) {
      setError(errorText(reason));
      setLoading(false);
    }
  }

  if (challengeId) {
    return (
      <form key="code" className="grid gap-5" onSubmit={verifyCode}>
        <p className="text-sm leading-6 text-muted">Код для номера {phone} действует 10 минут.</p>
        {testCode && <Alert tone="info">Код для локальной разработки: <strong>{testCode}</strong></Alert>}
        <Field label="Код из шести цифр">
          <Input value={code} onChange={(event) => setCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
            className="text-center text-xl font-semibold tracking-[0.35em] sm:text-xl" inputMode="numeric" autoComplete="one-time-code" required autoFocus />
        </Field>
        {error && <Alert>{error}</Alert>}
        <Button type="submit" block loading={loading} disabled={code.length !== 6}>Войти</Button>
        <Button variant="ghost" disabled={loading} onClick={() => { setChallengeId(''); setCode(''); setError(''); }}>Изменить номер</Button>
      </form>
    );
  }

  return (
    <form key="phone" className="grid gap-5" onSubmit={requestCode}>
      <Field label="Номер телефона" hint={`С кодом страны, например ${appConfig.regional.phoneExample}`}>
        <PhoneInput value={phone} onChange={(event) => setPhone(event.target.value)} autoComplete="tel" required />
      </Field>
      {error && <Alert>{error}</Alert>}
      <Button type="submit" block loading={loading}>Получить код</Button>
    </form>
  );
}
