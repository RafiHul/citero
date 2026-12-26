# Citero

**Citero — Internal AI Knowledge Base & SOP Copilot**, organized as a monorepo with three services:

- `citero-api/` — Go + Gin + GORM + Goose + PostgreSQL (`pgvector`) + Redis + S3/MinIO
- `citero-ai/` — Mastra + TypeScript RAG, document ingestion, and strict-grounding Copilot service
- `citero-web/` — SvelteKit 3 + Svelte 5 + Tailwind CSS v4 frontend

---

## Local Development

Each service includes its own `Dockerfile`, `.dockerignore`, and `docker-compose.yml` for isolated local runs. See the respective `README.md` inside each directory:

- [citero-api/README.md](./citero-api/README.md)
- [citero-ai/README.md](./citero-ai/README.md)
- [citero-web/README.md](./citero-web/README.md)

---

## Production Deployment (VPS + Docker Compose + Caddy)

The root `docker-compose.prod.yml` orchestrates the full stack (`postgres`, `redis`, `minio`, `minio-init`, `migrate`, `ai`, `api`, `web`, and `caddy` with automatic HTTPS) on a single internal Docker network.

### 1. Prepare the VPS

Install Docker & Docker Compose on the VPS, create the app directory (e.g. `/opt/citero`), and configure `.env`:

```bash
mkdir -p /opt/citero
cd /opt/citero
cp .env.example .env
# Edit .env with strong production secrets, domain, and API keys
```

### 2. GitHub Actions CI/CD Setup

The workflow in `.github/workflows/deploy.yml` uses path filtering (`dorny/paths-filter`) so only changed services are built, pushed to `ghcr.io`, and restarted on the VPS.

Configure the following in **GitHub Repository Settings → Secrets and variables → Actions**:

**Variables:**
- `PUBLIC_API_BASE_URL` — Public HTTPS URL of your deployment (e.g. `https://citero.yourdomain.com`)
- `VPS_APP_DIR` — Target directory on the VPS (e.g. `/opt/citero`)

**Secrets:**
- `VPS_HOST` — VPS IP address or hostname
- `VPS_USER` — SSH user (with Docker permissions)
- `VPS_SSH_KEY` — Private SSH key for `VPS_USER`
- `VPS_PORT` — *(Optional)* SSH port, defaults to `22`
- `GHCR_TOKEN` — *(Optional)* Personal Access Token (`read:packages`) if the repo is private and the VPS needs persistent GHCR pull access

### 3. Initial Seed on VPS (Optional)

```bash
docker compose -f docker-compose.prod.yml run --rm api /app/seed
```
