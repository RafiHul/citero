import { registerApiRoute } from '@mastra/core/server';
import type { Context, MiddlewareHandler } from 'hono';
import { bodyLimit } from 'hono/body-limit';
import { InternalErrorCode, jsonError } from '../http/errors';
import { SsrfBlockedError } from '../security/ssrf-guard';
import { AskRequestSchema, CopilotAskService } from '../services/ask';
import { UpstreamAiError } from '../services/embedding';

export async function handleAskRequest(
  c: Context,
  service: CopilotAskService,
): Promise<Response> {
  let rawBody: unknown;
  try {
    rawBody = await c.req.json();
  } catch {
    return jsonError(c, 400, InternalErrorCode.BAD_REQUEST, 'Malformed JSON request body.');
  }

  const parsed = AskRequestSchema.safeParse(rawBody);
  if (!parsed.success) {
    const details: Record<string, string> = {};
    for (const issue of parsed.error.issues) {
      const key = issue.path.join('.') || 'body';
      if (!details[key]) {
        details[key] = issue.message;
      }
    }
    return jsonError(c, 422, InternalErrorCode.VALIDATION_ERROR, 'Input validation failed.', details);
  }

  try {
    const answer = await service.ask(parsed.data, c.req.raw.signal);
    return c.json(answer, 200);
  } catch (err) {
    if (err instanceof SsrfBlockedError) {
      return jsonError(c, 422, InternalErrorCode.SSRF_BLOCKED, err.message);
    }
    if (err instanceof UpstreamAiError) {
      return jsonError(c, 502, InternalErrorCode.UPSTREAM_AI_ERROR, err.message);
    }
    return jsonError(
      c,
      500,
      InternalErrorCode.INTERNAL_ERROR,
      'Unexpected error while generating SOP Copilot response.',
    );
  }
}

export function createInternalAskRoute(
  internalAuth: MiddlewareHandler,
  getService: () => CopilotAskService,
) {
  const jsonBodyLimit = bodyLimit({
    maxSize: 2 * 1024 * 1024,
    onError: (c) =>
      jsonError(c, 413, InternalErrorCode.PAYLOAD_TOO_LARGE, 'JSON payload exceeds 2 MB limit.'),
  });

  return registerApiRoute('/internal/ask', {
    method: 'POST',
    middleware: [internalAuth, jsonBodyLimit],
    handler: async (c) => handleAskRequest(c, getService()),
  });
}
