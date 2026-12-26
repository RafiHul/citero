export const FIXED_EMBEDDING_MODEL = 'openai/text-embedding-3-small' as const;
export const FIXED_EMBEDDING_DIMENSIONS = 1536 as const;

export type NodeEnv = 'development' | 'test' | 'production';

export interface EnvConfig {
  nodeEnv: NodeEnv;
  port: number;
  internalApiKey: string;
  embeddingBaseUrl: string;
  embeddingApiKey: string;
  embeddingModel: typeof FIXED_EMBEDDING_MODEL;
  embeddingDimensions: typeof FIXED_EMBEDDING_DIMENSIONS;
  allowPrivateLlmUrls: boolean;
  maxUploadMb: number;
  maxUploadBytes: number;
}

const PLACEHOLDER_MARKERS = ['change-me', 'changeme', 'placeholder', 'example', 'your-secret'];

function isPlaceholderSecret(value: string): boolean {
  const lower = value.trim().toLowerCase();
  return PLACEHOLDER_MARKERS.some((marker) => lower.includes(marker));
}

function parseNodeEnv(raw: string | undefined): NodeEnv {
  const normalized = (raw ?? 'development').trim().toLowerCase();
  if (normalized === 'production' || normalized === 'test' || normalized === 'development') {
    return normalized;
  }
  throw new Error(`Invalid NODE_ENV: "${raw}". Expected "development", "test", or "production".`);
}

function parsePositiveInt(key: string, raw: string | undefined, fallback: number): number {
  const trimmed = (raw ?? '').trim();
  if (trimmed === '') {
    return fallback;
  }
  const parsed = Number(trimmed);
  if (!Number.isInteger(parsed) || parsed <= 0) {
    throw new Error(`Invalid ${key}: "${raw}". Expected a positive integer.`);
  }
  return parsed;
}

function parseBoolean(key: string, raw: string | undefined, fallback: boolean): boolean {
  const trimmed = (raw ?? '').trim().toLowerCase();
  if (trimmed === '') {
    return fallback;
  }
  if (trimmed === 'true' || trimmed === '1') {
    return true;
  }
  if (trimmed === 'false' || trimmed === '0') {
    return false;
  }
  throw new Error(`Invalid ${key}: "${raw}". Expected "true" or "false".`);
}

function normalizeHttpUrl(key: string, raw: string): string {
  let parsed: URL;
  try {
    parsed = new URL(raw);
  } catch {
    throw new Error(`Invalid ${key}: "${raw}". Expected a valid http:// or https:// URL.`);
  }

  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
    throw new Error(`Invalid ${key}: "${raw}". Protocol must be http:// or https://.`);
  }
  if (parsed.username || parsed.password || parsed.search || parsed.hash) {
    throw new Error(
      `Invalid ${key}: must not include embedded credentials, query parameters, or fragments.`,
    );
  }

  return raw.replace(/\/+$/, '');
}

export function loadEnvConfig(rawEnv: NodeJS.ProcessEnv = process.env): EnvConfig {
  const nodeEnv = parseNodeEnv(rawEnv.NODE_ENV);
  const port = parsePositiveInt('PORT', rawEnv.PORT, 4111);
  const maxUploadMb = parsePositiveInt('MAX_UPLOAD_MB', rawEnv.MAX_UPLOAD_MB, 20);
  const allowPrivateLlmUrls = parseBoolean(
    'ALLOW_PRIVATE_LLM_URLS',
    rawEnv.ALLOW_PRIVATE_LLM_URLS,
    false,
  );

  const internalApiKey = (rawEnv.INTERNAL_API_KEY ?? '').trim();
  if (!internalApiKey) {
    throw new Error('INTERNAL_API_KEY is required.');
  }

  const rawEmbeddingBaseUrl = (
    rawEnv.EMBEDDING_BASE_URL ?? 'https://openrouter.ai/api/v1'
  ).trim();
  const embeddingBaseUrl = normalizeHttpUrl('EMBEDDING_BASE_URL', rawEmbeddingBaseUrl);

  const embeddingApiKey = (rawEnv.EMBEDDING_API_KEY ?? rawEnv.OPENAI_API_KEY ?? '').trim();
  if (!embeddingApiKey) {
    throw new Error('EMBEDDING_API_KEY is required.');
  }

  if (nodeEnv === 'production') {
    if (allowPrivateLlmUrls) {
      throw new Error('ALLOW_PRIVATE_LLM_URLS must not be enabled in production.');
    }
    if (isPlaceholderSecret(internalApiKey) || internalApiKey.length < 24) {
      throw new Error(
        'INTERNAL_API_KEY must be a non-placeholder random secret of at least 24 characters in production.',
      );
    }
    if (isPlaceholderSecret(embeddingApiKey)) {
      throw new Error('EMBEDDING_API_KEY must not use a placeholder value in production.');
    }
  }

  return {
    nodeEnv,
    port,
    internalApiKey,
    embeddingBaseUrl,
    embeddingApiKey,
    embeddingModel: FIXED_EMBEDDING_MODEL,
    embeddingDimensions: FIXED_EMBEDDING_DIMENSIONS,
    allowPrivateLlmUrls,
    maxUploadMb,
    maxUploadBytes: maxUploadMb * 1024 * 1024,
  };
}
