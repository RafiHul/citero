import { Mastra } from '@mastra/core/mastra';
import { MastraCompositeStore } from '@mastra/core/storage';
import { DuckDBStore } from '@mastra/duckdb';
import { LibSQLStore } from '@mastra/libsql';
import {
  MastraPlatformExporter,
  MastraStorageExporter,
  Observability,
  SensitiveDataFilter,
} from '@mastra/observability';
import { loadEnvConfig, type EnvConfig } from '../config/env';
import { DocumentIngestionService } from '../ingest/service';
import { createInternalEmbedRoute } from '../routes/embed';
import { createHealthRoute, createInternalHealthRoute } from '../routes/health';
import { createInternalIngestRoute } from '../routes/ingest';
import {
  createInternalAuthMiddleware,
  createProductionApiSurfaceGuard,
} from '../security/internal-auth';
import { createSafeOutboundFetch } from '../security/ssrf-guard';
import { PlatformEmbeddingService } from '../services/embedding';

let cachedConfig: EnvConfig | null = null;
let cachedEmbeddingService: PlatformEmbeddingService | null = null;
let cachedIngestionService: DocumentIngestionService | null = null;

export function getRuntimeConfig(): EnvConfig {
  if (!cachedConfig) {
    cachedConfig = loadEnvConfig();
  }
  return cachedConfig;
}

export function getEmbeddingService(): PlatformEmbeddingService {
  if (!cachedEmbeddingService) {
    const cfg = getRuntimeConfig();
    const safeFetch = createSafeOutboundFetch({
      requireHttps: cfg.nodeEnv === 'production' && !cfg.allowPrivateLlmUrls,
      allowPrivateHosts: cfg.allowPrivateLlmUrls,
    });
    cachedEmbeddingService = new PlatformEmbeddingService({
      baseUrl: cfg.embeddingBaseUrl,
      apiKey: cfg.embeddingApiKey,
      fetchFn: safeFetch,
    });
  }
  return cachedEmbeddingService;
}

export function getIngestionService(): DocumentIngestionService {
  if (!cachedIngestionService) {
    cachedIngestionService = new DocumentIngestionService({
      embedder: getEmbeddingService(),
    });
  }
  return cachedIngestionService;
}

const startupPort = Number(process.env.PORT ?? '4111') || 4111;

const internalAuth = createInternalAuthMiddleware(() => getRuntimeConfig().internalApiKey);
const productionApiGuard = createProductionApiSurfaceGuard(() => {
  const cfg = getRuntimeConfig();
  return {
    nodeEnv: cfg.nodeEnv,
    internalApiKey: cfg.internalApiKey,
  };
});

export const mastra = new Mastra({
  bundler: {
    externals: ['@duckdb/node-bindings'],
  },
  server: {
    port: startupPort,
    middleware: [
      {
        path: '/api/*',
        handler: productionApiGuard,
      },
    ],
    apiRoutes: [
      createHealthRoute(),
      createInternalHealthRoute(internalAuth),
      createInternalEmbedRoute(internalAuth, getEmbeddingService),
      createInternalIngestRoute(
        internalAuth,
        getIngestionService,
        () => getRuntimeConfig().maxUploadBytes,
      ),
    ],
  },
  storage: new MastraCompositeStore({
    id: 'composite-storage',
    default: new LibSQLStore({
      id: 'mastra-storage',
      url: process.env.TURSO_DATABASE_URL || 'file:./mastra.db',
      authToken: process.env.TURSO_AUTH_TOKEN || undefined,
    }),
    domains: {
      observability: await new DuckDBStore().getStore('observability'),
    },
  }),
  observability: new Observability({
    configs: {
      default: {
        serviceName: 'citero-ai',
        exporters: [new MastraStorageExporter(), new MastraPlatformExporter()],
        spanOutputProcessors: [new SensitiveDataFilter()],
      },
    },
  }),
});
