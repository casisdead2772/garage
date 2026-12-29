import type { Metadata } from 'next';
import { AccessNotice } from '@/components/access-notice';
import { Breadcrumbs } from '@/components/breadcrumbs';
import { PageHeader } from '@/components/page-header';
import { ServicePointCreateForm } from '@/components/service-point/service-point-create-form';
import { adminAccess } from '@/lib/auth';

export const metadata: Metadata = {
  title: 'Новая карточка сервиса',
};

export default async function NewServicePage() {
  const access = await adminAccess();

  return (
    <>
      <Breadcrumbs current="Новая карточка" />
      <PageHeader title="Новая карточка сервиса" />
      {access.status === 'admin' ? <ServicePointCreateForm /> : <AccessNotice access={access} nextPath="/services/new" />}
    </>
  );
}
