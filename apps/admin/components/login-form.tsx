'use client';

import { useRouter } from 'next/navigation';
import { appConfig } from '@/config/app';
import { useState } from 'react';

async function errorMessage(response: Response, fallback: string) {
  const body = await response.json().catch(() => null) as { error?: { message?: string } } | null;
  return body?.error?.message || fallback;
}

export function LoginForm({ nextPath }: { nextPath: string }) {
  const router = useRouter();
  const [phone, setPhone] = useState<string>(appConfig.regional.phonePrefix);
  const [challengeId, setChallengeId] = useState('');
  const [testCode, setTestCode] = useState('');
  const [code, setCode] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  async function requestCode(event: React.FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError('');
    try {
      const response = await fetch('/api/auth/otp/request', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ phone }),
      });
      if (!response.ok) throw new Error(await errorMessage(response, 'Не удалось запросить код'));
      const body = await response.json() as { challenge_id: string; test_code?: string };
      setChallengeId(body.challenge_id);
      setTestCode(body.test_code ?? '');
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось запросить код');
    } finally {
      setLoading(false);
    }
  }

  async function verifyCode(event: React.FormEvent) {
    event.preventDefault();
    setLoading(true);
    setError('');
    try {
      const response = await fetch('/api/auth/otp/verify', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ challenge_id: challengeId, code }),
      });
      if (!response.ok) throw new Error(await errorMessage(response, 'Код не подошёл или истёк'));
      router.replace(nextPath);
      router.refresh();
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : 'Не удалось войти');
      setLoading(false);
    }
  }

  if (challengeId) {
    return (
      <form className="auth-form" onSubmit={verifyCode}>
        <div><h2>Введите код</h2><p>Запрос для номера {phone} принят. Код действует 10 минут.</p></div>
        {testCode && <p className="test-code">Код для локальной разработки: <strong>{testCode}</strong></p>}
        <label className="form-field">
          <span>Шесть цифр</span>
          <input value={code} onChange={(event) => setCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
            inputMode="numeric" autoComplete="one-time-code" placeholder="123456" required autoFocus />
        </label>
        {error && <p className="form-error" role="alert">{error}</p>}
        <button className="button button--wide" type="submit" disabled={loading || code.length !== 6}>
          {loading ? 'Проверяем…' : 'Войти'}
        </button>
        <button className="form-link" type="button" onClick={() => { setChallengeId(''); setCode(''); setError(''); }}>Изменить номер</button>
      </form>
    );
  }

  return (
    <form className="auth-form" onSubmit={requestCode}>
      <div><h2>Вход администратора</h2><p>Роль admin проверяется backend при каждом запросе.</p></div>
      <label className="form-field">
        <span>Номер в международном формате</span>
        <input type="tel" value={phone} onChange={(event) => setPhone(event.target.value)}
          autoComplete="tel" placeholder={appConfig.regional.phoneExample} required />
      </label>
      {error && <p className="form-error" role="alert">{error}</p>}
      <button className="button button--wide" type="submit" disabled={loading}>{loading ? 'Запрашиваем…' : 'Получить код'}</button>
    </form>
  );
}
