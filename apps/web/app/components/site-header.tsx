import Image from "next/image";
import Link from "next/link";
import { appConfig } from "@/config/app";
import { currentUser } from "@/lib/auth";
import SiteNav, { CabinetNav } from "./site-nav";

export default async function SiteHeader({ loggedIn }: { loggedIn?: boolean }) {
  const user = loggedIn === false ? null : await currentUser();
  return (
    <header className="sticky top-0 z-[1100] border-b border-line bg-white/90 font-sans text-ink backdrop-blur-md">
      <div className="mx-auto flex min-h-16 w-full max-w-[1376px] items-center justify-between gap-2 px-4 sm:gap-4 sm:px-6 lg:min-h-[72px] lg:px-8">
        <Link className="inline-flex shrink-0 items-center gap-2.5 rounded-lg text-ink no-underline" href="/" aria-label={`${appConfig.domain} — на главную`}>
          <Image className="h-auto w-14 object-contain sm:w-16" src="/passat-sticker.webp" width={64} height={29} priority alt="" />
          <span className="text-xl font-extrabold tracking-[-0.045em] sm:text-[22px]">{appConfig.domain}</span>
        </Link>
        <SiteNav phone={user?.phone ?? null} />
      </div>
      {user && <CabinetNav />}
    </header>
  );
}
