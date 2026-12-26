import { registerApiRoute } from '@mastra/core/server';
import type { Context, MiddlewareHandler } from 'hono';
import { bodyLimit } from 'hono/body-limit';
import { z } from 'zod';
import { InternalErrorCode, jsonError } from '../http/errors';
import { UpstreamAiError } from '../services/embedding';

export const MAX_EMBED_TEXT_LENGTH = 16000;

export const EmbedRequestSchema = z.object({
  text: z
    .string()
    .trim()
    .min(1, 'text is required')
    .max(MAX_EMBED_TEXT_LENGTH, `text must not exceed ${MAX_EMBED_TEXT_LENGTH} characters`),
});

export interface TextEmbedder {
  embedText(text: string, signal?: AbortSignal): Promise<number[]>;
}

export async function handleEmbedRequest(c: Context, embedder: TextEmbedder): Promise<Response> {
  let rawBody: unknown;
  try {
    rawBody = await c.req.json();
  } catch {
    return jsonError(c, 400, InternalErrorCode.BAD_REQUEST, 'Malformed JSON request body.');
  }

  const parsed = EmbedRequestSchema.safeParse(rawBody);
  if (!parsed.success) {
    const details: Record<string, string> = {};
    for (const issue of parsed.error.issues) {
      const key = issue.path.join('.') || 'text';
      if (!details[key]) {
        details[key] = issue.message;
      }
    }
    return jsonError(c, 422, InternalErrorCode.VALIDATION_ERROR, 'Input validation failed.', details);
  }

  try {
    const embedding = await embedder.embedText(parsed.data.text, c.req.raw.signal);
    return c.json({ embedding }, 200);
  } catch (err) {
    if (err instanceof UpstreamAiError) {
      return jsonError(c, 502, InternalErrorCode.UPSTREAM_AI_ERROR, err.message);
    }
    return jsonError(
      c,
      500,
      InternalErrorCode.INTERNAL_ERROR,
      'Unexpected error while generating vector embedding.',
    );
  }
}

export function createInternalEmbedRoute(
  internalAuth: MiddlewareHandler,
  getEmbedder: () => TextEmbedder,
) {
  const jsonBodyLimit = bodyLimit({
    maxSize: 1024 * 1024,
    onError: (c) =>
      jsonError(c, 413, InternalErrorCode.PAYLOAD_TOO_LARGE, 'JSON payload exceeds 1 MB limit.'),
  });

  return registerApiRoute('/internal/embed', {
    method: 'POST',
    middleware: [internalAuth, jsonBodyLimit],
    handler: async (c) => handleEmbedRequest(c, getEmbedder()),
  });
}
