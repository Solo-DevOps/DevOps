# Image for the Go backend. Build from the backend folder:
#   docker build -t whoknows-backend .
#
# The image holds no database and no secrets, so it can be published to a
# public registry. Both are given when the container starts (see README.md).

# --- Build stage: compile the server and the seed program ------------------
FROM golang:1.26-alpine AS build

WORKDIR /src

# Download dependencies first, so this layer is reused until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0: the SQLite driver is pure Go, so the binaries are static and
# run without a C library. -trimpath and -s -w make them smaller and remove
# local paths.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed \
 && mkdir /out/data

# --- Runtime stage: only the binaries --------------------------------------
# distroless/static has no shell or package manager, only CA certificates
# (needed for the HTTPS calls to the weather API) and a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.source="https://github.com/Solo-DevOps/DevOps" \
      org.opencontainers.image.description="¿Who Knows? search engine backend (Go + Gin)"

COPY --from=build /out/server /out/seed /app/
# The database lives in /data. Mount a volume there to keep it between containers.
COPY --from=build --chown=65532:65532 /out/data /data

WORKDIR /data

ENV GIN_MODE=release \
    PORT=8080 \
    DATABASE_PATH=/data/whoknows.db

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["/app/server"]
