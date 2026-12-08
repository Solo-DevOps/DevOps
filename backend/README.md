# WhoKnows backend (Go + Gin)

The rewrite of the legacy Flask server in Go with the [Gin](https://gin-gonic.com/) framework.

## Requirements

- Go 1.26 or newer
- [golangci-lint](https://golangci-lint.run/) (optional, for linting locally)

## Getting started

```bash
cd backend
go mod tidy          # download dependencies and update go.sum
go run ./cmd/server  # starts the server on http://localhost:8080
```

## Docker

Build the image from the `backend` folder:

```bash
docker build -t whoknows-backend .
```

Run it with a secret key and a named volume for the database:

```bash
docker run -d --name whoknows -p 8080:8080 \
  -e SECRET_KEY="$(openssl rand -hex 32)" \
  -v whoknows-data:/data \
  whoknows-backend
```

On Windows PowerShell, generate the key first, for example with
`$key = -join ((1..32) | ForEach-Object { '{0:x2}' -f (Get-Random -Max 256) })`, and pass `-e SECRET_KEY=$key`.

- The image runs in `GIN_MODE=release`, so it **refuses to start without a `SECRET_KEY`** of at least 32 characters.
  Set it with `-e` or `--env-file`. Never bake it into the image.
- The database is stored in `/data/whoknows.db`. Without a volume it disappears when the container is removed.
- Fill an empty database with the sample pages: `docker exec whoknows /app/seed`
- Any setting from [Configuration](#configuration) can be changed with `-e`, for example `-e PORT=9000 -p 9000:9000`.

How the image is built:

- **Multi-stage build.** Go compiles the binaries in a `golang` image, and only the binaries are copied into
  the final image (`gcr.io/distroless/static-debian12:nonroot`). The final image has no shell, package manager or
  source code, only CA certificates for the HTTPS calls to the weather API.
- **Non-root.** The server runs as the `nonroot` user (uid 65532).
- **No database or secrets.** `.dockerignore` keeps `.env` and database files out of the build, so the image
  can be published to a public registry.

The `Docker image` job in CI builds the image on every pull request and checks that it starts, answers `/health`,
runs as non-root, refuses to start without `SECRET_KEY` and contains no database or `.env` file.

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
| `WEATHER_API_URL` | `https://api.open-meteo.com` | Base URL of the weather API |
| `WEATHER_LOCATION` | `Copenhagen` | Name shown on the weather page |
| `WEATHER_LATITUDE` | `55.6761` | Latitude of the forecast location |
| `WEATHER_LONGITUDE` | `12.5683` | Longitude of the forecast location |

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

## Weather

The weather page uses the free [Open-Meteo](https://open-meteo.com) forecast API (`internal/weather`).
It needs no API key or account for non-commercial use, so there is no secret to manage.

- The forecast is **cached for 15 minutes**, so the number of calls to Open-Meteo stays the same no matter
  how many users visit the page. When the cache expires under load, only one request calls the API.
- Requests to Open-Meteo **time out after 5 seconds**, so a slow weather service cannot make the page hang.
- If Open-Meteo fails, the **last forecast is shown** until a new one can be fetched. Only if there has never
  been a forecast does `/api/weather` return 503 and the page show a message instead.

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
| GET | `/weather` | Weather page with the current weather and the daily forecast |
| GET | `/api/weather` | The forecast as JSON: `{"data": {...}}`. 503 if no forecast is available |
| GET | `/health` | Returns `{"status":"ok"}` when the server is running |
| GET | `/static/*` | CSS and images, embedded in the binary |

## Tests and linting

```bash
go test ./...
golangci-lint run
```

Both run automatically in GitHub Actions on every pull request that touches `backend/`.
