import type { Metadata } from 'next';
import Link from 'next/link';
import { ServicePointCreateForm } from '@/components/service-point-create-form';

export const metadata: Metadata = {
  title: 'Новая карточка сервиса',
};

export default function NewServicePage() {
  return (
    <>
      <nav className="breadcrumbs" aria-label="Хлебные крошки">
        <Link href="/services">Сервисы</Link>
        <span aria-hidden="true">/</span>
        <span>Новая карточка</span>
      </nav>
      <div className="page-heading">
        <div>
          <p className="eyebrow">Ручное пополнение каталога</p>
          <h1 className="page-title">Новая карточка сервиса</h1>
          <p className="page-lead">Укажите фактический адрес и координаты точки обслуживания.</p>
        </div>
      </div>
      <ServicePointCreateForm />
    </>
  );
}
