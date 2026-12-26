import { registerApiRoute } from '@mastra/core/server';
import type { MiddlewareHandler } from 'hono';
import { FIXED_EMBEDDING_DIMENSIONS, FIXED_EMBEDDING_MODEL } from '../config/env';

export function createHealthRoute() {
  return registerApiRoute('/health', {
    method: 'GET',
    requiresAuth: false,
    handler: async (c) => {
      return c.json({
        status: 'ok',
        service: 'citero-ai',
        embedding_model: FIXED_EMBEDDING_MODEL,
        embedding_dimensions: FIXED_EMBEDDING_DIMENSIONS,
      });
    },
  });
}

export function createInternalHealthRoute(internalAuth: MiddlewareHandler) {
  return registerApiRoute('/internal/health', {
    method: 'GET',
    middleware: [internalAuth],
    handler: async (c) => {
      return c.json({
        status: 'ok',
        authenticated: true,
      });
    },
  });
}
