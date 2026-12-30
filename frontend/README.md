# Petal Web Frontend

Petal Web Frontend is the chat interface for Petal models: a dark-only SvelteKit app with streaming responses, local conversation history and a model selector.

## Branding

### Color Reference

| Color | Hex                                                                 | TailwindCSS  |
| ----- | ------------------------------------------------------------------- | ------------ |
| Petal | ![#f9da10](https://dummyimage.com/10/f9da10/white?text=+) `#f9da10` | `-petal`   |
| Black | ![#000000](https://dummyimage.com/10/000000/white?text=+) `#000000` | `-black`   |
| White | ![#ffffff](https://dummyimage.com/10/ffffff/white?text=+) `#ffffff` | `-white` |

Grays and surfaces use hex values directly in the code (`bg-[#141414]`, `border-[#262626]`, `text-[#b3b3b3]`). Petal is the only named color (`--petal`, `bg-petal` / `text-petal` / `border-petal`).

### Fonts

| Font              | Usage                                    |
| ----------------- | ---------------------------------------- |
| Inter Variable    | Body text (UI, paragraphs, general copy) |
| Fraunces Variable | Display font for headings and large type |

## Tech Stack

- SvelteKit + Svelte 5 (runes), strict TypeScript
- Tailwind CSS (v4, CSS-first) + shadcn-svelte + bits-ui
- GSAP and Motion
- `marked` + DOMPurify for markdown answers
- `@lucide/svelte` icons
- Bun
- `@sveltejs/adapter-cloudflare` (Cloudflare Workers)

## Pages

`/` — Chat home with an animated backdrop (GradientBlinds), a prompt bar with model selector, streaming messages and a sidebar listing conversations.

The UI is client-rendered (`ssr = false` in `src/routes/+layout.ts`). Conversations live only in the browser's `localStorage`:

| Key                    | Content                               |
| ---------------------- | ------------------------------------- |
| `petal:conversations`  | `{"version":1,"conversations":[...]}` |
| `petal:schema-version` | Schema version as a string (`1`)      |

If `localStorage` is unavailable, the app falls back to a non-persistent in-memory store.

## Run Locally

Prerequisites: Bun installed, and the backend running (default `http://localhost:8080`):

```sh
cd backend
INFERENCE_PROVIDER=fake go run .
```

Clone the project

```sh
git clone https://github.com/GautierPicon/web.git
```

Go to the project directory

```sh
cd web/frontend
```

Install dependencies

```sh
bun install
```

Start dev server

```sh
bun run dev        # server starts at http://localhost:5173
```

## Configuration

The API base URL is read from `PUBLIC_API_BASE_URL` (default `http://localhost:8080`). Copy `.env.example` to `.env` and fill in:

- `PUBLIC_API_BASE_URL` — base URL of the Go backend (e.g. `http://localhost:8080`)

The variable is inlined at build time, so it must also be set in the deployment build environment. It can also be injected at runtime as `globalThis.__PETAL_API_BASE__`.

The frontend loads models from `GET /api/models` and streams chat over `POST /api/chat` (SSE: `start` → `delta`… → `done`, or a single `error`). Without `INFERENCE_PROVIDER=fake`, the API emits `not_configured` and the UI displays it cleanly.

## Checks

```sh
bun run build      # production build (Cloudflare Workers)
bun run check      # type-check with svelte-check
bun run lint       # prettier --check + eslint
bun run test       # vitest
bun run format     # format with prettier
```

See the [root README](../README.md) for the SSE contract and backend variables, and the [documentation](https://github.com/Chloris-Lab/Documentation/blob/main/web/frontend.md) for architecture details.
