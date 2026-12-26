import { createHash, timingSafeEqual } from 'node:crypto';
import type { Context, MiddlewareHandler, Next } from 'hono';
import type { NodeEnv } from '../config/env';
import { InternalErrorCode, jsonError } from '../http/errors';

export const INTERNAL_API_KEY_HEADER = 'X-Internal-API-Key';

function sha256Digest(input: string): Buffer {
  return createHash('sha256').update(input, 'utf8').digest();
}

export function verifyInternalApiKey(
  providedKey: string | undefined | null,
  expectedKey: string,
): boolean {
  const cleanExpected = expectedKey.trim();
  const cleanProvided = (providedKey ?? '').trim();

  if (!cleanExpected || !cleanProvided) {
    return false;
  }

  const expectedHash = sha256Digest(cleanExpected);
  const providedHash = sha256Digest(cleanProvided);

  return timingSafeEqual(providedHash, expectedHash);
}

export function createInternalAuthMiddleware(getExpectedKey: () => string): MiddlewareHandler {
  return async (c: Context, next: Next) => {
    let expectedKey: string;
    try {
      expectedKey = getExpectedKey();
    } catch {
      return jsonError(
        c,
        500,
        InternalErrorCode.INTERNAL_ERROR,
        'Internal service authentication is not configured.',
      );
    }

    const providedKey = c.req.header(INTERNAL_API_KEY_HEADER);
    if (!verifyInternalApiKey(providedKey, expectedKey)) {
      return jsonError(
        c,
        401,
        InternalErrorCode.UNAUTHORIZED,
        'Invalid or missing X-Internal-API-Key header.',
      );
    }

    await next();
  };
}

export function createProductionApiSurfaceGuard(
  getEnvMode: () => { nodeEnv: NodeEnv; internalApiKey: string },
): MiddlewareHandler {
  return async (c: Context, next: Next) => {
    const { nodeEnv, internalApiKey } = getEnvMode();
    if (nodeEnv !== 'production') {
      await next();
      return;
    }

    const providedKey = c.req.header(INTERNAL_API_KEY_HEADER);
    if (!verifyInternalApiKey(providedKey, internalApiKey)) {
      return jsonError(c, 404, InternalErrorCode.NOT_FOUND, 'Endpoint not found.');
    }

    await next();
  };
}
