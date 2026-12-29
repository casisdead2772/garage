import type { Metadata, Viewport } from "next";
import { appConfig } from "@/config/app";
import { Onest } from "next/font/google";
import { Providers } from "@/components/providers";
import { Toaster } from "@/components/ui/toaster";
import "./globals.css";

const onest = Onest({
  subsets: ["latin", "cyrillic"],
  variable: "--font-onest",
  display: "swap",
});

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
};

export const metadata: Metadata = {
  title: {
    default: `${appConfig.domain} — поиск автосервисов в городе`,
    template: `%s — ${appConfig.domain}`,
  },
  description:
    `${appConfig.domain} — платформа поиска автосервисов, шиномонтажей, моек и детейлинга в городе с онлайн-записью.`,
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang={appConfig.regional.language} className={`${onest.variable}`}>
      <body className="flex min-h-screen flex-col overflow-x-clip [&>main]:min-w-0 [&>main]:flex-1 bg-canvas font-sans text-ink antialiased">
        <a
          className="fixed left-4 top-0 z-[2000] -translate-y-20 rounded-b-xl bg-brand px-4 py-3 text-sm font-semibold text-white transition-transform focus:translate-y-0"
          href="#main"
        >
          Перейти к содержимому
        </a>
        <Providers>{children}</Providers>
        <Toaster />
      </body>
    </html>
  );
}
