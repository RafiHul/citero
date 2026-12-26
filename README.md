# Citero API (`citero-api`)

Core backend service for **Citero — Internal AI Knowledge Base & SOP Copilot**, built with **Go**, **Gin**, **GORM**, **Goose**, **PostgreSQL (`pgvector`)**, **Redis**, and **S3-compatible Object Storage**.

---

## Tech Stack

- **Language & HTTP Framework:** Go 1.27+, Gin
- **Database & Vector Search:** PostgreSQL 16+ with `pgvector` (`vector(1536)`) and `pgcrypto`
- **ORM & Schema Migrations:** GORM (without `AutoMigrate`) + Goose (`pressly/goose/v3`)
- **Rate Limiting & Login Lockout:** Redis (`go-redis/v9`)
- **Document Storage:** AWS S3 / S3-Compatible Object Storage (Cloudflare R2, MinIO, DigitalOcean Spaces, etc.)
- **AI Orchestrator Integration:** Internal HTTP client for Mastra (`citero-ai`) + built-in deterministic mock mode (`AI_MOCK_MODE=true`) for standalone development

---

## Prerequisites

Make sure the following dependencies are installed and running locally:

1. **Go** (1.24 or newer)
2. **PostgreSQL 16+** (with the `pgvector` extension installed on the server)
3. **Redis** (listening on `6379` or matching `REDIS_URL`)
4. **S3 / S3-Compatible Bucket** (AWS S3, Cloudflare R2, or local MinIO)

---

## Setup & Running Locally

### 1. Configure Environment Variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Update the values in `.env` as needed:

- `DATABASE_URL` — PostgreSQL connection string (ensure the target database exists).
- `REDIS_URL` — Redis connection string (defaults to `redis://localhost:6379/0`).
- `JWT_SECRET` — Minimum **32-character** secret used to sign HS256 JWTs.
- `APP_ENCRYPTION_KEY` — Exact **32-byte** key (32 ASCII characters or 64 hex characters) used for AES-256-GCM encryption of per-organization LLM API keys.
- `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` (plus `S3_ENDPOINT` and `S3_USE_PATH_STYLE=true` when using MinIO or custom S3-compatible endpoints).
- `AI_MOCK_MODE`:
  - Set to `true` to run and test `citero-api` and the web frontend end-to-end without starting `citero-ai`.
  - Set to `false` (and configure `AI_SERVICE_URL` + `INTERNAL_API_KEY`) when connected to the Mastra AI service (`citero-ai`).

> **Production Guardrails:** When `APP_ENV=production`, startup automatically fails if placeholder secrets (`change-me`, `0123456789abcdef...`), `AI_MOCK_MODE=true`, or `ALLOW_PRIVATE_LLM_URLS=true` are active.

### 2. Run Database Migrations (`goose`)

No global `goose` binary installation is required—the migration runner is built into the project:

```bash
# Apply all pending migrations
make migrate-up

# Check current migration status
make migrate-status

# Roll back the most recent migration
make migrate-down
```

*(Or run directly via Go: `go run ./cmd/migrate up` / `status` / `down`).*

### 3. Seed Initial Organization & Super Admin (Optional)

Run the idempotent seeder to create a starter organization and initial Admin (`admin`) account:

```bash
make seed
```

*(Or `go run ./cmd/seed`.)*

Default development values (overridable via `SEED_ORG_NAME`, `SEED_ORG_SLUG`, `SEED_ADMIN_NAME`, `SEED_ADMIN_EMAIL`, and `SEED_ADMIN_PASSWORD`):
- **Organization Slug:** `citero-demo` (`Citero Demo Organization`)
- **Email:** `admin@citero.local`
- **Password:** `CiteroAdmin123!`

### 4. Start the API Server

```bash
make run
```

*(Or `go run ./cmd/server`).*

By default, the server listens on `http://localhost:8080`. Verify PostgreSQL and Redis connectivity via the health endpoint:

```bash
curl http://localhost:8080/health
```

---

## Running with Docker Compose

You can run `citero-api` along with PostgreSQL (`pgvector`), Redis, MinIO (S3-compatible storage + automatic bucket initialization), and automatic database migrations in one command:

```bash
cp .env.example .env
docker compose up -d --build
```

Optional initial seed inside Docker:

```bash
docker compose run --rm api /app/seed
```

Notes:
- `docker-compose.yml` automatically wires internal container addresses (`postgres`, `redis`, `minio`, and `http://host.docker.internal:4111` for `citero-ai`).
- You can override those container defaults in `.env` via `DOCKER_DATABASE_URL`, `DOCKER_REDIS_URL`, `DOCKER_S3_ENDPOINT`, `DOCKER_S3_USE_PATH_STYLE`, and `DOCKER_AI_SERVICE_URL`.
- MinIO Console is exposed on `http://localhost:9001`.

Expected response from `/health`:
```json
{
  "database": "connected",
  "redis": "connected",
  "status": "ok"
}
```

---

## Testing & Building

```bash
# Run all unit tests
make test

# Run Go static analysis
go vet ./...

# Build server and migration binaries into bin/
make build
```

---

## Main API Endpoints

| Group | Method & Path | Access | Description |
| :--- | :--- | :--- | :--- |
| **System** | `GET /health` | Public | Server, PostgreSQL, and Redis health check |
| **Auth** | `POST /api/v1/auth/register-org` | Public | Register a new organization workspace and initial Admin user |
| **Auth** | `POST /api/v1/auth/login` | Public | Authenticate into an organization workspace |
| **Auth** | `GET /api/v1/me` | Auth | Active user profile, assigned divisions, and LLM configuration state |
| **Organization** | `GET / POST /api/v1/divisions` | Admin | List and create organization divisions |
| **Organization** | `GET / POST /api/v1/users` | Admin | List and create team members (supports multi-division assignment) |
| **Organization** | `PATCH /api/v1/users/:id` | Admin | Update user role, active status, or assigned divisions |
| **Settings** | `GET / PUT /api/v1/settings/llm` | Admin | View (masked) and update OpenAI-compatible LLM configuration |
| **Documents** | `GET / POST /api/v1/documents` | Admin | List and upload SOP documents (`.pdf`, `.docx`, `.txt`, `.md`) |
| **Documents** | `PATCH / DELETE /api/v1/documents/:id` | Admin | Update document metadata/status or delete document and its S3 object |
| **Copilot** | `POST /api/v1/chat/ask` | Auth | Ask Copilot a question (returns grounded answer and verified citations) |
| **Copilot** | `GET /api/v1/chat/sessions` | Auth | Paginated list of the caller's chat sessions |
| **Copilot** | `GET /api/v1/chat/sessions/:id/messages` | Auth | Message history for a specific chat session |
| **Copilot** | `GET /api/v1/chunks/:id` | Auth | Retrieve authentic source chunk text for citation preview (RBAC-enforced) |
