# AI Orchestrator Execution Plan — `citero-ai` (Mastra + TypeScript)

This plan breaks down the implementation of **`citero-ai`** into **6 sequential, independently verifiable steps**. It replaces the starter Mastra scaffold with Citero's dedicated document ingestion, fixed `1536`-dimension vector embedding, and per-organization dynamic OpenAI-compatible RAG Copilot agent, adhering strictly to the contracts expected by `citero-api`.

References:
- [architecture_design.md](file:///Users/macbookprom12020/Documents/Personal/citero/architecture_design.md)
- [ai_rag_spec.md](file:///Users/macbookprom12020/Documents/Personal/citero/ai_rag_spec.md)
- [api_contract.md](file:///Users/macbookprom12020/Documents/Personal/citero/api_contract.md)

---

### Step 1 — Clean Project Structure, Dependencies, Env Config & Internal Auth Guard
Replace the generic starter template with a focused, secure internal AI microservice foundation.
- Remove unused starter scaffold files (`schedule-tools.ts`, generic `agent.ts` with local filesystem/sandbox/web tools).
- Install required packages for document parsing, OpenAI-compatible calls, and testing (PDF per-page text extractor, `mammoth` for `.docx`, and `vitest`).
- Create `.env.example` and typed environment configuration (`src/config/env.ts`):
  - `PORT` (default `4111`)
  - `NODE_ENV` (`development` | `production`)
  - `INTERNAL_API_KEY` (required shared secret with `citero-api`)
  - `EMBEDDING_BASE_URL` (e.g., `https://openrouter.ai/api/v1` or `https://api.openai.com/v1`)
  - `EMBEDDING_API_KEY` (platform API key for fixed embeddings)
  - `ALLOW_PRIVATE_LLM_URLS` (default `false`; strictly blocked in `production`)
- Implement constant-time `X-Internal-API-Key` authentication middleware (`src/security/internal-auth.ts`) protecting `/internal/*` routes, plus a public `GET /health` endpoint via Mastra `registerApiRoute`.
- **Completion target:** Mastra server boots cleanly, `GET /health` returns `200 OK`, and unauthenticated requests to `/internal/*` are rejected with `401 Unauthorized`.

---

### Step 2 — Outbound SSRF Egress Guard & Fixed Platform Embedding Service (`/internal/embed`)
Guarantee network safety for dynamic provider URLs and consistent `1536`-dimension vector generation.
- Implement defense-in-depth outbound SSRF & DNS-rebinding guard (`src/security/ssrf-guard.ts`):
  - Validates URLs and resolved DNS records before outbound connections, blocking `localhost`, loopback (`127.0.0.0/8`, `::1`), RFC1918 private ranges, CGNAT (`100.64.0.0/10`), link-local / cloud metadata (`169.254.0.0/16`, `fe80::/10`), and HTTP redirects (`redirect: 'error'`).
- Build fixed platform embedding service (`src/services/embedding.ts`):
  - Locked to **`openai/text-embedding-3-small`** (`1536` dimensions) using `EMBEDDING_BASE_URL` and `EMBEDDING_API_KEY`.
  - Supports single query embedding and batched document chunk embedding (up to `50` chunks per batch) with bounded exponential backoff retries on `429` and `5xx` upstream responses.
  - Verifies every returned vector has exact length `1536`.
- Register `POST /internal/embed` (`{ text } -> { embedding: number[] }`).
- **Completion target:** Unit tests for SSRF blocking, batching/retry logic, and `POST /internal/embed` pass.

---

### Step 3 — Multi-Format Document Parsers & Boundary-Preserving Recursive Chunker
Extract clean, location-accurate SOP text and split it without losing citation page or section boundaries.
- Build modular format extractors in `src/ingest/parsers/`:
  - **PDF (`.pdf`):** Extracts text strictly **per page** (`page_number` 1-indexed, `section_title: null`). Detects scanned/image-only PDFs (e.g., `< 50` extracted non-whitespace characters on files `> 10 KB` or zero readable text overall) and throws a typed `IngestValidationError` (`422`) with a clear English diagnostic message.
  - **Word (`.docx`):** Converts `.docx` structure via `mammoth` while tracking `H1`–`H3` headings so each content block retains its nearest `section_title` (`page_number: null`).
  - **Markdown (`.md`) & Plain Text (`.txt`):** Splits `.md` by `#`–`###` headings into `section_title` blocks; normalizes `.txt` with `section_title: null`.
- Build recursive chunker (`src/ingest/chunker.ts`):
  - Target chunk size `~600` tokens (`2,400` characters) with `~100` token overlap (`400` characters), splitting along `["\n\n", "\n", ". ", " "]`.
  - **Strict boundary isolation:** Never merges text across different PDF `page_number`s or across different DOCX/Markdown `section_title` blocks, preserving bullet/numbered SOP lists cleanly.
- **Completion target:** Unit tests verify per-page PDF isolation, scanned PDF `422` detection, DOCX/MD heading tracking, and chunk size/overlap invariants.

---

### Step 4 — Document Ingestion Pipeline & `POST /internal/ingest`
Connect multipart upload parsing, text extraction, chunking, and batched embeddings into one internal endpoint.
- Implement ingestion orchestrator (`src/ingest/service.ts`) and route `POST /internal/ingest` (`multipart/form-data` with `file` and `file_type`: `pdf` | `docx` | `txt` | `md`, enforcing a `20 MB` ceiling).
- Map extracted & chunked segments through the batched embedding service and return:
  `{ chunks: [{ chunk_index, page_number, section_title, content, embedding }] }`.
- Return `422 Unprocessable Entity` (`{ error: { code: "UNPROCESSABLE_DOCUMENT", message: "..." } }`) on scanned PDFs, empty documents, or corrupted files so `citero-api` marks `indexing_status = 'failed'` with `indexing_error`.
- **Completion target:** Integration tests for `POST /internal/ingest` across `.pdf`, `.docx`, `.md`, `.txt`, and `422` failure cases pass.

---

### Step 5 — Mastra `sopCopilot` Agent, Strict Grounding & `POST /internal/ask`
Build the core Mastra RAG agent with dynamic per-organization LLM configuration and structured citation output.
- Define `sopCopilotAgent` (`src/mastra/agents/sop-copilot.ts`) using Mastra `Agent` and `requestContextSchema`:
  - Resolves each organization's dynamic OpenAI-compatible `model` (`base_url`, `api_key`, `model_name`) at request time after passing the outbound SSRF egress guard.
  - Zero external/web/filesystem tools—answers exclusively from supplied `[CONTEXT]` blocks.
  - Applies Citero's strict anti-hallucination system prompt: answers only from `[CHUNK id="..." doc="..." version="..." location="..."]...[/CHUNK]`, responds in the same language as the user's question (defaulting to clear English), cites exact `chunk_id`s and verbatim `quote`s, and returns `is_grounded: false` with empty `citations` whenever context is insufficient.
- Enforce Zod structured output (`SopAnswerSchema`: `is_grounded`, `answer`, `citations: [{ chunk_id, quote }]`) via `agent.generate(..., { structuredOutput: { schema: SopAnswerSchema, jsonPromptInjection: 'auto' } })`, forwarding `temperature` and `maxOutputTokens` from `llm_config`.
- Register `POST /internal/ask` and wire `sopCopilotAgent` + `Observability` (`SensitiveDataFilter` redacting API keys) in `src/mastra/index.ts`.
- **Completion target:** Unit/route tests verify grounded answers, out-of-scope `is_grounded: false` rejection, SSRF rejection on unsafe `llm_config.base_url`, and exact JSON contract compatibility with `citero-api`.

---

### Step 6 — Repository Documentation (`AGENTS.md`, `README.md`) & Build/E2E Readiness
Finalize documentation, code cleanliness, and production build verification.
- Write clean English `citero-ai/AGENTS.md` (and sync `CLAUDE.md`) and `citero-ai/README.md` detailing architecture, environment setup, test/build commands, and how to connect `citero-api` (`AI_MOCK_MODE=false`) to `citero-ai`.
- Ensure zero decorative code comments, 100% TypeScript typecheck (`tsc --noEmit`), passing `vitest` suite, and a clean `mastra build`.
- **Completion target:** `citero-ai` builds and runs cleanly on `:4111`, ready for full 3-service E2E verification (`citero-web` ↔ `citero-api` ↔ `citero-ai`).
