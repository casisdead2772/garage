"use client";

import { LogOut } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";

export default function LogoutButton({ block = false }: { block?: boolean }) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const [loading, setLoading] = useState(false);

  async function logout() {
    setLoading(true);
    try {
      const response = await fetch("/api/auth/logout", { method: "POST" });
      if (!response.ok) throw new Error("logout failed");
      queryClient.clear();
      router.replace("/");
      router.refresh();
    } catch {
      toast.error("Не удалось выйти. Попробуйте ещё раз");
    } finally {
      setLoading(false);
    }
  }

  return (
    <Button variant="secondary" size={block ? "md" : "sm"} block={block} onClick={logout} loading={loading}>
      {!loading && <LogOut className="size-4" aria-hidden="true" />}
      Выйти
    </Button>
  );
}
