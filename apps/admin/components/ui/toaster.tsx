"use client";

import { useSyncExternalStore } from "react";
import { Toaster as Sonner } from "sonner";

const PHONE = "(max-width: 639px)";

function subscribe(onChange: () => void) {
  const query = window.matchMedia(PHONE);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

/** On phones messages appear at the top: dialogs are bottom sheets there, with their buttons at the lower edge. */
export function Toaster() {
  const phone = useSyncExternalStore(subscribe, () => window.matchMedia(PHONE).matches, () => false);
  return <Sonner position={phone ? "top-center" : "bottom-right"} richColors closeButton containerAriaLabel="Уведомления" toastOptions={{ closeButtonAriaLabel: "Закрыть", style: { fontFamily: "var(--font-sans)", borderRadius: "14px" }, actionButtonStyle: { height: "44px", padding: "0 16px", borderRadius: "12px", fontSize: "14px", background: "var(--color-brand-deep)", color: "#fff" } }} />;
}
