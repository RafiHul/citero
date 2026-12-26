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
import { createHealthRoute, createInternalHealthRoute } from '../routes/health';
import {
  createInternalAuthMiddleware,
  createProductionApiSurfaceGuard,
} from '../security/internal-auth';

let cachedConfig: EnvConfig | null = null;

export function getRuntimeConfig(): EnvConfig {
  if (!cachedConfig) {
    cachedConfig = loadEnvConfig();
  }
  return cachedConfig;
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
    apiRoutes: [createHealthRoute(), createInternalHealthRoute(internalAuth)],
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
