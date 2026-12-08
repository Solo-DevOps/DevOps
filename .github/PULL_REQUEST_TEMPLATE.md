Closes #

## What

<!-- What does this PR change? Keep it short; the commits have the details. -->

## Why

<!-- Why is the change needed? Link to the issue or the course assignment if relevant. -->

## How it was tested

<!-- e.g. new or updated tests, `go test ./...`, manual steps in the browser -->

## Checklist

- [ ] `go test ./...` passes locally
- [ ] `go mod tidy` run if dependencies changed (`go.mod` / `go.sum` committed)
- [ ] `swag init -g cmd/server/main.go -o docs` run if routes or annotations changed (`docs/` committed in the same PR)
- [ ] README updated if configuration or endpoints changed
- [ ] No secrets or `.env` files committed
- [ ] CI is green and "Files changed" has been reviewed before merging
