# backend

Go API for chat (standard library, SSE streaming).

```sh
go run .                 # listens on PORT (default 8080), no providers configured
INFERENCE_PROVIDER=fake go run .   # test mode: simulated token-by-token stream
go test ./... && go vet ./...
go build -o backend .
```

Structure:

- `internal/config` — environment-variable configuration;
- `internal/httpapi` — `/api/health`, `/api/models`, `/api/chat` routes + SSE writing;
- `internal/inference` — `Provider` interface + `Unconfigured` (explicit error) + `Fake` (test mode);
- `internal/models` — registry of the Petal 1 150M model;
- `internal/middleware` — CORS, in-memory rate limiter, panic recovery.

See the root README for environment variables, the SSE contract and the actual state of the RunPod integration.
