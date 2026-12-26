# AGENTS.md — Context & Engineering Guidelines for `citero-api`

## Service Overview

`citero-api` is the core Go backend (Gin + GORM) for **Citero**, a multi-tenant SaaS *Internal AI Knowledge Base & SOP Copilot*. Within the three-service polyrepo architecture, this service acts as the primary gateway for the web frontend and enforces all authentication, tenant isolation, role- and division-based access control (RBAC), document lifecycle management, `pgvector` similarity retrieval, and security validation before and after communicating with the internal AI orchestrator service (Mastra).

---

## Current Codebase Capabilities

1. **Multi-Tenant Onboarding & Authentication:**
   - Transactional registration of a new organization workspace along with its initial Admin account.
   - HS256 JWT authentication hardened against timing-based user enumeration (constant-time dummy bcrypt fallback and uniform failure responses) paired with Redis-backed temporary login lockout after repeated failures.
   - Fresh database session hydration on every authenticated request, ensuring account deactivation, role changes, and division membership updates take effect immediately without waiting for token expiration.

2. **Multi-Division Team Management:**
   - Per-organization division management.
   - Team member lifecycle (`admin` and `staff` roles) supporting many-to-many division assignments per user, cross-tenant division validation, and self-lockout protection so an Admin cannot deactivate or demote their own account.

3. **Per-Organization LLM Configuration:**
   - Each organization configures its own OpenAI-compatible LLM provider (*base URL*, *API key*, model name, *temperature*, and *max tokens*) from within the application.
   - API keys are encrypted at rest with AES-256-GCM using a key-version prefix (`v1:`) for future key rotation and are always masked when returned to clients.
   - Base URLs undergo strict SSRF and DNS-rebinding validation (blocking loopback, RFC1918 private networks, CGNAT, link-local/cloud metadata ranges, IPv4-mapped IPv6 bypasses, internal hostnames, and non-HTTPS schemes in production) both on save and immediately prior to use.

4. **SOP Document Management & Asynchronous Indexing:**
   - Document upload supporting PDF, DOCX, TXT, and Markdown with content-signature inspection (magic bytes and UTF-8 validation), server-enforced MIME types, and tenant-isolated object keys in S3-compatible object storage.
   - Background extraction and vector embedding (`1536` dimensions) tracking indexing status (`processing`, `ready`, `failed`), supporting both a deterministic mock AI mode for standalone development and an internal HTTP client to the Mastra AI service.

5. **Copilot Q&A (Grounded RAG) & Verbatim Citations:**
   - Semantic vector search via `pgvector` applying strict tenant isolation, publication/readiness state checks, and RBAC filtering **before** any context reaches the LLM.
   - Anti-hallucination short-circuiting: when zero authorized chunks pass the similarity threshold, the backend immediately returns a safe fallback response without invoking the LLM.
   - Post-LLM defense-in-depth verification: strips unrecognized chunk references, verifies that returned citation quotes exist as substrings of the authentic source chunk (replacing fabricated quotes with authentic excerpts), enforces a citation gate, and enriches citation labels directly from PostgreSQL metadata.
   - Paginated chat session history, query audit logging with latency tracking, and RBAC-enforced source chunk retrieval for citation previews.

6. **Traffic Protection & Server Hardening:**
   - Atomic Lua-based Redis rate limiting per IP, per user, and per-organization daily AI processing quotas.
   - Global JSON request body size limits, explicit HTTP server read/write/idle timeouts, standard security response headers, configurable trusted proxy handling, and startup guards that reject placeholder secrets or mock flags in production.

---

## Mandatory Engineering Conventions

- **Pure ORM Queries (No Raw SQL):**
  All database reads and writes must use GORM model structs, associations (`Preload`, `InnerJoins`), and `Scopes`. Never introduce raw SQL strings or untyped table-name strings.
- **Versioned Migrations Only (No AutoMigrate):**
  Every schema or index change must be authored as a reversible versioned migration (`goose` *Up* and *Down*). Never enable GORM `AutoMigrate`, and always ensure foreign-key columns are indexed.
- **Modular Service Decomposition:**
  Keep modules concise and readable by separating service interfaces/contracts, primary domain orchestration flows, and validation/transformation helpers rather than concentrating all logic into a single monolithic service implementation.
- **Zero-Leakage Authorization Invariant:**
  The external AI service is stateless and must never make authorization decisions. Every document or chunk query must lock the caller's organization ID, require published and ready state, and enforce role boundaries (`all_staff`, `division_only` matching the caller's active divisions, and `manager_only` restricted to Admins). Unauthorized or cross-tenant resource lookups must respond as not found so restricted data existence is never disclosed.
- **Never Trust Unverified LLM Output:**
  Every cited chunk identifier, document title, version, page/section label, and quoted excerpt returned by the AI layer must be cross-checked and hydrated against trusted database records before persistence or delivery.
- **Consistent API Envelope & Deterministic Testing:**
  Maintain the uniform JSON error envelope across all endpoints. Accompany every feature or security change with deterministic unit tests that do not rely on external network sockets, and verify clean builds, `go vet`, and full test execution before finishing.
