# Petal Web

Web interface for chatting with Petal 1 (`petal-1-150M`).

Two independent projects in a single git repository:

- `frontend/` — SvelteKit app (TypeScript, Tailwind 4, Bun), targeting Cloudflare Workers;
- `backend/` — Go API exposing chat over SSE streaming and routing to the inference provider.

Conversations stay in the browser's `localStorage`: no database or accounts in v1.

## Prerequisites

- [Bun](https://bun.sh) 1.4+
- Go 1.27 (backend, module name `github.com/GautierP/web/backend`)

## Running locally

Backend (from the service root, port 8080 by default):

```sh
cd backend
INFERENCE_PROVIDER=fake go run .        # test mode: simulated stream, no real generation
```

Frontend (Bun):

```sh
cd frontend
bun install
bun run dev   # http://localhost:5173
```

The backend's CORS allows `http://localhost:5173` by default.

## Checks

```sh
cd backend && go test ./... && go vet ./... && go build ./...
cd frontend && bun run check && bun run lint && bun run test && bun run build
```

## Environment variables

Backend (see `backend/.env.example`):

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | Listening port |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | Allowed origins, comma-separated |
| `INFERENCE_PROVIDER` | empty | `fake` for test mode; empty = explicit "not configured" error |
| `RUNPOD_API_KEY` | empty | Secret, never exposed to the client or in logs |
| `MAX_BODY_BYTES` | 1 MB | Maximum JSON body size |
| `MAX_MESSAGES` | 64 | Maximum messages per request |
| `MAX_MESSAGE_CHARS` | 8000 | Maximum characters per message |
| `MAX_TOKENS` | 512 | Bounds for `max_tokens` |
| `REQUEST_TIMEOUT_SECONDS` | 120 | Maximum duration of a generation |
| `RATE_LIMIT_BURST` / `RATE_LIMIT_PER_SECOND` | 20 / 0.5 | In-memory per-IP rate limiting |

Frontend (see `frontend/.env.example`):

| Variable | Default | Purpose |
| --- | --- | --- |
| `PUBLIC_API_BASE_URL` | `http://localhost:8080` | URL of the Go API |

## Models

The list comes from `GET /api/models` (`petal-1-150m`, displayed as `Petal 1 150M`). It uses a 32k tokenizer with a 512-token context; the model is remembered per conversation and can only change at the start of a generation, not mid-generation.

**⚠️ Temporary availability:** the model is marked `available: true` for local development. No RunPod inference endpoint is connected: without `INFERENCE_PROVIDER=fake`, the backend returns an `error` SSE event (`not_configured`) and the UI displays it cleanly. The missing RunPod information is listed at the bottom of this README.

## Streaming contract (`POST /api/chat`)

SSE format, a single stream:

```text
event: start
data: {"requestId":"..."}

event: delta
data: {"text":"fragment"}

event: done
data: {"finishReason":"stop"}
```

or, on failure:

```text
event: error
data: {"code":"not_configured","message":"..."}
```

Possible error codes: `not_configured`, `generation_failed`, `invalid_request`, `invalid_messages`, `unknown_model`, `rate_limited` (HTTP 429). The request body: `{ "model": "petal-1-150m", "messages": [{"role":"user","content":"..."}], "max_tokens": 512, "temperature": 0.7 }` — accepted roles are `user` and `assistant`; everything else is rejected.

## Known limitations

- No real generation yet: the inference adapter (RunPod) still needs to be wired up.
- In-memory rate limiter: does not protect multiple instances.
- Conversations are local to the browser (can be cleared by the user) and are not encrypted.
- Sent text is stored client-side only; the backend keeps no conversations.
- Public abuse protection (Turnstile, quotas) must be addressed before opening this up publicly.

## Configuring real inference

Information needed (not available today): RunPod worker protocol (endpoint, auth, request/response format), actual streaming mechanism, engine parameters, provider-side cancellation, endpoint topology. The Go interface `internal/inference.InferenceProvider` is ready to receive the adapter.
