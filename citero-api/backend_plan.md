# Backend Execution Plan — `citero-api` (Go + Gin + GORM + Goose)

This plan breaks down the implementation of **`citero-api`** into **8 sequential, independently verifiable steps**. Every API error message, validation hint, and safe-fallback response is served in **English**.

---

### Step 1 — Dependencies, Config, Database Connection & Server Skeleton
Establish the core HTTP server foundation connected to PostgreSQL and Redis.
- Install primary dependencies (`gin`, `gorm`, `postgres driver`, `pgvector-go`, `goose/v3`, `jwt/v5`, `bcrypt`, `godotenv`, `go-redis/v9`, `aws-sdk-go-v2/service/s3`).
- Create `.env.example` and `internal/config` with strict startup and production secret validation.
- Create `internal/database` for GORM connection pooling (without `AutoMigrate` or raw SQL).
- Create `internal/httpx` for standard JSON error envelopes, body size limits, security headers, and CORS.
- Build `cmd/server/main.go` with Gin routing, Redis rate limiters, and `GET /health`.

---

### Step 2 — Versioned SQL Migrations (`goose`)
Define the PostgreSQL + `pgvector` schema as the single source of truth.
- Create sequential Goose SQL migrations in `migrations/` (`-- +goose Up` / `-- +goose Down`):
  1. `pgcrypto` and `vector` extensions.
  2. `organizations`, `users`, `divisions`, and `user_divisions`.
  3. `documents` and `document_chunks` (`vector(1536)`).
  4. `chat_sessions`, `chat_messages`, `query_audit_logs`, and `organization_llm_settings`.
  5. RBAC composite indexes, foreign-key indexes, and HNSW vector index.
- Provide `cmd/migrate/main.go` and `Makefile` targets (`migrate-up`, `migrate-down`, `migrate-status`).

---

### Step 3 — Security Primitives (`internal/crypto` & Auth Helpers)
Build cryptographic primitives before business modules.
- Implement versioned **AES-256-GCM** encryption/decryption (`v1:<base64>`) and API key masking (`sk-or-••••1234`) in `internal/crypto`.
- Implement timing-safe `bcrypt` password verification and **HS256 JWT** generation/validation (`sub`, `org_id`, `role`).

---

### Step 4 — Auth Module & RBAC Middleware (`internal/auth`)
Handle workspace onboarding, authentication, login lockout protection, and per-request RBAC hydration.
- GORM models for `Organization`, `User`, and `Division`.
- `RequireAuth` (validates JWT and loads fresh `is_active` and `division_ids` from PostgreSQL) and `RequireAdmin`.
- Endpoints: `POST /api/v1/auth/register-org`, `POST /api/v1/auth/login`, and `GET /api/v1/me` (including `llm_configured`).

---

### Step 5 — Organization Module: Divisions & Multi-Division Team (`internal/organization`)
Manage internal departments and team members isolated strictly by `organization_id`.
- Admin-only endpoints:
  - `GET / POST /api/v1/divisions`
  - `GET / POST /api/v1/users` (paginated) and `PATCH /api/v1/users/:id` (transactional role, active status, and `user_divisions` replacement with anti-self-lockout protection).

---

### Step 6 — Organization LLM Settings Module (`internal/settings`)
Persist per-organization OpenAI-compatible chat provider configuration with SSRF protection.
- Admin-only endpoints:
  - `GET /api/v1/settings/llm` (returns masked key `api_key_masked`).
  - `PUT /api/v1/settings/llm` (validates public Base URL against SSRF/DNS-rebinding, encrypts `api_key`, and preserves the existing key when `api_key` is omitted on update).

---

### Step 7 — S3 Storage, AI Client Interface & SOP Document Management (`internal/storage`, `internal/aiclient` & `internal/document`)
Handle SOP uploads to S3 and asynchronous vector indexing into `document_chunks`.
- S3 / S3-compatible object storage client scoped by tenant prefix (`orgs/<org_id>/docs/<doc_id>.<ext>`).
- `AIClient` interface with `HTTPClient` (talking to Mastra `/internal/ingest`, `/internal/embed`, `/internal/ask` via `X-Internal-API-Key`) and deterministic `MockClient` (`AI_MOCK_MODE=true`).
- File extension, 20 MB size, and magic-byte content signature validation (`.pdf`, `.docx`, `.txt`, `.md`).
- Admin-only endpoints: `GET / POST /api/v1/documents`, `PATCH / DELETE /api/v1/documents/:id`.

---

### Step 8 — Ask Copilot, Pre-Filtered `pgvector` Retrieval & Citations (`internal/chat`)
Deliver zero-leakage internal SOP Q&A with defense-in-depth citation and quote verification.
- GORM-based `pgvector` retrieval pre-filtered by `organization_id`, `status = 'published'`, `indexing_status = 'ready'`, caller RBAC (`staff` + `user_divisions` vs `admin`), and `RAG_SIMILARITY_THRESHOLD`.
- Endpoints:
  - `POST /api/v1/chat/ask` (short-circuits to English safe fallback when 0 chunks match; verifies every cited `chunk_id` and verbatim `quote` against retrieved chunks; logs turn to `query_audit_logs`).
  - `GET /api/v1/chat/sessions` (paginated) and `GET /api/v1/chat/sessions/:id/messages`.
  - `GET /api/v1/chunks/:id` (enforces parent document RBAC, returning `404` when unauthorized).
