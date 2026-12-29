export type TestLogin = { phone: string; code: string };

/** Set only by compose.override.yaml for local development, so production never shows it. */
export function testLogin(): TestLogin | null {
  const phone = process.env.DEV_LOGIN_PHONE;
  const code = process.env.DEV_LOGIN_CODE;
  return phone && code ? { phone, code } : null;
}
