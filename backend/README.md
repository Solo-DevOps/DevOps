# WhoKnows backend (Go + Gin)

The rewrite of the legacy Flask server in Go with the [Gin](https://gin-gonic.com/) framework.

## Requirements

- Go 1.25 or newer
- [golangci-lint](https://golangci-lint.run/) (optional, for linting locally)

## Getting started

```bash
cd backend
go mod tidy          # download dependencies and update go.sum
go run ./cmd/server  # starts the server on http://localhost:8080
```

## Configuration

The backend is configured with environment variables. For local development, copy
`.env.example` to `.env` and adjust it; the server reads `.env` on startup if it exists.
Real environment variables always take precedence over `.env`, and `.env` is never committed.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Port the server listens on (1-65535) |
| `DATABASE_PATH` | `whoknows.db` | Path to the SQLite database file |
| `SECRET_KEY` | random (debug/test only) | Key for signing session cookies. Required, min. 32 characters, when `GIN_MODE=release` |
| `GIN_MODE` | `debug` | `debug`, `release` or `test` |

The server refuses to start if a value is invalid, or if `GIN_MODE=release` is used without a strong `SECRET_KEY`.

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Returns `{"status":"ok"}` when the server is running |

## Tests and linting

```bash
go test ./...
golangci-lint run
```

Both run automatically in GitHub Actions on every pull request that touches `backend/`.
