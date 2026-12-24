import { appConfig } from "@/config/app";

const rules = new Intl.PluralRules(appConfig.regional.locale);
const numbers = new Intl.NumberFormat(appConfig.regional.locale);

/** "1 сервис", "2 сервиса", "5 сервисов". */
export function servicesCount(count: number): string {
  const rule = rules.select(count);
  return `${numbers.format(count)} ${rule === "one" ? "сервис" : rule === "few" ? "сервиса" : "сервисов"}`;
}
