// Required env vars are read here so the Next.js build fails fast at
// module load if anything's missing — instead of a stale build going to
// production and throwing on the first request that hits the auth path.
//
// Mirrors apps/about/lib/env.ts (same requiredEnv pattern). API_BASE_URL
// is server-only (no NEXT_PUBLIC_ prefix) because the browser never calls
// the auth API directly — Server Actions proxy everything.

const requiredEnv = (name: string, value: string | undefined): string => {
  if (!value) {
    throw new Error(`Missing required environment variable: ${name}`);
  }
  return value;
};

export const apiBaseUrl = requiredEnv('API_BASE_URL', process.env.API_BASE_URL);
