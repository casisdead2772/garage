'use client';

import { usePathname } from 'next/navigation';
import { useCallback, useEffect, useState } from 'react';
import { NAV_ITEMS } from '@/lib/nav';

/**
 * Единственный интерактивный элемент каркаса: мобильное меню.
 * На десктопе выводит боковую навигацию, на мобильных — выезжающую панель.
 */
export function SidebarNav() {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);

  const close = useCallback(() => setOpen(false), []);

  useEffect(() => {
    if (!open) return;

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') close();
    };

    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [open, close]);

  return (
    <>
      <button
        type="button"
        className="menu-toggle"
        aria-expanded={open}
        aria-controls="sidebar-navigation"
        onClick={() => setOpen((value) => !value)}
      >
        <span className="menu-toggle-icon" aria-hidden="true">
          ☰
        </span>
        Меню
      </button>

      {open ? (
        <button
          type="button"
          className="sidebar-overlay"
          aria-label="Закрыть меню"
          onClick={close}
        />
      ) : null}

      <nav
        id="sidebar-navigation"
        className={open ? 'sidebar is-open' : 'sidebar'}
        aria-label="Основная навигация"
      >
        <ul className="sidebar-list">
          {NAV_ITEMS.map((item) => {
            const isActive =
              item.href === '/' ? pathname === '/' : pathname.startsWith(item.href);

            return (
              <li key={item.href}>
                <a
                  href={item.href}
                  aria-current={isActive ? 'page' : undefined}
                  className={isActive ? 'sidebar-link is-active' : 'sidebar-link'}
                  onClick={close}
                >
                  {item.label}
                </a>
              </li>
            );
          })}
        </ul>
      </nav>
    </>
  );
}
