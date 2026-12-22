# Backend Execution Plan — `citero-api` (Go + Gin + GORM + Goose)

Dokumen ini memecah pengerjaan repository **`citero-api`** menjadi **8 langkah bertahap**. Setiap langkah berdiri rapi dan bisa langsung diuji (`go build` / `go test` / uji endpoint) sebelum lanjut ke langkah berikutnya.

Mengacu pada:
- [architecture_design.md](file:///Users/macbookprom12020/Documents/Personal/citero/architecture_design.md)
- [api_contract.md](file:///Users/macbookprom12020/Documents/Personal/citero/api_contract.md)
- [ai_rag_spec.md](file:///Users/macbookprom12020/Documents/Personal/citero/ai_rag_spec.md)

---

### Step 1 — Dependencies, Config, Koneksi Database & Server Skeleton
Menyiapkan kerangka dasar server agar bisa menyala dan terhubung ke PostgreSQL.
- Install dependency utama (`gin`, `gorm`, `postgres driver`, `pgvector-go`, `goose/v3`, `jwt/v5`, `bcrypt`, `godotenv`, `aws-sdk-go-v2/service/s3`).
- Buat `.env.example` dan `internal/config` untuk memuat & memvalidasi environment variables.
- Buat `internal/database` untuk inisialisasi koneksi GORM (tanpa `AutoMigrate`).
- Buat `internal/httpx` untuk helper response JSON dan *standard error envelope* sesuai kontrak API.
- Buat `cmd/server/main.go` dengan setup router Gin, CORS middleware, dan endpoint `GET /health`.
- **Target selesai:** Server bisa dijalankan dan `GET /health` merespons `200 OK` beserta status koneksi DB.

---

### Step 2 — Versioned SQL Migrations (`goose`)
Membangun seluruh skema database PostgreSQL + `pgvector` sebagai *single source of truth*.
- Buat file migrasi SQL berurutan di folder `migrations/` (`-- +goose Up` & `-- +goose Down`):
  1. Ekstensi `pgcrypto` dan `vector`.
  2. Tabel `organizations`, `users`, `divisions`, dan `user_divisions`.
  3. Tabel `documents` dan `document_chunks` (`vector(1536)`).
  4. Tabel `chat_sessions`, `chat_messages`, `query_audit_logs`, dan `organization_llm_settings`.
  5. Seluruh index RBAC dan HNSW index untuk pencarian vektor.
- Sediakan command migrasi (misal `cmd/migrate/main.go` atau `Makefile`) untuk menjalankan `up`, `down`, dan `status`.
- **Target selesai:** Migrasi `up` dan `down` berjalan bersih di PostgreSQL lokal.

---

### Step 3 — Utilitas Keamanan (`internal/crypto` & Auth Helpers)
Menyiapkan fondasi kriptografi sebelum masuk ke fitur bisnis.
- Implementasi enkripsi & dekripsi **AES-256-GCM** di `internal/crypto` untuk mengamankan API key LLM di database, ditambah helper *masking* (`sk-or-••••1234`).
- Implementasi helper hashing password (`bcrypt`) serta pembuatan & validasi token **JWT** (`sub`, `org_id`, `role`).
- **Target selesai:** Unit test untuk enkripsi/dekripsi, masking key, password hash, dan JWT lulus.

---

### Step 4 — Modul Auth & Middleware RBAC (`internal/auth`)
Menangani onboarding organisasi, login, dan penjagaan hak akses di setiap request.
- Definisi struct GORM untuk `Organization`, `User`, dan `Division`.
- Middleware `RequireAuth` (validasi JWT + baca fresh `is_active` dan `division_ids` dari PostgreSQL) serta `RequireAdmin`.
- Implementasi endpoint:
  - `POST /api/v1/auth/register-org` (transaksi pembuatan organisasi + akun Admin pertama)
  - `POST /api/v1/auth/login`
  - `GET /api/v1/me` (termasuk flag `llm_configured`)
- **Target selesai:** Alur register organisasi → login → cek `/api/v1/me` berjalan normal.

---

### Step 5 — Modul Organisasi: Divisi & Anggota Multi-Divisi (`internal/organization`)
Mengelola struktur tim internal dengan isolasi ketat per `organization_id`.
- Endpoint khusus Admin:
  - `GET /api/v1/divisions` dan `POST /api/v1/divisions`
  - `GET /api/v1/users` (pagination), `POST /api/v1/users`, dan `PATCH /api/v1/users/:id` (kelola peran, status aktif, serta relasi many-to-many `user_divisions` secara transaksional).
- **Target selesai:** Admin bisa membuat divisi & mengatur staf lintas beberapa divisi; staf biasa ditolak `403`; data antar organisasi tidak bisa saling diakses.

---

### Step 6 — Modul Pengaturan LLM Organisasi (`internal/settings`)
Menyimpan konfigurasi model OpenAI-compatible milik masing-masing organisasi di dalam aplikasi.
- Endpoint khusus Admin:
  - `GET /api/v1/settings/llm` (menampilkan konfigurasi + `api_key_masked`).
  - `PUT /api/v1/settings/llm` (validasi input, enkripsi `api_key`, dan pertahankan key lama jika `api_key` dikosongkan saat update).
- **Target selesai:** Konfigurasi LLM tersimpan terenkripsi dan tidak pernah membocorkan API key mentah di response API.

---

### Step 7 — S3 Storage, AI Client Interface & Manajemen Dokumen SOP (`internal/storage`, `internal/aiclient` & `internal/document`)
Menangani unggah file SOP ke S3, dan pipeline indexing ke tabel `document_chunks`.
- Buat wrapper client **S3 / S3-compatible** di `internal/storage` untuk upload & hapus objek terisolasi per prefix organisasi (`orgs/<org_id>/docs/<doc_id>.<ext>`).
- Buat interface `AIClient` di `internal/aiclient`:
  - **HTTP Client** ke layanan Mastra (`/internal/ingest`, `/internal/embed`, `/internal/ask` dengan header `X-Internal-API-Key`).
  - **Mock Client** (`AI_MOCK_MODE=true`) yang menghasilkan dummy embedding/jawaban agar seluruh API bisa diuji penuh bersama SvelteKit sebelum repo `citero-ai` dibangun.
- Validasi ekstensi file (`.pdf`, `.docx`, `.txt`, `.md`) & ukuran maks 20 MB.
- Endpoint khusus Admin:
  - `GET /api/v1/documents` (filter & pagination)
  - `POST /api/v1/documents` (upload ke S3 + simpan status `processing` + background indexing → simpan `document_chunks` → update `ready` / `failed`)
  - `PATCH /api/v1/documents/:id` dan `DELETE /api/v1/documents/:id` (hapus record, chunks, dan objek file di S3).
- **Target selesai:** Alur unggah dokumen sampai chunk tersimpan di DB (serta update/hapus dokumen) berjalan tuntas.

---

### Step 8 — Modul Tanya Copilot, `pgvector` Retrieval & Sitasi (`internal/chat`)
Menyelesaikan fitur inti Q&A internal dengan jaminan *zero leakage* dan validasi sitasi berlapis.
- Query `pgvector` pre-filtered di Go (mengunci `organization_id`, `status = 'published'`, `indexing_status = 'ready'`, aturan RBAC `staff` vs `admin` + `user_divisions`, dan `RAG_SIMILARITY_THRESHOLD`).
- Implementasi endpoint:
  - `POST /api/v1/chat/ask` (cek pengaturan LLM → embed query → `pgvector` search → *short-circuit* ke *safe fallback* jika 0 hasil → panggil `AIClient.Ask` → validasi *defense-in-depth* `chunk_id` + lengkapi metadata sitasi dari DB → simpan chat & `query_audit_logs`).
  - `GET /api/v1/chat/sessions` dan `GET /api/v1/chat/sessions/:id/messages`.
  - `GET /api/v1/chunks/:id` (cek RBAC dokumen induk; kembalikan `404` jika tidak punya akses).
- **Target selesai:** Seluruh endpoint di `api_contract.md` selesai 100%, teruji terhadap skenario kebocoran RBAC/multi-tenant, dan siap dihubungkan ke `citero-web`.
