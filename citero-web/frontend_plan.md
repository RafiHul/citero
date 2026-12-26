# Frontend Execution Plan — `citero-web` (SvelteKit 3 + Svelte 5 Runes + Tailwind CSS v4)

This plan breaks down the implementation of **`citero-web`** into **7 sequential, verifiable steps**. Every step uses **Svelte 5 Runes** (`$state`, `$derived`, `$effect`, `$props`), adheres strictly to the **Emerald & Cream** design system (`#F7F5EF`, `#F5F0E6`, `#0B6E4F`, `#C6A15B`), uses **English** for all user-facing UI copy, and passes `bun run check` and `bun run lint` before moving forward.

---

### Step 1 — Environment Config, Types, API Client & Core UI Primitives

Establish typed communication with `citero-api`, design system tokens, and reusable accessible UI primitives.

- Create `.env.example` and `src/env.ts` (`PUBLIC_API_BASE_URL` defaulting to `http://localhost:8080`).
- Define strict TypeScript DTOs and error envelope contracts in `src/lib/types/` (`VALIDATION_ERROR`, `LLM_NOT_CONFIGURED`, `PAYLOAD_TOO_LARGE`, `TOO_MANY_REQUESTS` with `retry_after_seconds`, and pagination `meta`).
- Build modular domain API clients in `src/lib/api/` (`client.ts`, `auth.ts`, `organization.ts`, `settings.ts`, `documents.ts`, `chat.ts`) with automatic `Authorization: Bearer` injection, JSON and `FormData` support, and `401` session reset hooks.
- Configure **Emerald & Cream** `@theme` tokens in `src/routes/layout.css` and build core primitives (`ToastViewport`, `Badge`, `Spinner`, native `<dialog>` `Modal` and `Drawer`, `EmptyState`).
- **Completion target:** All types, API modules, and primitives pass `bun run check` and `bun run lint`.

---

### Step 2 — Auth State (Svelte 5 Runes), Route Guards & `/login` + `/register`

Handle user session lifecycle, role-based route protection, and new workspace onboarding in English.

- Build reactive auth state (`src/lib/state/auth.svelte.ts`) storing the session token, hydrating fresh profile data from `GET /api/v1/me` (`user`, `divisions`, `organization.llm_configured`), and exposing `login`, `registerOrg`, `refreshMe`, and `logout`.
- Implement route guards:
  - `/` redirects to `/copilot` when authenticated or `/login` otherwise.
  - Unauthenticated visits to `/copilot` or `/admin/*` redirect to `/login`.
  - `staff` users visiting `/admin/*` redirect to `/copilot`.
- Build `/login` (`organization_slug`, `email`, `password`) with inline field errors and a live countdown timer when `429 TOO_MANY_REQUESTS` login lockout triggers.
- Build `/register` (`Organization Name`, auto-generated editable `Workspace Slug`, `Admin Full Name`, `Admin Work Email`, and `Password` with live 10+ character and character-mix indicators).
- **Completion target:** Register workspace → enter `/copilot`, sign out → `/login`, sign back in, and verify admin guard redirects.

---

### Step 3 — Authenticated App Shell & Chat History Sidebar

Build the persistent workspace navigation frame for all authenticated screens.

- Implement `src/routes/(app)/+layout.svelte` with a responsive **Left Sidebar** (`cream-surface` `#F5F0E6`, collapsible drawer on mobile, fixed rail on desktop):
  - **Header:** Citero brand mark and active Organization name/slug.
  - **Primary Action:** `+ New Chat` button resetting the active conversation in `/copilot`.
  - **Chat History:** Paginated session list from `GET /api/v1/chat/sessions` with active session highlighting and load-more support.
  - **Admin Navigation** (_rendered only when `user.role === 'admin'`_): links to `/admin/documents`, `/admin/team`, and `/admin/settings`.
  - **Profile Footer:** User name, role badge (`Admin` / `Staff`), assigned division badges, and `Sign out` action.
- **Completion target:** Responsive shell across desktop and mobile, role-aware navigation, and reactive session list synchronization.

---

### Step 4 — Admin: Organization LLM Settings (`/admin/settings`)

Allow Admins to configure and update the organization's OpenAI-compatible LLM provider before testing Copilot chat.

- Header status badge: `Configured` (emerald) or `Not Configured` (gold).
- Form backed by `GET` and `PUT /api/v1/settings/llm`:
  - `Base URL` (placeholder `https://openrouter.ai/api/v1`, surfacing field-level SSRF validation errors clearly).
  - `API Key` (password input with show/hide toggle; displays `api_key_masked` placeholder such as `sk-or-••••1234` when already configured with helper note _"Leave blank to keep the existing API key"_).
  - `Model Name` (placeholder `openai/gpt-4o-mini`).
  - Collapsible _Advanced Parameters_: `Temperature` (default `0.1`) and `Max Tokens` (default `1024`).
- Refresh `authState.refreshMe()` on save so `organization.llm_configured` updates immediately across the app, paired with a success toast.
- **Completion target:** Full and partial LLM configuration updates work without ever exposing raw API keys.

---

### Step 5 — Admin: Divisions & Multi-Division Team Management (`/admin/team`)

Manage company divisions and assign team members across one or multiple divisions.

- **Divisions Section:** Division chips from `GET /api/v1/divisions` + inline create form (`POST /api/v1/divisions` with `409 CONFLICT` duplicate handling).
- **Team Members Section:**
  - Paginated table (`GET /api/v1/users`) displaying Name, Email, Role badge, all assigned Division badges, `Active` / `Inactive` status, and `Edit` button.
  - **Add Member Modal** (`POST /api/v1/users`): Name, Email, Password (10+ char policy), Role, and **Multi-select Division Checkboxes**.
  - **Edit Member Modal** (`PATCH /api/v1/users/:id`): Update Name, Role, Active status, and multi-division assignments (disabling self-demotion and self-deactivation on the caller's own row to match backend anti-lockout rules).
- **Completion target:** Admins can create divisions and manage single- or multi-division team members cleanly.

---

### Step 6 — Admin: SOP Document Management & Indexing Polling (`/admin/documents`)

Manage the full SOP document lifecycle from S3 upload and vector indexing status to publication.

- Toolbar with `+ Upload SOP` button and filters (`Status`, `Access Level`, `Division`).
- Paginated documents table (`GET /api/v1/documents`):
  - Columns for Title & File Name/Type, Version, Division, Access Level badge, quick `Draft` ↔ `Published` status toggle (`PATCH`), Indexing Status badge (`Processing`, `Ready`, `Failed`), and **Edit** / **Delete** actions.
  - **Automatic Indexing Polling:** Polls `GET /api/v1/documents` every 3 seconds automatically while at least one visible document is `processing`, stopping cleanly once all settle or on page teardown.
  - **Failure Details (`failed`):** Displays `indexing_error` clearly (e.g., scanned PDF without text layer).
- **Upload SOP Modal** (`POST /api/v1/documents`): client-validated file dropzone (`.pdf`, `.docx`, `.txt`, `.md`, max 20 MB), metadata fields, and conditional **Division** selector (_shown and required_ when `access_level === 'division_only'`).
- **Edit Metadata Modal** (`PATCH`) and **Delete Confirmation Modal** (`DELETE`).
- **Completion target:** Upload → automatic polling to `ready`/`failed` → publish → edit/delete lifecycle works end-to-end.

---

### Step 7 — Main Workspace: Ask Copilot & Citation Preview Drawer (`/copilot`)

Deliver the daily Q&A workspace for Staff and Admins with strict zero-XSS rendering.

- **LLM Configuration Banner (`organization.llm_configured === false`):**
  - `Admin`: Actionable warning banner linking directly to `/admin/settings`.
  - `Staff`: Informational banner instructing staff to contact their Admin, disabling the prompt input until configured.
- **Conversation Area & Empty State:**
  - Clean empty state with clickable starter SOP prompts for new sessions, or message history loaded via `GET /api/v1/chat/sessions/:id/messages`.
  - Clear loading state (_"Searching official SOPs..."_) preventing duplicate submissions, automatically syncing newly created sessions into the sidebar history.
- **Grounded vs. Safe-Fallback Rendering (Zero-XSS):**
  - **Grounded (`is_grounded: true`):** Structured paragraphs, bullet lists, and numbered steps rendered via safe Svelte DOM nodes (never raw `{@html}`), followed by clickable emerald **Citation Badges** (e.g., `Patient Service SOP v2.0 • Page 4`).
  - **Safe Fallback (`is_grounded: false`):** Distinct warm-gold tinted caution card without citations so staff immediately recognize no authorized SOP covers the query.
- **Citation Preview Drawer:**
  - Clicking a citation badge fetches `GET /api/v1/chunks/:id` (with skeleton loading) and displays Document Title, Version, Page/Section location, and authentic source chunk text with XSS-safe `<mark>` highlighting on the verified `quote`.
- **Completion target:** Full `/copilot` and Citation Drawer workflows complete, with `bun run check`, `bun run lint`, and `bun run build` passing 100%.
