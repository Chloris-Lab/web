# frontend

SvelteKit chat application (strict TypeScript, Tailwind 4, Bun), targeting Cloudflare Workers (`@sveltejs/adapter-cloudflare`).

```sh
bun install
bun run dev          # dev server
bun run build        # production build (adapter-cloudflare)
bun run check        # svelte-check
bun run lint         # prettier + eslint
bun run test         # vitest
bun run format       # prettier --write
```

The API is reached via `PUBLIC_API_BASE_URL` (default `http://localhost:8080`). Conversations are persisted in `localStorage` (key `petal:conversations`, version `petal:schema-version`).

See the root README for the SSE contract and backend variables.
