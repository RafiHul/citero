import { Hono } from 'hono';
import { describe, expect, it } from 'vitest';
import {
  FIXED_EMBEDDING_DIMENSIONS,
  FIXED_EMBEDDING_MODEL,
  loadEnvConfig,
} from '../config/env';
import { InternalErrorCode } from '../http/errors';
import {
  createInternalAuthMiddleware,
  INTERNAL_API_KEY_HEADER,
  verifyInternalApiKey,
} from '../security/internal-auth';

describe('Step 1 — Environment Config & Internal Auth Guard', () => {
  const validDevEnv: NodeJS.ProcessEnv = {
    NODE_ENV: 'development',
    PORT: '4111',
    INTERNAL_API_KEY: 'dev-internal-api-key',
    EMBEDDING_BASE_URL: 'https://openrouter.ai/api/v1/',
    EMBEDDING_API_KEY: 'sk-or-dev-key',
    ALLOW_PRIVATE_LLM_URLS: 'false',
    MAX_UPLOAD_MB: '20',
  };

  it('loads valid configuration and locks fixed embedding model & dimensions', () => {
    const cfg = loadEnvConfig(validDevEnv);
    expect(cfg.port).toBe(4111);
    expect(cfg.embeddingBaseUrl).toBe('https://openrouter.ai/api/v1');
    expect(cfg.embeddingModel).toBe(FIXED_EMBEDDING_MODEL);
    expect(cfg.embeddingDimensions).toBe(FIXED_EMBEDDING_DIMENSIONS);
    expect(cfg.maxUploadBytes).toBe(20 * 1024 * 1024);
  });

  it('rejects missing or placeholder secrets in production', () => {
    expect(() =>
      loadEnvConfig({
        ...validDevEnv,
        INTERNAL_API_KEY: '',
      }),
    ).toThrow(/INTERNAL_API_KEY is required/);

    expect(() =>
      loadEnvConfig({
        ...validDevEnv,
        NODE_ENV: 'production',
        INTERNAL_API_KEY: 'change-me-internal-api-key-that-is-long',
        EMBEDDING_API_KEY: 'sk-live-real-embedding-key-123456',
      }),
    ).toThrow(/INTERNAL_API_KEY/);

    expect(() =>
      loadEnvConfig({
        ...validDevEnv,
        NODE_ENV: 'production',
        INTERNAL_API_KEY: '9f8e7d6c5b4a3210fedcba9876543210',
        EMBEDDING_API_KEY: 'sk-live-real-embedding-key-123456',
        ALLOW_PRIVATE_LLM_URLS: 'true',
      }),
    ).toThrow(/ALLOW_PRIVATE_LLM_URLS/);

    const prodCfg = loadEnvConfig({
      ...validDevEnv,
      NODE_ENV: 'production',
      INTERNAL_API_KEY: '9f8e7d6c5b4a3210fedcba9876543210',
      EMBEDDING_API_KEY: 'sk-live-real-embedding-key-123456',
      ALLOW_PRIVATE_LLM_URLS: 'false',
    });
    expect(prodCfg.nodeEnv).toBe('production');
  });

  it('verifies X-Internal-API-Key in constant time and rejects invalid keys', () => {
    const secret = '9f8e7d6c5b4a3210fedcba9876543210';
    expect(verifyInternalApiKey(secret, secret)).toBe(true);
    expect(verifyInternalApiKey(` ${secret} `, secret)).toBe(true);
    expect(verifyInternalApiKey('wrong-key', secret)).toBe(false);
    expect(verifyInternalApiKey('', secret)).toBe(false);
    expect(verifyInternalApiKey(undefined, secret)).toBe(false);
    expect(verifyInternalApiKey(secret, '')).toBe(false);
  });

  it('protects /internal/* routes via Hono middleware while keeping /health public', async () => {
    const secret = 'shared-secret-with-citero-api';
    const app = new Hono();

    app.get('/health', (c) =>
      c.json({
        status: 'ok',
        service: 'citero-ai',
        embedding_model: FIXED_EMBEDDING_MODEL,
        embedding_dimensions: FIXED_EMBEDDING_DIMENSIONS,
      }),
    );

    app.use('/internal/*', createInternalAuthMiddleware(() => secret));
    app.get('/internal/health', (c) => c.json({ status: 'ok', authenticated: true }));

    const healthRes = await app.request('/health');
    expect(healthRes.status).toBe(200);
    expect(await healthRes.json()).toEqual({
      status: 'ok',
      service: 'citero-ai',
      embedding_model: 'openai/text-embedding-3-small',
      embedding_dimensions: 1536,
    });

    const missingKeyRes = await app.request('/internal/health');
    expect(missingKeyRes.status).toBe(401);
    const missingBody = (await missingKeyRes.json()) as { error: { code: InternalErrorCode } };
    expect(missingBody.error.code).toBe(InternalErrorCode.UNAUTHORIZED);

    const wrongKeyRes = await app.request('/internal/health', {
      headers: { [INTERNAL_API_KEY_HEADER]: 'invalid-secret' },
    });
    expect(wrongKeyRes.status).toBe(401);

    const validKeyRes = await app.request('/internal/health', {
      headers: { [INTERNAL_API_KEY_HEADER]: secret },
    });
    expect(validKeyRes.status).toBe(200);
    expect(await validKeyRes.json()).toEqual({ status: 'ok', authenticated: true });
  });
});
