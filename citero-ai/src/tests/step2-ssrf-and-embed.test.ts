import { Hono } from 'hono';
import { describe, expect, it } from 'vitest';
import { FIXED_EMBEDDING_DIMENSIONS } from '../config/env';
import { InternalErrorCode } from '../http/errors';
import { handleEmbedRequest } from '../routes/embed';
import {
  createInternalAuthMiddleware,
  INTERNAL_API_KEY_HEADER,
} from '../security/internal-auth';
import {
  assertSafeOutboundUrl,
  createSafeOutboundFetch,
  SsrfBlockedError,
  type OutboundUrlPolicy,
} from '../security/ssrf-guard';
import {
  MAX_EMBEDDING_BATCH_SIZE,
  PlatformEmbeddingService,
  resolveProviderEmbeddingModelId,
} from '../services/embedding';

function makeVector(seed: number, dims: number = FIXED_EMBEDDING_DIMENSIONS): number[] {
  const vec = new Array<number>(dims).fill(0);
  vec[0] = seed;
  return vec;
}

describe('Step 2 — Outbound SSRF Egress Guard & Fixed Platform Embedding Service', () => {
  const mockDns: Record<string, string[]> = {
    'openrouter.ai': ['104.18.2.1'],
    'api.openai.com': ['104.18.6.192'],
    'rebind-metadata.evil.test': ['169.254.169.254'],
    'rebind-corp.evil.test': ['10.20.30.40'],
    'rebind-ipv6.evil.test': ['fd00::1234'],
  };

  const strictPolicy: OutboundUrlPolicy = {
    requireHttps: true,
    allowPrivateHosts: false,
    lookupHost: async (host) => {
      const ips = mockDns[host];
      if (!ips) {
        throw new Error('NXDOMAIN');
      }
      return ips;
    },
  };

  it('blocks loopback, RFC1918, CGNAT, cloud metadata, IPv6 ULA/mapped, credentials, and DNS rebinding', async () => {
    const blockedUrls = [
      'http://openrouter.ai/api/v1',
      'ftp://openrouter.ai/api/v1',
      'https://user:secret@openrouter.ai/api/v1',
      'https://localhost:11434/v1',
      'https://ollama.local/v1',
      'https://service.internal/v1',
      'https://metadata.google.internal/computeMetadata/v1',
      'https://127.0.0.1:8080/v1',
      'https://0.0.0.0/v1',
      'https://10.0.0.8/v1',
      'https://172.16.10.2/v1',
      'https://192.168.1.50/v1',
      'https://100.64.1.1/v1',
      'https://169.254.169.254/latest/meta-data',
      'https://[::1]:8080/v1',
      'https://[::ffff:127.0.0.1]/v1',
      'https://[::ffff:169.254.169.254]/v1',
      'https://[fe80::1]/v1',
      'https://[fd12:3456:789a::1]/v1',
      'https://rebind-metadata.evil.test/v1',
      'https://rebind-corp.evil.test/v1',
      'https://rebind-ipv6.evil.test/v1',
    ];

    for (const badUrl of blockedUrls) {
      await expect(assertSafeOutboundUrl(badUrl, strictPolicy)).rejects.toBeInstanceOf(
        SsrfBlockedError,
      );
    }

    const allowed = await assertSafeOutboundUrl(
      'https://openrouter.ai/api/v1/chat/completions',
      strictPolicy,
    );
    expect(allowed.hostname).toBe('openrouter.ai');
  });

  it('enforces redirect: "error" on safe outbound fetch wrapper', async () => {
    let capturedInit: RequestInit | undefined;
    const fakeFetch: typeof fetch = async (_input, init) => {
      capturedInit = init;
      return new Response('{}', { status: 200 });
    };

    const safeFetch = createSafeOutboundFetch(strictPolicy, fakeFetch);
    await safeFetch('https://api.openai.com/v1/embeddings', {
      method: 'POST',
      redirect: 'follow',
    });
    expect(capturedInit?.redirect).toBe('error');

    await expect(safeFetch('https://169.254.169.254/latest/meta-data')).rejects.toBeInstanceOf(
      SsrfBlockedError,
    );
  });

  it('normalizes model ID for api.openai.com vs OpenAI-compatible gateways', () => {
    expect(resolveProviderEmbeddingModelId('https://openrouter.ai/api/v1')).toBe(
      'openai/text-embedding-3-small',
    );
    expect(resolveProviderEmbeddingModelId('https://api.openai.com/v1')).toBe(
      'text-embedding-3-small',
    );
  });

  it('batches >50 texts, preserves index ordering, and retries transient 429/503 responses', async () => {
    const batchSizes: number[] = [];
    let attemptCount = 0;

    const fakeFetch: typeof fetch = async (_input, init) => {
      attemptCount += 1;
      const body = JSON.parse(String(init?.body)) as { model: string; input: string[] };
      expect(body.model).toBe('openai/text-embedding-3-small');

      if (attemptCount === 1) {
        return new Response(JSON.stringify({ error: { message: 'rate limited' } }), {
          status: 429,
        });
      }

      batchSizes.push(body.input.length);
      const reversedData = body.input
        .map((txt, idx) => ({
          index: idx,
          embedding: makeVector(Number(txt.replace('chunk-', ''))),
        }))
        .reverse();

      return new Response(JSON.stringify({ data: reversedData }), { status: 200 });
    };

    const svc = new PlatformEmbeddingService({
      baseUrl: 'https://openrouter.ai/api/v1',
      apiKey: 'sk-or-test',
      fetchFn: fakeFetch,
      retryBaseDelayMs: 1,
    });

    const inputs = Array.from({ length: 65 }, (_, i) => `chunk-${i}`);
    const vectors = await svc.embedBatch(inputs);

    expect(batchSizes).toEqual([MAX_EMBEDDING_BATCH_SIZE, 15]);
    expect(attemptCount).toBe(3);
    expect(vectors).toHaveLength(65);
    expect(vectors[0][0]).toBe(0);
    expect(vectors[49][0]).toBe(49);
    expect(vectors[64][0]).toBe(64);
  });

  it('serves POST /internal/embed with 1536 floats and rejects invalid payloads or wrong dimensions', async () => {
    const secret = 'internal-shared-secret';
    let returnDims: number = FIXED_EMBEDDING_DIMENSIONS;

    const svc = new PlatformEmbeddingService({
      baseUrl: 'https://openrouter.ai/api/v1',
      apiKey: 'sk-or-test',
      retryBaseDelayMs: 1,
      fetchFn: async () =>
        new Response(
          JSON.stringify({
            data: [{ index: 0, embedding: makeVector(0.75, returnDims) }],
          }),
          { status: 200 },
        ),
    });

    const app = new Hono();
    app.use('/internal/*', createInternalAuthMiddleware(() => secret));
    app.post('/internal/embed', (c) => handleEmbedRequest(c, svc));

    const unauthorized = await app.request('/internal/embed', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ text: 'refund SOP' }),
    });
    expect(unauthorized.status).toBe(401);

    const emptyText = await app.request('/internal/embed', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        [INTERNAL_API_KEY_HEADER]: secret,
      },
      body: JSON.stringify({ text: '   ' }),
    });
    expect(emptyText.status).toBe(422);
    const emptyErr = (await emptyText.json()) as { error: { code: InternalErrorCode } };
    expect(emptyErr.error.code).toBe(InternalErrorCode.VALIDATION_ERROR);

    const okRes = await app.request('/internal/embed', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        [INTERNAL_API_KEY_HEADER]: secret,
      },
      body: JSON.stringify({ text: 'What is the refund policy?' }),
    });
    expect(okRes.status).toBe(200);
    const okJson = (await okRes.json()) as { embedding: number[] };
    expect(okJson.embedding).toHaveLength(1536);
    expect(okJson.embedding[0]).toBe(0.75);

    returnDims = 768;
    const badDimsRes = await app.request('/internal/embed', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        [INTERNAL_API_KEY_HEADER]: secret,
      },
      body: JSON.stringify({ text: 'What is the refund policy?' }),
    });
    expect(badDimsRes.status).toBe(502);
    const badDimsErr = (await badDimsRes.json()) as { error: { code: InternalErrorCode } };
    expect(badDimsErr.error.code).toBe(InternalErrorCode.UPSTREAM_AI_ERROR);
  });
});
