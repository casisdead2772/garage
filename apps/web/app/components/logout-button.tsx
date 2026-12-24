"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import UiIcon from "./ui-icon";

export default function LogoutButton() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);

  async function logout() {
    setLoading(true);
    try {
      await fetch("/api/auth/logout", { method: "POST" });
      router.replace("/");
      router.refresh();
    } finally {
      setLoading(false);
    }
  }

  return (
    <button
      className="ml-1 inline-flex min-h-11 shrink-0 items-center justify-center gap-2 rounded-xl border border-line bg-white px-4 py-2 text-sm font-bold text-ink transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:bg-canvas disabled:text-muted"
      type="button"
      onClick={logout}
      disabled={loading}
      aria-busy={loading}
    >
      <UiIcon name="logout" size={17} />
      {loading ? "Выход…" : "Выйти"}
    </button>
  );
}
