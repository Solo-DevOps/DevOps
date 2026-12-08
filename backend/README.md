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

## Database

The backend uses SQLite through the pure Go driver [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), so no C compiler (CGO) is needed.
On startup the database file at `DATABASE_PATH` is created if it does not exist, and the schema
(`internal/database/schema.sql`) is applied. The schema only creates missing tables and never deletes data.
The `pages` table matches the legacy one, so a legacy `whoknows.db` can be used as-is.

To fill a fresh database with a few sample pages for local development:

```bash
go run ./cmd/seed
```

## Sessions

Logins are kept in a `session` cookie that holds the user id and an expiry time (7 days),
signed with HMAC-SHA256 using `SECRET_KEY` (`internal/session`). The browser cannot change
the cookie without the signature failing, and changing `SECRET_KEY` logs everyone out.
Cookies are `HttpOnly` and `SameSite=Lax`, and `Secure` when the request uses HTTPS.
Nothing is stored on the server, so logging out deletes the cookie in that browser only.

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/` | Search page. `?q=` and `?language=` (default `en`) render results on the server |
| GET | `/api/search` | Search as JSON: `{"data": [...]}`. `q` is required (422 if missing), `language` defaults to `en` |
| GET | `/about` | About page |
| GET | `/register` | Sign up page. The form posts to `/api/register` |
| POST | `/api/register` | Create a user (form fields `username`, `email`, `password`, `password2`). 200 on success, 422 if a required field is missing, 400 if a field is invalid, 409 if the username or email is taken |
| GET | `/login` | Login page. The form posts to `/api/login` |
| POST | `/api/login` | Log in (form fields `username`, `password`) and set the session cookie. 200 on success, 422 if a field is missing, 401 if the username or password is wrong |
| GET | `/api/logout` | Log out and delete the session cookie. Always 200 |
| GET | `/health` | Returns `{"status":"ok"}` when the server is running |
| GET | `/static/*` | CSS and images, embedded in the binary |

## Tests and linting

```bash
go test ./...
golangci-lint run
```

Both run automatically in GitHub Actions on every pull request that touches `backend/`.
