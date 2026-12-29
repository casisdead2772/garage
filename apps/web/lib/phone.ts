import { appConfig } from "@/config/app";

const NATIONAL_DIGITS = appConfig.regional.phoneMask.match(/#/g)?.length || 9;

export function formatPhone(raw: string): string {
  const { phoneMask, phonePrefix } = appConfig.regional;
  const prefixDigits = phonePrefix.replace(/\D/g, "");
  const text = raw.trim();
  let digits = text.replace(/^00/, "").replace(/\D/g, "");
  if (!digits) return "";
  if ((text.startsWith("+") || text.startsWith("00") || digits.length > NATIONAL_DIGITS) && digits.startsWith(prefixDigits)) {
    digits = digits.slice(prefixDigits.length);
  }
  digits = digits.slice(0, NATIONAL_DIGITS);
  if (!digits) return phonePrefix;

  let result = "";
  let position = 0;
  for (const character of phoneMask) {
    if (character === "#") {
      if (position === digits.length) break;
      result += digits.charAt(position);
      position++;
    } else if (position < digits.length) {
      result += character;
    }
  }
  return result;
}

/** Adds the country code to a number typed the local way. The API accepts only the international format. */
export function fullPhone(raw: string): string {
  const phone = raw.trim().replace(/[ \-().]/g, "").replace(/^00/, "+");
  return new RegExp(`^\\d{${NATIONAL_DIGITS}}$`).test(phone) ? `${appConfig.regional.phonePrefix}${phone}` : phone;
}

/** Same rule as the API: E.164. */
export function isValidPhone(raw: string): boolean {
  return /^\+[1-9]\d{7,14}$/.test(fullPhone(raw));
}
