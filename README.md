# ¿Who Knows? [![Backend CI](https://github.com/Solo-DevOps/DevOps/actions/workflows/backend-ci.yml/badge.svg?branch=main)](https://github.com/Solo-DevOps/DevOps/actions/workflows/backend-ci.yml)

Solo DevOps project for the EK DAT DevOps course (autumn 2026).

The project starts from the legacy `¿Who Knows?` search engine (Python 2.7 / Flask 0.5, 2009) and modernises it step by step with DevOps practices: version control, CI/CD, containerisation, deployment, testing and monitoring.

## Repository structure

| Path | Contents |
|---|---|
| `src/` | The legacy application (backend, templates, static files, database schema) |
| `backend/` | The new backend written in Go with Gin (work in progress) |
| `.github/workflows/` | CI pipelines (GitHub Actions) |
| `docs/` | Project documentation, including the backlog overview |
| `infra/` | Infrastructure: the Azure VM and deployment scripts |
| `monitoring/` | The Postman monitor collection |
| `scripts/` | Helper scripts (e.g. creating the backlog issues) |
| `.github/workflows/` | GitHub Actions workflows |

## Documentation

| Document | Contents |
|---|---|
| [Dependency graphs](docs/dependency_graphs/) | Build/test and runtime dependencies of the legacy system |
| [Problems with the codebase](docs/problems.md) | Problems found in the legacy code, prioritised |
| [Choices and challenges](docs/choices_and_challenges.md) | Language, framework and frontend choices, and the challenges along the way |
| [Branching strategy](docs/branching_strategy.md) | The chosen git workflow and reflections on it |
| [OpenAPI specification](backend/docs/swagger.yaml) | Generated from the Go code with swag |
| [Deployment](infra/deploy/README.md) | How the backend runs on the VM and how to deploy a new version |
| [Azure VM](infra/azure/README.md) | How the VM is created, connected to and torn down |
| [Monitoring](monitoring/README.md) | The Postman monitor: what it checks and how it is set up |
| [Backlog](docs/backlog.md) | Overview of the planned issues |
