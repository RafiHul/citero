# Citero AI (`citero-ai`)

Internal AI orchestration, document ingestion, and strict-grounding RAG service for **Citero — Internal AI Knowledge Base & SOP Copilot**, built with **Mastra**, **TypeScript**, and **Zod**.

---

## Responsibilities

- **Document Parsing & Chunking (`/internal/ingest`):** Extracts text per page from `.pdf` (detecting scanned/image-only PDFs without a text layer and returning `422 UNPROCESSABLE_DOCUMENT`), preserves `H1`–`H3` headings as `section_title` in `.docx` and `.md`, normalizes `.txt`, and splits text recursively (`~600` tokens / `2,400` chars with `~100` token / `400` char overlap) without crossing page or heading boundaries.
- **Fixed Platform Embeddings (`/internal/embed` & batch ingestion):** Generates `1536`-dimension vectors locked to **`openai/text-embedding-3-small`** via `EMBEDDING_BASE_URL` + `EMBEDDING_API_KEY` (batched up to 50 chunks with exponential backoff retries).
- **Dynamic Per-Organization SOP Copilot (`/internal/ask`):** Runs the Mastra `sopCopilot` agent with each organization's OpenAI-compatible `llm_config` (`base_url`, `api_key`, `model_name`, `temperature`, `max_tokens`) passed per request, enforcing strict `[CONTEXT]` grounding and Zod `structuredOutput` citations.
- **Security:** Protects all `/internal/*` endpoints with constant-time `X-Internal-API-Key` verification and enforces an outbound SSRF + DNS-rebinding egress guard on dynamic LLM URLs.

---

## Prerequisites

1. **Node.js** (`>= 22.13.0`)
2. An API key for `openai/text-embedding-3-small` (e.g., OpenRouter or OpenAI)
3. **`citero-api`** configured with matching `INTERNAL_API_KEY`

---

## Setup & Running Locally

### 1. Install Dependencies

```bash
npm install
```

### 2. Configure Environment Variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Key environment variables:
- `PORT` — HTTP port for `citero-ai` (defaults to `4111`).
- `INTERNAL_API_KEY` — Shared secret matching `citero-api`'s `INTERNAL_API_KEY` (minimum 24 non-placeholder characters in `production`).
- `EMBEDDING_BASE_URL` — OpenAI-compatible embeddings base URL (e.g., `https://openrouter.ai/api/v1` or `https://api.openai.com/v1`).
- `EMBEDDING_API_KEY` — Platform API key used for `openai/text-embedding-3-small`.
- `ALLOW_PRIVATE_LLM_URLS` — Set `false` (required in `production`; set `true` only for local dev models like Ollama).

### 3. Start the Service

```bash
# Development mode (hot reload + Mastra Studio on http://localhost:4111)
npm run dev
```

Verify health:

```bash
curl http://localhost:4111/health
```

### 4. Connect `citero-api` to `citero-ai`

In `citero-api/.env`, set:

```env
AI_MOCK_MODE=false
AI_SERVICE_URL=http://localhost:4111
INTERNAL_API_KEY=<same-secret-as-citero-ai>
```

---

## Running with Docker Compose

```bash
cp .env.example .env
docker compose up -d --build
```

Verify health:

```bash
curl http://localhost:4111/health
```

Notes:
- Exposes port `4111` by default (configurable via `PORT` in `.env`).
- Includes `host.docker.internal` mapping so local LLM providers (such as Ollama when `ALLOW_PRIVATE_LLM_URLS=true`) can be reached from inside the container.

---

## Testing & Building

```bash
# Run TypeScript typecheck
npm run typecheck

# Run Vitest unit & route integration suite
npm test

# Build production Mastra bundle
npm run build

# Start built production server
npm start
```

---

## Internal API Endpoints

All `/internal/*` routes require header `X-Internal-API-Key: <INTERNAL_API_KEY>`.

| Method & Path | Auth | Description |
| :--- | :--- | :--- |
| `GET /health` | Public | Service status and locked embedding model metadata |
| `GET /internal/health` | `X-Internal-API-Key` | Authenticated internal connectivity check |
| `POST /internal/embed` | `X-Internal-API-Key` | Embeds `{ text }` into a `1536`-dimension vector |
| `POST /internal/ingest` | `X-Internal-API-Key` | Extracts, chunks, and embeds `.pdf`, `.docx`, `.txt`, or `.md` uploads (`<= 20 MB`) |
| `POST /internal/ask` | `X-Internal-API-Key` | Generates a strict-grounded answer and verified citations using dynamic `llm_config` |
