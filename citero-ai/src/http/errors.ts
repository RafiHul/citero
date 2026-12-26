import type { Context } from 'hono';
import type { ContentfulStatusCode } from 'hono/utils/http-status';

export enum InternalErrorCode {
  BAD_REQUEST = 'BAD_REQUEST',
  UNAUTHORIZED = 'UNAUTHORIZED',
  NOT_FOUND = 'NOT_FOUND',
  PAYLOAD_TOO_LARGE = 'PAYLOAD_TOO_LARGE',
  VALIDATION_ERROR = 'VALIDATION_ERROR',
  UNPROCESSABLE_DOCUMENT = 'UNPROCESSABLE_DOCUMENT',
  SSRF_BLOCKED = 'SSRF_BLOCKED',
  UPSTREAM_AI_ERROR = 'UPSTREAM_AI_ERROR',
  INTERNAL_ERROR = 'INTERNAL_ERROR',
}

export interface InternalErrorEnvelope {
  error: {
    code: InternalErrorCode;
    message: string;
    details: Record<string, unknown>;
  };
}

export function buildErrorEnvelope(
  code: InternalErrorCode,
  message: string,
  details: Record<string, unknown> = {},
): InternalErrorEnvelope {
  return {
    error: {
      code,
      message,
      details,
    },
  };
}

export function jsonError(
  c: Context,
  status: ContentfulStatusCode,
  code: InternalErrorCode,
  message: string,
  details: Record<string, unknown> = {},
): Response {
  return c.json(buildErrorEnvelope(code, message, details), status);
}
