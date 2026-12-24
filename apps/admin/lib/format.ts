import { appConfig } from '@/config/app';

const { locale, timeZone, timeZoneLabel } = appConfig.regional;

const dateTime = new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone });
const time = new Intl.DateTimeFormat(locale, { timeStyle: 'medium', timeZone });

export function formatDateTime(value: string): string {
  return `${dateTime.format(new Date(value))} (${timeZoneLabel})`;
}

export function formatTime(value: Date): string {
  return `${time.format(value)} (${timeZoneLabel})`;
}
