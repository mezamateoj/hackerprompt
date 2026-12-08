# HackerPrompt

Hacker News for prompts. Built with [Laravel for Go](https://laravel.com/go/docs), Inertia + React, shadcn/ui, Postgres and Valkey. Product notes: [docs/PRODUCT.md](docs/PRODUCT.md).

## Local setup

Needs Go 1.27+, Node 22.18+/24.11+, Docker.

```sh
docker compose up -d --wait   # Postgres :5432, Valkey :6379
cp .env.example .env
go run . key:generate         # skip if .env already has APP_KEY
npm ci
go run . migrate
npm run dev                   # app on http://127.0.0.1:8000 (server + queue + Vite)
```

## Endpoints

| Route | Purpose |
|---|---|
| `GET /up` | Liveness. Built into the framework, runs before middleware. Use for Laravel Cloud health checks. |
| `GET /api/ping` | `{"message":"pong"}` |
| `GET /api/health` | Readiness. Checks Postgres and Valkey. `200` when both are up, `503` otherwise. |

## Checks

```sh
go test ./... && go vet ./... && gofmt -l .
go tool tygo generate          # regenerate TS prop types after changing Go prop structs
npm run types:check && npm run check
```
