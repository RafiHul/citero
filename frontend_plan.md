# Frontend Execution Plan — `citero-web` (SvelteKit + Svelte 5 Runes + Tailwind CSS v4)

Dokumen ini memecah pengerjaan repository **`citero-web`** menjadi **7 langkah bertahap**. Setiap langkah berdiri rapi, mengikuti mode **Svelte 5 Runes** (`$state`, `$derived`, `$effect`, `$props`), dan dapat langsung diverifikasi (`bun run check` / `bun run lint` / uji UI) sebelum lanjut ke langkah berikutnya.

Mengacu pada:
- [prd_tahap_1_mvp.md](file:///Users/macbookprom12020/Documents/Personal/citero/prd_tahap_1_mvp.md)
- [architecture_design.md](file:///Users/macbookprom12020/Documents/Personal/citero/architecture_design.md)
- [api_contract.md](file:///Users/macbookprom12020/Documents/Personal/citero/api_contract.md)
- [ui_flow_spec.md](file:///Users/macbookprom12020/Documents/Personal/citero/ui_flow_spec.md)

---

### Step 1 — Konfigurasi Environment, Types, API Client & Komponen Primitif UI
Menyiapkan fondasi komunikasi ke `citero-api` dan komponen dasar antarmuka agar tidak ada duplikasi logika di tiap halaman.
- Buat `.env.example` (`PUBLIC_API_BASE_URL=http://localhost:8080`).
- Definisikan TypeScript types di `src/lib/types/` yang selaras 100% dengan [api_contract.md](file:///Users/macbookprom12020/Documents/Personal/citero/api_contract.md) (DTO Auth, Divisi, User, Settings LLM, Dokumen, Chat/Sitasi, Pagination `meta`, serta `ErrorEnvelope` termasuk `VALIDATION_ERROR`, `LLM_NOT_CONFIGURED`, `PAYLOAD_TOO_LARGE`, dan `TOO_MANY_REQUESTS` + `retry_after_seconds`).
- Buat API client modular di `src/lib/api/` (`client.ts`, `auth.ts`, `organization.ts`, `settings.ts`, `documents.ts`, `chat.ts`) yang otomatis menyertakan header `Authorization: Bearer <token>`, mendukung payload JSON maupun `FormData` upload, dan menangani respons `401` (auto-clear sesi).
- Siapkan desain dasar di `src/routes/layout.css` dan komponen UI primitif yang sering dipakai ulang (Toast notification store, Modal, Drawer, Badge, Spinner/Empty state).
- **Target selesai:** Seluruh modul `types`, `api`, dan komponen dasar lulus `bun run check` & `bun run lint`.

---

### Step 2 — Auth State (Svelte 5 Runes), Route Guards & Halaman `/login` + `/register`
Menangani siklus sesi pengguna, proteksi akses halaman berdasarkan peran, dan onboarding organisasi baru.
- Buat state autentikasi reaktif berbasis Svelte 5 Runes (`src/lib/state/auth.svelte.ts`) untuk menyimpan token, memuat profil terbaru dari `GET /api/v1/me` (`user`, `divisions`, `organization.llm_configured`), serta aksi `login`, `registerOrg`, `refreshMe`, dan `logout`.
- Implementasi *route guards*:
  - `/` mengarahkan otomatis ke `/copilot` (jika login) atau `/login` (jika belum).
  - Belum login mengakses `/copilot` atau `/admin/*` → *redirect* ke `/login`.
  - Peran `staff` mengakses `/admin/*` → *redirect* ke `/copilot`.
- Bangun halaman `/login` (`organization_slug`, `email`, `password`) dengan feedback error jelas untuk `401` maupun `429` (*login lockout* beserta info waktu tunggu).
- Bangun halaman `/register` (`Nama Organisasi`, `Slug Organisasi` auto-generate dari nama & tetap bisa diedit, `Nama Admin`, `Email`, `Password` dengan panduan minimal 10 karakter kombinasi huruf dan angka/simbol).
- **Target selesai:** Alur registrasi organisasi → masuk `/copilot`, logout → `/login`, login kembali, dan pemblokiran `/admin/*` bagi staf berjalan lancar.

---

### Step 3 — Authenticated App Shell & Sidebar Riwayat Chat
Membangun kerangka navigasi utama untuk seluruh layar setelah pengguna masuk.
- Buat grup layout terproteksi `src/routes/(app)/+layout.svelte` dengan **Sidebar Kiri** (*collapsible drawer* di mobile, tetap di desktop):
  - **Header:** Identitas Citero + Nama Organisasi aktif.
  - **Aksi Utama:** Tombol `+ Chat Baru` untuk memulai percakapan kosong di `/copilot`.
  - **Riwayat Chat:** Memuat daftar sesi dari `GET /api/v1/chat/sessions` (menyorot sesi yang sedang dibuka dan mendukung pemuatan halaman berikutnya jika sesi banyak).
  - **Menu Admin** (*hanya tampil jika `user.role === 'admin'`*): navigasi ke `/admin/documents`, `/admin/team`, dan `/admin/settings`.
  - **Footer Profil:** Nama pengguna, badge peran (`Admin` / `Staff`), daftar badge divisi, dan tombol `Logout`.
- **Target selesai:** Shell aplikasi responsif di desktop & mobile, visibilitas menu mengikuti peran pengguna, dan daftar sesi chat tersinkronisasi.

---

### Step 4 — Halaman Admin: Pengaturan LLM Copilot (`/admin/settings`)
Dibangun lebih awal pada grup Admin agar konfigurasi LLM dapat langsung diaktifkan sebelum menguji chat Copilot.
- Tampilkan status badge header: `Terkonfigurasi` (hijau) atau `Belum Dikonfigurasi` (kuning).
- Implementasi form `GET` & `PUT /api/v1/settings/llm`:
  - `Base URL` (placeholder `https://openrouter.ai/api/v1`, menampilkan pesan error per field apabila ditolak validasi anti-SSRF).
  - `API Key` (input bertipe password dengan toggle tampil/sembunyi; menampilkan placeholder `api_key_masked` seperti `sk-or-••••1234` saat sudah diatur serta keterangan *"Kosongkan jika tidak ingin mengganti API Key"*).
  - `Model Name` (placeholder `openai/gpt-4o-mini`).
  - *Pengaturan Lanjutan* (*collapsible*): `Temperature` (default `0.1`) dan `Max Tokens` (default `1024`).
- Panggil `refreshMe()` setelah penyimpanan berhasil agar flag `organization.llm_configured` langsung ter-update di seluruh UI, disertai notifikasi toast.
- **Target selesai:** Admin dapat mengatur dan memperbarui model LLM organisasi (termasuk update parsial tanpa mengisi ulang API key).

---

### Step 5 — Halaman Admin: Manajemen Divisi & Anggota Multi-Divisi (`/admin/team`)
Mengelola struktur divisi perusahaan dan penugasan anggota tim lintas divisi.
- **Bagian Divisi:** Menampilkan daftar chip divisi (`GET /api/v1/divisions`) + form inline tambah divisi (`POST /api/v1/divisions` beserta penanganan `409 CONFLICT` bila nama divisi duplikat).
- **Bagian Anggota Tim:**
  - Tabel anggota berpaginasi (`GET /api/v1/users`) yang menampilkan Nama, Email, badge Peran, seluruh badge Divisi anggota, status `Aktif`/`Nonaktif`, dan tombol `Edit`.
  - Modal **Tambah Anggota** (`POST /api/v1/users`): form Nama, Email, Password, Peran, dan **Multi-select Checkbox Divisi**.
  - Modal **Edit Anggota** (`PATCH /api/v1/users/:id`): ubah Nama, Peran, status Aktif/Nonaktif, dan daftar divisi (mengunci opsi penurunan peran/penonaktifan pada akun diri sendiri agar selaras dengan aturan *anti self-lockout*).
- **Target selesai:** Admin dapat menambah divisi serta membuat dan mengubah anggota tim dengan satu atau banyak divisi sekaligus.

---

### Step 6 — Halaman Admin: Manajemen Dokumen SOP & Auto-Polling Indexing (`/admin/documents`)
Mengelola siklus hidup dokumen SOP dari unggah ke S3, pemantauan ekstraksi vektor, hingga publikasi.
- Toolbar tombol `+ Unggah SOP` dan filter (`Status`, `Hak Akses`, `Divisi`).
- Tabel dokumen berpaginasi (`GET /api/v1/documents`):
  - Kolom Judul & Nama File, Versi, Divisi, badge warna Hak Akses, kontrol ubah status cepat `Draft` ↔ `Published` (`PATCH`), badge Status Indexing (`Processing`, `Ready`, `Failed`), serta aksi **Edit Metadata** dan **Hapus**.
  - **Auto-Polling Indexing:** Melakukan *polling* ringan tiap 3 detik secara otomatis hanya selama masih ada dokumen berstatus `processing`, dan menghentikannya begitu semua selesai atau pengguna berpindah halaman.
  - **Detail Error (`failed`):** Menampilkan pesan `indexing_error` (misal PDF scan tanpa lapisan teks) secara jelas pada baris dokumen yang gagal.
- Modal **Unggah SOP** (`POST /api/v1/documents`): *dropzone* file dengan validasi ekstensi (`.pdf`, `.docx`, `.txt`, `.md`) & ukuran maks 20 MB di sisi klien, input metadata, serta dropdown `Divisi` yang muncul dan wajib diisi saat `Hak Akses === 'division_only'`.
- Modal **Edit Metadata** (`PATCH`) dan Modal **Konfirmasi Hapus** (`DELETE`).
- **Target selesai:** Alur unggah dokumen → *polling* otomatis hingga `ready`/`failed` → ubah status `Published` → edit/hapus dokumen berfungsi penuh.

---

### Step 7 — Halaman Utama: Tanya Copilot & Citation Preview Drawer (`/copilot`)
Menyelesaikan antarmuka kerja utama bagi Staf Operasional/CS dan Admin dengan jaminan keamanan render (*zero-XSS*).
- **Banner Konfigurasi LLM (`organization.llm_configured === false`):**
  - Untuk `Admin`: Banner peringatan dengan tombol langsung menuju `/admin/settings`.
  - Untuk `Staff`: Banner informasi agar menghubungi Admin, sementara form input pertanyaan dinonaktifkan.
- **Area Chat & Empty State:**
  - Sapaan awal dengan tombol contoh pertanyaan SOP cepat pada sesi baru, atau pemuatan histori pesan dari `GET /api/v1/chat/sessions/:id/messages`.
  - Indikator *loading* (*"Mencari di dokumen SOP..."*) dengan penguncian tombol kirim untuk mencegah *double-submit*, serta sinkronisasi sesi baru ke daftar riwayat sidebar.
- **Tampilan Jawaban & Keamanan Render (Zero-XSS):**
  - **Mode Grounded (`is_grounded: true`):** Memformat paragraf dan daftar poin/langkah bernomor menggunakan elemen Svelte yang aman (tanpa merender `{@html}` mentah dari output LLM), dilengkapi daftar **Badge Sitasi** yang bisa diklik (misal `SOP Layanan Pasien v2.0 • Hal. 4`).
  - **Mode Safe Fallback (`is_grounded: false`):** Kartu bernuansa netral/peringatan lembut tanpa sitasi agar staf langsung tahu jawaban tidak ditemukan di SOP yang dapat ia akses.
- **Citation Preview Drawer (Panel Samping Kanan di Desktop / Modal Drawer di Mobile):**
  - Saat badge sitasi diklik, memanggil `GET /api/v1/chunks/:id` (dengan *skeleton loading*).
  - Menampilkan Judul Dokumen, Versi, lokasi Halaman/Bagian, dan teks lengkap chunk dengan penyorotan (*highlight* `<mark>` berbasis pemisahan teks aman bebas XSS) pada bagian kutipan `quote`.
- **Target selesai:** Seluruh fitur `/copilot` dan Citation Preview Drawer berjalan mulus, serta `bun run check`, `bun run lint`, dan `bun run build` lulus 100% tanpa error.
