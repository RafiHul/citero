This is NOT the Mastra you know. Its APIs, conventions, and file structure have changed since your training data, so don't write Mastra code from memory.
Before writing code, load the `mastra` skill if it's available, then read the relevant docs in `node_modules/@mastra/<package>/dist/docs/` (start at `SKILL.md`). Follow deprecation notices.

Register agents, tools, workflows, and scorers in `src/mastra/index.ts`.
Use the `dev` and `build` scripts in `package.json`, not `mastra dev` or `mastra build` directly.

---

## Citero AI Architecture & Conventions

- **Role:** Internal AI microservice for **Citero — Internal AI Knowledge Base & SOP Copilot**, invoked exclusively by `citero-api` (Go) over internal HTTP endpoints.
- **Language:** TypeScript (ES2022 modules, strict mode). All API error messages, logs, tests, and documentation must be written in **English**. User-facing Copilot answers reply in the same language as the user's question (default: English).
- **Fixed Embedding Contract:** Document ingestion and query embeddings are locked to **`openai/text-embedding-3-small`** (`1536` dimensions) via `EMBEDDING_BASE_URL` and `EMBEDDING_API_KEY`. Never change embedding dimensions without coordinating a PostgreSQL `pgvector` migration.
- **Dynamic Per-Organization LLM:** The `sopCopilot` agent resolves each organization's OpenAI-compatible `base_url`, `api_key`, and `model_name` at runtime via `RequestContext` (`providerId: 'openai-compatible'`). Never store organization chat LLM credentials in `.env`.
- **Zero-Tool Strict Grounding:** `sopCopilot` has zero external/filesystem/web tools and answers exclusively from `[CONTEXT]` chunks using Zod `structuredOutput`.
- **Security Boundaries:**
  - All `/internal/*` routes must be protected by constant-time `X-Internal-API-Key` verification.
  - All outbound requests to dynamic `llm_config.base_url` and `EMBEDDING_BASE_URL` must pass the SSRF & DNS-rebinding egress guard (`ALLOW_PRIVATE_LLM_URLS` is strictly forbidden in `production`).
  - Keep files modular, self-documenting without unnecessary decorative comments, and ensure `npm run typecheck`, `npm test`, and `npm run build` pass cleanly.
