import { notFound } from 'next/navigation';
import type { ReactNode } from 'react';

const UUID = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

/** Sits above loading.tsx: once the skeleton is streamed, the response status can no longer become 404. */
export default async function ServiceLayout({ params, children }: { params: Promise<{ id: string }>; children: ReactNode }) {
  const { id } = await params;
  if (!UUID.test(id)) notFound();
  return children;
}
