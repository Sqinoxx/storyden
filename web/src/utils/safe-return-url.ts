const FALLBACK = "/";
const SSR_ORIGIN = "http://localhost.invalid";

export function safeReturnURL(value: string | null | undefined): string {
  if (typeof value !== "string" || !value.startsWith("/")) {
    return FALLBACK;
  }

  if (value.startsWith("//") || value.startsWith("/\\")) {
    return FALLBACK;
  }

  const origin =
    typeof window === "undefined" ? SSR_ORIGIN : window.location.origin;

  try {
    const url = new URL(value, origin);
    if (url.origin !== origin) {
      return FALLBACK;
    }

    return url.pathname + url.search + url.hash;
  } catch {
    return FALLBACK;
  }
}
