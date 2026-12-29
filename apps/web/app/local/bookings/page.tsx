import { redirect } from "next/navigation";

/** The former address of both pages; old links keep working. */
export default async function LocalBookingsPage({ searchParams }: PageProps<"/local/bookings">) {
  const { point_id: pointId } = await searchParams;
  redirect(typeof pointId === "string" && pointId ? `/cabinet/bookings?point_id=${encodeURIComponent(pointId)}` : "/bookings");
}
