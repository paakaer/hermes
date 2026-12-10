/**
 * Family allowlist. Only these Google accounts can sign in.
 * Set HERMES_ALLOWED_EMAILS to a comma-separated list, e.g. "dad@gmail.com, me@gmail.com".
 * An empty or missing list lets nobody in.
 */
export function parseAllowlist(raw: string | undefined): Set<string> {
  return new Set(
    (raw ?? "")
      .split(/[,\s;]+/)
      .map((e) => e.trim().toLowerCase())
      .filter(Boolean),
  );
}

export function isAllowedEmail(email: string | null | undefined, raw = process.env.HERMES_ALLOWED_EMAILS): boolean {
  if (!email) return false;
  return parseAllowlist(raw).has(email.trim().toLowerCase());
}

/**
 * The test-only sign-in (email, no password) for local development and cloud
 * sessions without Google credentials. It never turns on in production builds.
 */
export function devLoginEnabled(env: Record<string, string | undefined> = process.env): boolean {
  return env.HERMES_DEV_LOGIN === "1" && env.NODE_ENV !== "production";
}
