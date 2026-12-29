/** Returns a same-origin path from ?next=, or the fallback. Backslashes and control characters are resolved by URL first. */
export function safeNextPath(value: string | string[] | undefined, fallback: string): string {
  const requested = Array.isArray(value) ? value[0] : value;
  if (!requested?.startsWith("/")) return fallback;
  try {
    const base = "http://internal.invalid";
    const url = new URL(requested, base);
    const path = `${url.pathname}${url.search}${url.hash}`;
    return url.origin === base && !path.startsWith("//") ? path : fallback;
  } catch {
    return fallback;
  }
}
