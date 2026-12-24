import ServiceCatalog from "./components/service-catalog";
import SiteFooter from "./components/site-footer";
import SiteHeader from "./components/site-header";
import { currentUser } from "../lib/auth";

export default async function Home() {
  const user = await currentUser();

  return (
    <>
      <SiteHeader loggedIn={Boolean(user)} />
      <main id="main" className="min-h-screen bg-canvas font-sans text-ink">
        <div className="mx-auto w-full max-w-[1376px] px-4 sm:px-6 lg:px-8">
          <ServiceCatalog />
        </div>
      </main>
      <SiteFooter loggedIn={Boolean(user)} />
    </>
  );
}
