const DEVELOPMENT_SECRET = "garage-local-development-proxy-secret-change-before-production";

/**
 * Tells the API the address of the browser, for limits on sign-in codes. The API believes it only
 * together with the shared secret. The last entry is the one added by our own reverse proxy (or by
 * Next.js when there is none); the earlier ones can be sent by the visitor.
 */
export function clientAddressHeaders(request: Request): Record<string, string> {
  const address = request.headers.get("x-forwarded-for")?.split(",").at(-1)?.trim();
  if (!address) return {};
  return {
    "x-garage-client-ip": address,
    "x-garage-proxy-secret": process.env.PROXY_SHARED_SECRET || DEVELOPMENT_SECRET,
  };
}
