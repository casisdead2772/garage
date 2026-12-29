import { appConfig } from "@/config/app";

const NATIONAL_NUMBER = /^\d{9}$/;

/** Adds the country code to a number typed the local way. The API accepts only the international format. */
export function fullPhone(raw: string): string {
  const phone = raw.trim().replace(/[ \-().]/g, "").replace(/^00/, "+");
  return NATIONAL_NUMBER.test(phone) ? `${appConfig.regional.phonePrefix}${phone}` : phone;
}

/** Same rule as the API: E.164. */
export function isValidPhone(raw: string): boolean {
  return /^\+[1-9]\d{7,14}$/.test(fullPhone(raw));
}
