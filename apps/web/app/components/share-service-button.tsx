"use client";

import { useState } from "react";

type ShareStatus = "idle" | "sharing" | "shared" | "copied" | "error";

async function copyCurrentUrl(url: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(url);
    return;
  }

  const textarea = document.createElement("textarea");
  textarea.value = url;
  textarea.readOnly = true;
  textarea.className = "fixed -left-[9999px] top-0";
  document.body.appendChild(textarea);
  textarea.select();
  try {
    if (!document.execCommand("copy")) throw new Error("Copy command failed");
  } finally {
    textarea.remove();
  }
}

export default function ShareServiceButton({ serviceName }: { serviceName: string }) {
  const [status, setStatus] = useState<ShareStatus>("idle");

  const copyLink = async (url: string) => {
    try {
      await copyCurrentUrl(url);
      setStatus("copied");
    } catch {
      setStatus("error");
    }
  };

  const share = async () => {
    const url = window.location.href;
    setStatus("sharing");

    if (navigator.share) {
      try {
        await navigator.share({ title: serviceName, url });
        setStatus("shared");
        return;
      } catch (reason: unknown) {
        if (reason instanceof DOMException && reason.name === "AbortError") {
          setStatus("idle");
          return;
        }
      }
    }

    await copyLink(url);
  };

  const message = status === "shared"
    ? "Ссылка отправлена."
    : status === "copied"
      ? "Ссылка скопирована."
      : status === "error"
        ? "Не удалось скопировать ссылку. Скопируйте адрес из строки браузера."
        : null;

  return (
    <div className="flex min-w-0 max-w-64 flex-col items-start gap-2">
      <button
        type="button"
        className="inline-flex h-11 min-h-11 w-11 min-w-11 items-center justify-center rounded-full border border-line bg-white text-muted shadow-sm transition hover:border-brand/30 hover:bg-brand-soft hover:text-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:opacity-70"
        aria-label={status === "sharing" ? `Открываем меню отправки ссылки на «${serviceName}»` : `Поделиться сервисом «${serviceName}»`}
        aria-busy={status === "sharing"}
        title="Поделиться"
        disabled={status === "sharing"}
        onClick={share}
      >
        <svg className="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <circle cx="18" cy="5" r="3" />
          <circle cx="6" cy="12" r="3" />
          <circle cx="18" cy="19" r="3" />
          <path d="m8.6 10.5 6.8-4M8.6 13.5l6.8 4" />
        </svg>
      </button>
      {message && (
        <p className="text-xs leading-5 text-muted" role={status === "error" ? "alert" : "status"}>
          {message}
        </p>
      )}
    </div>
  );
}
