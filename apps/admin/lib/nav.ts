import { LayoutDashboard, Scale, SearchCheck, ShieldCheck, Tags, Wrench, type LucideIcon } from 'lucide-react';

interface NavItem {
  href: string;
  label: string;
  icon: LucideIcon;
}

export const NAV_ITEMS: readonly NavItem[] = [
  { href: '/', label: 'Дашборд', icon: LayoutDashboard },
  { href: '/services', label: 'Сервисы', icon: Wrench },
  { href: '/tag-requests', label: 'Специализации и марки', icon: Tags },
  { href: '/synonyms', label: 'Слова для поиска', icon: SearchCheck },
  { href: '/appeals', label: 'Обращения о владении', icon: Scale },
  { href: '/claims', label: 'Заявки на владение', icon: ShieldCheck },
];
