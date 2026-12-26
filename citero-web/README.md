# Citero Web (`citero-web`)

Frontend workspace application for **Citero — Internal AI Knowledge Base & SOP Copilot**, built with **SvelteKit 3**, **Svelte 5 (Runes)**, **Tailwind CSS v4**, and **Bun**.

---

## Tech Stack & Conventions

- **Framework:** SvelteKit 3 (`@sveltejs/kit`) + Svelte 5 (`runes: true` enforced project-wide)
- **Language:** TypeScript (strict mode + type-checked ESLint)
- **Application UI Language:** **English** across all screens, labels, validation feedback, empty states, and notifications
- **Styling:** Tailwind CSS v4 (`@tailwindcss/vite`, `@tailwindcss/forms`, `@tailwindcss/typography`)
- **Design System:** **Emerald & Cream** (`#F7F5EF` Soft Cream canvas, `#F5F0E6` Warm Cream surface, `#0B6E4F` Deep Emerald brand accent, `#C6A15B` Warm Gold secondary accent)
- **Security:** 100% Zero-XSS rendering (structured AST answer blocks and whitespace-tolerant `<mark>` citation quote highlighting without raw `{@html}`)

---

## Prerequisites

1. **Bun** (`1.2+` recommended)
2. **`citero-api`** running locally (defaults to `http://localhost:8080`, optionally with `AI_MOCK_MODE=true` for standalone frontend + API testing)

---

## Setup & Running Locally

### 1. Install Dependencies

```bash
bun install
```

### 2. Configure Environment Variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Available public environment variable (declared in `src/env.ts`):

- `PUBLIC_API_BASE_URL` — Base URL of `citero-api` without `/api/v1` (defaults to `http://localhost:8080`).

### 3. Start the Development Server

```bash
bun run dev
```

Open `http://localhost:5173` in your browser.

---

## Running with Docker Compose

```bash
cp .env.example .env
docker compose up -d --build
```

Open `http://localhost:5173` in your browser.

Notes:
- `PUBLIC_API_BASE_URL` defaults to `http://localhost:8080` and is passed at build time and runtime from `.env`.
- If you change `PUBLIC_API_BASE_URL` in `.env`, rebuild the image with `docker compose up -d --build`.

---

## Quality Checks & Production Build

```bash
# Format files with Prettier
bun run format

# Run SvelteKit sync and TypeScript / Svelte diagnostics
bun run check

# Run Prettier check and type-checked ESLint
bun run lint

# Build production bundle
bun run build

# Preview production build locally
bun run preview
```

---

## Routes & Role Guards

| Route              | Access                  | Purpose                                                                                                                                   |
| :----------------- | :---------------------- | :---------------------------------------------------------------------------------------------------------------------------------------- |
| `/`                | Public                  | Hydrates session and redirects to `/copilot` (authenticated) or `/login` (guest)                                                          |
| `/login`           | Public                  | Organization workspace sign-in (`organization_slug`, `email`, `password`) with `429` lockout countdown                                    |
| `/register`        | Public                  | New organization onboarding and initial Admin account creation                                                                            |
| `/copilot`         | Auth (`staff`, `admin`) | Ask SOP Copilot workspace, role-aware LLM configuration banner, grounded vs. safe-fallback cards, and Citation Preview Drawer             |
| `/admin/documents` | Admin Only              | Upload SOP files (`.pdf`, `.docx`, `.txt`, `.md` up to 20 MB), filter/publish/edit/delete, and automatic 3-second indexing status polling |
| `/admin/team`      | Admin Only              | Create company divisions and manage single- or multi-division team members with anti-self-lockout safeguards                              |
| `/admin/settings`  | Admin Only              | Configure OpenAI-compatible provider `Base URL`, encrypted `API Key` (masked display), `Model Name`, `Temperature`, and `Max Tokens`      |
