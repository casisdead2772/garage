"use client";

import { useEffect } from "react";

export type CabinetSection = "profile" | "tags" | "offers";
export type ReportDirty = (section: CabinetSection, dirty: boolean) => void;

export function useReportDirty(section: CabinetSection, dirty: boolean, report: ReportDirty) {
  useEffect(() => {
    report(section, dirty);
    return () => report(section, false);
  }, [dirty, report, section]);
}

/** Asks before closing the tab or following a link. The browser Back button inside the app is not covered. */
export function useLeaveWarning(active: boolean) {
  useEffect(() => {
    if (!active) return;

    function onBeforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault();
    }

    function onClick(event: MouseEvent) {
      if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      const link = event.target instanceof Element ? event.target.closest("a[href]") : null;
      if (!(link instanceof HTMLAnchorElement) || (link.target && link.target !== "_self")) return;
      const samePage = link.pathname === window.location.pathname && link.search === window.location.search;
      if (link.origin !== window.location.origin || samePage) return;
      if (!window.confirm("Есть несохранённые изменения. Уйти со страницы без сохранения?")) {
        event.preventDefault();
        event.stopPropagation();
      }
    }

    window.addEventListener("beforeunload", onBeforeUnload);
    // Capture on window runs before the click handler of next/link.
    window.addEventListener("click", onClick, true);
    return () => {
      window.removeEventListener("beforeunload", onBeforeUnload);
      window.removeEventListener("click", onClick, true);
    };
  }, [active]);
}
