# AGENTS.md — `citero-web` Context, Design System & Conventions

## Project Configuration

- **Language**: TypeScript
- **Application UI Language**: **English** (all user-facing copy, headings, form labels, placeholders, empty states, alerts, aria-labels, and toast notifications must be written in clear, natural English)
- **Framework**: SvelteKit 3 + Svelte 5 (`runes: true` enforced)
- **Styling**: Tailwind CSS v4 (`@tailwindcss/vite`)
- **Package Manager**: bun
- **Add-ons**: prettier, eslint, tailwindcss, ai-tools

---

## Design System — Emerald & Cream

All screens and components in `citero-web` strictly follow the **Emerald & Cream** four-color palette and **Operate / Read** product UI discipline (restrained, high-trust, high-contrast, zero visual clutter).

### Core Brand Palette

| Role                     | Name              | Hex       | RGB             | Primary Usage                                                                                      |
| :----------------------- | :---------------- | :-------- | :-------------- | :------------------------------------------------------------------------------------------------- |
| **Primary Canvas**       | Soft Cream        | `#F7F5EF` | `247, 245, 239` | App background, main workspace canvas                                                              |
| **Secondary Surface**    | Warm Cream        | `#F5F0E6` | `245, 240, 230` | Left sidebar, table headers, subtle containers, secondary controls                                 |
| **Primary Brand Accent** | Deep Emerald      | `#0B6E4F` | `11, 110, 79`   | Primary CTA buttons, active navigation state, focus rings, verified grounded citations             |
| **Secondary Accent**     | Warm Gold / Ochre | `#C6A15B` | `198, 161, 91`  | Quote `<mark>` highlights in citation previews, caution/ungrounded safe-fallback borders & accents |

### Derived Semantic & Contrast Tokens (Tailwind `@theme`)

To maintain WCAG AA contrast (`≥ 4.5:1` for body copy and controls) while staying harmonious with the warm cream and emerald world:

- **Canvas & Surfaces:** `cream-canvas` (`#F7F5EF`), `cream-surface` (`#F5F0E6`), elevated cards/dialogs (`#FFFFFF` or `#FCFBF8`), warm border `cream-border` (`#E4DDD0` — never cold blue-gray).
- **Typography Ink (Forest-Tinted Charcoal):** `ink-primary` (`#18221E`), `ink-secondary` (`#4E5A54`), `ink-muted` (`#6B7771`).
- **Emerald States:** `emerald-brand` (`#0B6E4F`), `emerald-brand-hover` (`#08563D`), `emerald-tint` (`#E6F2EE` surface with `#084C36` text).
- **Warm Gold States:** `gold-accent` (`#C6A15B`), `gold-tint` (`#F8F1E3` surface with `#5C4416` dark ochre text — never place white text directly on `#C6A15B`).
- **Danger / Destructive:** `rose-50` surface, `rose-200` border, `rose-900` text, `rose-700` destructive buttons.

### UI Craft & Code Rules

1. **English-Only Product Copy:** Every visible string, placeholder, aria attribute, validation hint, and status badge in the application must be written in crisp, operational English.
2. **Restrained Operate Aesthetic:** No gradient text, no decorative glassmorphism, no kickers/eyebrows above headings, and no one-sided colored left bars on cards/alerts (always use full borders + subtle surface tint).
3. **Declare Elevation Once:** Use a 1px `border-cream-border` on in-page cards/tables; reserve soft offset shadows exclusively for top-layer `<dialog>` modals and drawers.
4. **Authored SVG Icons Only:** Use consistent `1.75` stroke-width inline SVGs—never use emojis or Unicode symbols as UI icons.
5. **Svelte 5 Runes & Zero-XSS:** Always use `$state`, `$derived`, `$effect`, `$props`, `{@render ...}`, and `onclick`. Never render raw `{@html}` from LLM answers or citation quotes.
6. **Clean Code:** Keep files modular and self-documenting without unnecessary decorative comments, and ensure `bun run check` and `bun run lint` pass with zero errors or warnings.

---

You are able to use the Svelte MCP server, where you have access to comprehensive Svelte 5 and SvelteKit documentation. Here's how to use the available tools effectively:

## Available Svelte MCP Tools:

### 1. list-sections

Use this FIRST to discover all available documentation sections. Returns a structured list with titles, use_cases, and paths.
When asked about Svelte or SvelteKit topics, ALWAYS use this tool at the start of the chat to find relevant sections.

### 2. get-documentation

Retrieves full documentation content for specific sections. Accepts single or multiple sections.
After calling the list-sections tool, you MUST analyze the returned documentation sections (especially the use_cases field) and then use the get-documentation tool to fetch ALL documentation sections that are relevant for the user's task.

### 3. svelte-autofixer

Analyzes Svelte code and returns issues and suggestions.
You MUST use this tool whenever writing Svelte code before sending it to the user. Keep calling it until no issues or suggestions are returned.

### 4. playground-link

Generates a Svelte Playground link with the provided code.
After completing the code, ask the user if they want a playground link. Only call this tool after user confirmation and NEVER if code was written to files in their project.
