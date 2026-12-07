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

The port can be changed with the `PORT` environment variable.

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
