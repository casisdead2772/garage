export interface NavItem {
  href: string;
  label: string;
  description: string;
}

export const NAV_ITEMS: readonly NavItem[] = [
  {
    href: '/',
    label: 'Дашборд',
    description: 'Сводка каталога и состояние системы',
  },
  {
    href: '/services',
    label: 'Сервисы',
    description: 'Поиск и редактирование карточек каталога',
  },
  {
    href: '/tag-requests',
    label: 'Специализации и марки',
    description: 'Модерация подтверждений специализаций и марок сервисов',
  },
  {
    href: '/claims',
    label: 'Заявки на владение',
    description: 'Проверка права управления карточками',
  },
] as const;
