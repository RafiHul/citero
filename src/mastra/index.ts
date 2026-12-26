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
import { createInternalAskRoute } from '../routes/ask';
import { createInternalEmbedRoute } from '../routes/embed';
import { createHealthRoute, createInternalHealthRoute } from '../routes/health';
import { createInternalIngestRoute } from '../routes/ingest';
import {
  createInternalAuthMiddleware,
  createProductionApiSurfaceGuard,
} from '../security/internal-auth';
import { createSafeOutboundFetch, type OutboundUrlPolicy } from '../security/ssrf-guard';
import { CopilotAskService } from '../services/ask';
import { PlatformEmbeddingService } from '../services/embedding';
import { sopCopilotAgent } from './agents/sop-copilot';

let cachedConfig: EnvConfig | null = null;
let cachedEmbeddingService: PlatformEmbeddingService | null = null;
let cachedIngestionService: DocumentIngestionService | null = null;
let cachedAskService: CopilotAskService | null = null;

export function getRuntimeConfig(): EnvConfig {
  if (!cachedConfig) {
    cachedConfig = loadEnvConfig();
  }
  return cachedConfig;
}

function getOutboundUrlPolicy(): OutboundUrlPolicy {
  const cfg = getRuntimeConfig();
  return {
    requireHttps: cfg.nodeEnv === 'production' && !cfg.allowPrivateLlmUrls,
    allowPrivateHosts: cfg.allowPrivateLlmUrls,
  };
}

export function getEmbeddingService(): PlatformEmbeddingService {
  if (!cachedEmbeddingService) {
    const cfg = getRuntimeConfig();
    const safeFetch = createSafeOutboundFetch(getOutboundUrlPolicy());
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

export function getAskService(): CopilotAskService {
  if (!cachedAskService) {
    cachedAskService = new CopilotAskService({
      urlPolicy: getOutboundUrlPolicy(),
    });
  }
  return cachedAskService;
}

const startupPort = Number(process.env.PORT ?? '4111') || 4111;

if (process.env.NODE_ENV !== 'test') {
  getRuntimeConfig();
}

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
  agents: { sopCopilot: sopCopilotAgent },
  server: {
    port: startupPort,
    cors: false,
    middleware: [
      {
        path: '/api/*',
        handler: productionApiGuard,
      },
      {
        path: '/swagger-ui*',
        handler: productionApiGuard,
      },
      {
        path: '/openapi.json',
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
      createInternalAskRoute(internalAuth, getAskService),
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
