import { redirect } from "next/navigation";

/** The former claim form; connecting a service now has one entry. */
export default async function ClaimPage({ params }: PageProps<"/services/[id]/claim">) {
  const { id } = await params;
  redirect(`/cabinet/connect?point=${encodeURIComponent(id)}`);
}
