// Thin fetch wrapper for the auth-api at api.bearlyawake.io. Used only
// from Server Actions, so apiBaseUrl is read server-side via lib/env.ts
// (which fails the build if the env var is missing). Non-2xx responses
// surface as ApiError with the API Gateway / Lambda error code + message
// intact.

import { apiBaseUrl } from './env';

export class ApiError extends Error {
  // Constructor parameter order mirrors the Go apiError struct
  // (code, message, status) so the contract reads the same on both sides.
  constructor(
    public readonly code: string,
    message: string,
    public readonly status: number,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

interface ApiErrorBody {
  error?: { code?: unknown; message?: unknown };
}

export const apiPost = async <TResponse, TRequest = unknown>(
  path: string,
  body: TRequest,
): Promise<TResponse> => {
  // cache: 'no-store' keeps Server Actions from accidentally serving a
  // stale auth response across users via Next.js's data cache.
  const response = await fetch(`${apiBaseUrl}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
    cache: 'no-store',
  });

  const data = (await response.json().catch(() => ({}))) as ApiErrorBody & Record<string, unknown>;

  if (!response.ok) {
    const code = typeof data.error?.code === 'string' ? data.error.code : 'UNKNOWN';
    const message =
      typeof data.error?.message === 'string' ? data.error.message : 'Request failed.';
    throw new ApiError(code, message, response.status);
  }

  return data as unknown as TResponse;
};
