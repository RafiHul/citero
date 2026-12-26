import { FIXED_EMBEDDING_DIMENSIONS, FIXED_EMBEDDING_MODEL } from '../config/env';

export const MAX_EMBEDDING_BATCH_SIZE = 50;
export const DEFAULT_MAX_EMBEDDING_RETRIES = 3;

export class UpstreamAiError extends Error {
  readonly statusCode: number;

  constructor(message: string, statusCode = 502) {
    super(message);
    this.name = 'UpstreamAiError';
    this.statusCode = statusCode;
  }
}

export interface EmbeddingServiceOptions {
  baseUrl: string;
  apiKey: string;
  fetchFn?: typeof fetch;
  maxBatchSize?: number;
  maxRetries?: number;
  retryBaseDelayMs?: number;
}

interface OpenAiEmbeddingItem {
  index: number;
  embedding: number[];
}

interface OpenAiEmbeddingResponse {
  data?: OpenAiEmbeddingItem[];
  error?: { message?: string } | string;
}

export function resolveProviderEmbeddingModelId(baseUrl: string): string {
  try {
    const host = new URL(baseUrl).hostname.toLowerCase();
    if (host === 'api.openai.com') {
      return FIXED_EMBEDDING_MODEL.replace(/^openai\//, '');
    }
  } catch {
    return FIXED_EMBEDDING_MODEL;
  }
  return FIXED_EMBEDDING_MODEL;
}

function isRetryableStatus(status: number): boolean {
  return status === 429 || status === 500 || status === 502 || status === 503 || status === 504;
}

function sleep(ms: number, signal?: AbortSignal): Promise<void> {
  if (ms <= 0) {
    return Promise.resolve();
  }
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(signal.reason ?? new Error('Aborted'));
      return;
    }
    const timer = setTimeout(() => {
      signal?.removeEventListener('abort', onAbort);
      resolve();
    }, ms);
    const onAbort = () => {
      clearTimeout(timer);
      reject(signal?.reason ?? new Error('Aborted'));
    };
    signal?.addEventListener('abort', onAbort, { once: true });
  });
}

function validateVectorDimensions(vec: unknown, expectedDims: number): number[] {
  if (!Array.isArray(vec) || vec.length !== expectedDims) {
    const actual = Array.isArray(vec) ? vec.length : typeof vec;
    throw new UpstreamAiError(
      `Embedding provider returned invalid vector dimension (${String(actual)}), expected ${expectedDims}.`,
    );
  }
  for (let i = 0; i < vec.length; i += 1) {
    const val = vec[i];
    if (typeof val !== 'number' || !Number.isFinite(val)) {
      throw new UpstreamAiError('Embedding provider returned non-numeric vector elements.');
    }
  }
  return vec as number[];
}

export class PlatformEmbeddingService {
  private readonly endpointUrl: string;
  private readonly apiKey: string;
  private readonly modelId: string;
  private readonly fetchFn: typeof fetch;
  private readonly maxBatchSize: number;
  private readonly maxRetries: number;
  private readonly retryBaseDelayMs: number;

  constructor(options: EmbeddingServiceOptions) {
    const trimmedBase = options.baseUrl.trim().replace(/\/+$/, '');
    this.endpointUrl = `${trimmedBase}/embeddings`;
    this.apiKey = options.apiKey.trim();
    this.modelId = resolveProviderEmbeddingModelId(trimmedBase);
    this.fetchFn = options.fetchFn ?? globalThis.fetch;
    this.maxBatchSize = Math.max(
      1,
      Math.min(options.maxBatchSize ?? MAX_EMBEDDING_BATCH_SIZE, MAX_EMBEDDING_BATCH_SIZE),
    );
    this.maxRetries = Math.max(0, options.maxRetries ?? DEFAULT_MAX_EMBEDDING_RETRIES);
    this.retryBaseDelayMs = Math.max(0, options.retryBaseDelayMs ?? 300);
  }

  async embedText(text: string, signal?: AbortSignal): Promise<number[]> {
    const clean = text.trim();
    if (!clean) {
      throw new Error('Cannot embed empty text.');
    }
    const [vector] = await this.embedBatch([clean], signal);
    return vector;
  }

  async embedBatch(texts: string[], signal?: AbortSignal): Promise<number[][]> {
    if (texts.length === 0) {
      return [];
    }

    const allVectors: number[][] = [];
    for (let offset = 0; offset < texts.length; offset += this.maxBatchSize) {
      const slice = texts.slice(offset, offset + this.maxBatchSize);
      const batchVectors = await this.requestSingleBatchWithRetry(slice, signal);
      allVectors.push(...batchVectors);
    }

    return allVectors;
  }

  private async requestSingleBatchWithRetry(
    batch: string[],
    signal?: AbortSignal,
  ): Promise<number[][]> {
    let lastError: Error | null = null;

    for (let attempt = 0; attempt <= this.maxRetries; attempt += 1) {
      if (attempt > 0) {
        const delayMs = this.retryBaseDelayMs * 2 ** (attempt - 1);
        await sleep(delayMs, signal);
      }

      let response: Response;
      try {
        response = await this.fetchFn(this.endpointUrl, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            Accept: 'application/json',
            Authorization: `Bearer ${this.apiKey}`,
          },
          body: JSON.stringify({
            model: this.modelId,
            input: batch,
            dimensions: FIXED_EMBEDDING_DIMENSIONS,
          }),
          signal,
        });
      } catch (err) {
        if (signal?.aborted) {
          throw err;
        }
        lastError = new UpstreamAiError(
          `Failed to connect to embedding provider: ${err instanceof Error ? err.message : 'network error'}`,
        );
        if (attempt < this.maxRetries) {
          continue;
        }
        throw lastError;
      }

      if (!response.ok) {
        const rawBody = await response.text().catch(() => '');
        const upstreamDetail = extractUpstreamMessage(rawBody);
        const err = new UpstreamAiError(
          `Embedding provider failed with HTTP ${response.status}${upstreamDetail ? `: ${upstreamDetail}` : ''}`,
          response.status >= 500 || response.status === 429 ? 502 : 502,
        );

        if (isRetryableStatus(response.status) && attempt < this.maxRetries) {
          lastError = err;
          continue;
        }
        throw err;
      }

      let payload: OpenAiEmbeddingResponse;
      try {
        payload = (await response.json()) as OpenAiEmbeddingResponse;
      } catch {
        throw new UpstreamAiError('Embedding provider returned malformed JSON.');
      }

      if (!Array.isArray(payload.data) || payload.data.length !== batch.length) {
        throw new UpstreamAiError(
          `Embedding provider returned ${Array.isArray(payload.data) ? payload.data.length : 0} vectors for ${batch.length} inputs.`,
        );
      }

      const ordered = new Array<number[] | undefined>(batch.length);
      for (const item of payload.data) {
        if (
          typeof item.index !== 'number' ||
          !Number.isInteger(item.index) ||
          item.index < 0 ||
          item.index >= batch.length ||
          ordered[item.index] !== undefined
        ) {
          throw new UpstreamAiError('Embedding provider returned invalid item indices.');
        }
        ordered[item.index] = validateVectorDimensions(item.embedding, FIXED_EMBEDDING_DIMENSIONS);
      }

      return ordered as number[][];
    }

    throw lastError ?? new UpstreamAiError('Embedding request failed after retries.');
  }
}

function extractUpstreamMessage(rawText: string): string {
  if (!rawText) {
    return '';
  }
  try {
    const parsed = JSON.parse(rawText) as OpenAiEmbeddingResponse;
    if (typeof parsed.error === 'string') {
      return parsed.error.trim();
    }
    if (parsed.error && typeof parsed.error.message === 'string') {
      return parsed.error.message.trim();
    }
  } catch {
    return rawText.slice(0, 160).trim();
  }
  return '';
}
