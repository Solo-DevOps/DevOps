#!/usr/bin/env bash
# Creates labels, milestones and backlog issues in a GitHub repository.
# Requires the GitHub CLI (gh). Locally: gh auth login. In GitHub Actions: GH_TOKEN.
# Usage: ./scripts/create_issues.sh [owner/repo]
#   Defaults to $GITHUB_REPOSITORY (set in GitHub Actions) or Solo-DevOps/DevOps.
set -euo pipefail
REPO="${1:-${GITHUB_REPOSITORY:-Solo-DevOps/DevOps}}"

# Guard against creating the backlog twice
if [ -n "$(gh issue list --repo "$REPO" --state all --search 'in:title "Upgrade the legacy application from Python 2 to Python 3"' --json number --jq '.[].number')" ]; then
  echo "The backlog already exists in $REPO. Nothing was created."
  exit 1
fi

echo "Creating labels..."
gh label create feature --repo "$REPO" --color 1d76db --description 'New functionality' --force
gh label create bug --repo "$REPO" --color d73a4a --description 'Something is broken' --force
gh label create chore --repo "$REPO" --color c5def5 --description 'Setup, configuration, maintenance' --force
gh label create docs --repo "$REPO" --color 0075ca --description Documentation --force
gh label create security --repo "$REPO" --color b60205 --description 'Security related' --force
gh label create backend --repo "$REPO" --color 5319e7 --description 'Go/Gin backend' --force
gh label create frontend --repo "$REPO" --color fbca04 --description 'Frontend / templates' --force
gh label create ci-cd --repo "$REPO" --color 0e8a16 --description 'Pipelines and automation' --force
gh label create infrastructure --repo "$REPO" --color 006b75 --description 'Servers, cloud, Docker, IaC' --force
gh label create database --repo "$REPO" --color bfd4f2 --description 'Database and data' --force
gh label create monitoring --repo "$REPO" --color f9d0c4 --description 'Monitoring and logging' --force
gh label create legacy --repo "$REPO" --color 8a8a8a --description 'The legacy Flask application' --force
gh label create mandatory --repo "$REPO" --color e99695 --description 'Part of Mandatory I or II (write it yourself, no AI)' --force
gh label create optional --repo "$REPO" --color ededed --description 'Optional course assignment' --force

echo "Creating milestones..."
gh api "repos/$REPO/milestones" -f title='W01 - Legacy system' -f description='Get the legacy code running, understand it, first release.' >/dev/null 2>&1 || echo "  milestone exists: W01 - Legacy system"
gh api "repos/$REPO/milestones" -f title='W02 - Rewrite start & OpenAPI' -f description='Choose the stack, start the rewrite, OpenAPI, kanban.' >/dev/null 2>&1 || echo "  milestone exists: W02 - Rewrite start & OpenAPI"
gh api "repos/$REPO/milestones" -f title='W03 - Cloud & deployment' -f description='Deploy the application to a VM with a static IP.' >/dev/null 2>&1 || echo "  milestone exists: W03 - Cloud & deployment"
gh api "repos/$REPO/milestones" -f title='W04 - Software quality & CI' -f description='Linting, CI, branching strategy, weather feature.' >/dev/null 2>&1 || echo "  milestone exists: W04 - Software quality & CI"
gh api "repos/$REPO/milestones" -f title='W05 - Docker' -f description='Dockerize the application, health monitoring.' >/dev/null 2>&1 || echo "  milestone exists: W05 - Docker"
gh api "repos/$REPO/milestones" -f title='W06 - Compose & Continuous Delivery' -f description='Docker Compose, publish images, workflow strategy.' >/dev/null 2>&1 || echo "  milestone exists: W06 - Compose & Continuous Delivery"
gh api "repos/$REPO/milestones" -f title='W07 - DevOps culture' -f description='Issue templates, reflection on being DevOps.' >/dev/null 2>&1 || echo "  milestone exists: W07 - DevOps culture"
gh api "repos/$REPO/milestones" -f title='W08 - Continuous Deployment' -f description='Automatic deployment, smoke tests, FTS5, hadolint.' >/dev/null 2>&1 || echo "  milestone exists: W08 - Continuous Deployment"
gh api "repos/$REPO/milestones" -f title='W09 - Testing & security' -f description='Integration tests, HTTPS, hardening, security breach feature.' >/dev/null 2>&1 || echo "  milestone exists: W09 - Testing & security"
gh api "repos/$REPO/milestones" -f title='W10 - Databases & scraping' -f description='Upgrade the database, indexing, scrape new content.' >/dev/null 2>&1 || echo "  milestone exists: W10 - Databases & scraping"
gh api "repos/$REPO/milestones" -f title='W11 - Logging & monitoring' -f description='Monitoring of users and the system.' >/dev/null 2>&1 || echo "  milestone exists: W11 - Logging & monitoring"
gh api "repos/$REPO/milestones" -f title='W12 - Infrastructure as Code' -f description='Maintenance, optional Terraform.' >/dev/null 2>&1 || echo "  milestone exists: W12 - Infrastructure as Code"
gh api "repos/$REPO/milestones" -f title='W13 - Deployment strategy & SLA' -f description='Deployment strategy, SLA, preparing for the exam.' >/dev/null 2>&1 || echo "  milestone exists: W13 - Deployment strategy & SLA"

echo "Creating issues..."
gh issue create --repo "$REPO" --title 'Upgrade the legacy application from Python 2 to Python 3' --milestone 'W01 - Legacy system' --label legacy --label chore --body '## Description

The legacy server only runs on Python 2.7 with Flask 0.5. Upgrade it so it runs on a current Python 3 with current dependencies, without changing its behaviour. This is how we get to know the code base.

## Acceptance criteria

- [ ] App starts with `python3`
- [ ] Dependencies install on Python 3 (`requirements.txt` updated)
- [ ] Existing tests pass
- [ ] Makefile and scripts use `python3`
- [ ] README updated

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/upgrade_the_application.md'
gh issue create --repo "$REPO" --title 'Create release v0.1.0 of the legacy code' --milestone 'W01 - Legacy system' --label chore --body '## Description

Create the first GitHub release with a semantic version tag, pointing at the commit where the legacy code was checked in. Create a new release after the Python 3 upgrade is merged (v0.2.0).

## Acceptance criteria

- [ ] Tag `v0.1.0` exists on the legacy import commit
- [ ] Release published with generated release notes
- [ ] `v0.2.0` released after the Python 3 upgrade

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/git_release.md'
gh issue create --repo "$REPO" --title 'Add the project to repositories.py in the semester repository' --milestone 'W01 - Legacy system' --label chore --body '## Description

Fork the semester repository, add our entry to `GROUP_REPOS` in `repositories.py` and open a pull request. Keep the entry up to date throughout the course (backend, frontend, monitoring URLs, stack, documentation, SLA).

## Acceptance criteria

- [ ] Entry added with name, gitLinks and stack
- [ ] File validated with `python -m py_compile repositories.py`
- [ ] Fork synced with upstream before pushing
- [ ] PR opened to the semester repository

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/create_a_pr_to_repositories_py.md'
gh issue create --repo "$REPO" --title 'Create a dependency graph of the legacy system' --milestone 'W01 - Legacy system' --label legacy --label docs --label mandatory --body '## Description

Map how all parts of the legacy system depend on each other: not only Flask and its packages, but the whole system (runtime, database, templates, tooling, server). Part of Mandatory I, so it must be made without AI.

## Acceptance criteria

- [ ] Graph covers the whole system, not only the Flask server
- [ ] Saved as SVG or PNG in the repository (e.g. `docs/`)
- [ ] Source (e.g. DOT file) committed next to the image

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/create_a_dependency_graph.md'
gh issue create --repo "$REPO" --title 'Document problems with the legacy code base' --milestone 'W01 - Legacy system' --label legacy --label docs --label mandatory --body '## Description

Analyse the legacy code and list its problems (security, outdated dependencies, structure, configuration, testing, etc.). Use the list as input for the rewrite. Part of Mandatory I, so it must be written without AI.

## Acceptance criteria

- [ ] Problems documented in the repository
- [ ] Each problem has a short explanation and a severity/priority
- [ ] Relevant problems turned into issues for the rewrite

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/problems_with_the_codebase.md'
gh issue create --repo "$REPO" --title 'Decide on programming language and frameworks' --milestone 'W02 - Rewrite start & OpenAPI' --label docs --body '## Description

Choose the language and framework for the rewrite (not Flask, Express or Spring Boot) and how the frontend will be served. Record the decision and the alternatives considered in the choices and challenges document.

## Acceptance criteria

- [ ] Backend: Go + Gin (decided)
- [ ] Frontend approach decided
- [ ] Decision and alternatives recorded in choices and challenges

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/01._Before/decide_on_a_framework.md'
gh issue create --repo "$REPO" --title 'Create a choices and challenges document' --milestone 'W02 - Rewrite start & OpenAPI' --label docs --body '## Description

Create the document where every major choice and challenge is recorded: the options considered, pros and cons at the time, and a later reflection on how it turned out. Used for the exam.

## Acceptance criteria

- [ ] Document created in the repository (e.g. `docs/choices_and_challenges.md`)
- [ ] First entries added (framework choice, Python 3 upgrade)

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/00._Meta_Course_Material/about_the_course.md'
gh issue create --repo "$REPO" --title 'Set up the kanban board and issue workflow' --milestone 'W02 - Rewrite start & OpenAPI' --label chore --body '## Description

Create a GitHub Project board linked to the repository with columns Backlog, Ready, In Progress, In Review and Done. Create labels and milestones, and use one issue per branch and pull request.

## Acceptance criteria

- [ ] Project board with the five columns
- [ ] Labels and milestones created
- [ ] Backlog issues created and placed in milestones
- [ ] PRs link their issue with `Closes #<number>`

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/kanban_github_project.md'
gh issue create --repo "$REPO" --title 'Set up the Go backend skeleton' --milestone 'W02 - Rewrite start & OpenAPI' --label backend --label chore --body '## Description

Create the Go module, a Gin server with a health endpoint, a first test, linting configuration and a CI workflow, so the rewrite can grow in small steps alongside the legacy code.

## Acceptance criteria

- [ ] `go run ./cmd/server` starts the server
- [ ] `GET /health` returns 200
- [ ] `go.sum` committed
- [ ] CI workflow runs lint, vet, tests and build on PRs'
gh issue create --repo "$REPO" --title 'Port the search page and /api/search to Gin' --milestone 'W02 - Rewrite start & OpenAPI' --label backend --label feature --body '## Description

Implement `GET /` (search page) and `GET /api/search` in the Go backend with the same behaviour as the legacy app, using SQLite. Use parameterised queries instead of string formatting.

## Acceptance criteria

- [ ] `GET /api/search?q=&language=` returns search results as JSON per the OpenAPI spec
- [ ] `GET /` renders the search page
- [ ] Queries are parameterised (no SQL injection)
- [ ] Tests for the endpoint

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/commence_the_rewrite.md'
gh issue create --repo "$REPO" --title 'Port user registration to Gin' --milestone 'W02 - Rewrite start & OpenAPI' --label backend --label feature --body '## Description

Implement `GET /register` and `POST /api/register` in the Go backend with the same validation as the legacy app. Store passwords with a modern hashing algorithm (e.g. bcrypt or argon2) instead of MD5.

## Acceptance criteria

- [ ] Registration page and API endpoint work per the OpenAPI spec
- [ ] Same validation messages as legacy
- [ ] Passwords hashed with bcrypt/argon2
- [ ] Tests for success and validation errors

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/commence_the_rewrite.md'
gh issue create --repo "$REPO" --title 'Port login and logout to Gin' --milestone 'W02 - Rewrite start & OpenAPI' --label backend --label feature --body '## Description

Implement `GET /login`, `POST /api/login` and `GET /api/logout` with session handling in the Go backend.

## Acceptance criteria

- [ ] Login and logout work per the OpenAPI spec
- [ ] Sessions stored securely (secret from environment variable)
- [ ] Tests for valid login, invalid username, invalid password and logout

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/commence_the_rewrite.md'
gh issue create --repo "$REPO" --title 'Port the about page and static files to Gin' --milestone 'W02 - Rewrite start & OpenAPI' --label frontend --label feature --body '## Description

Serve the about page, layout template and static files (CSS, images) from the Go backend.

## Acceptance criteria

- [ ] `GET /about` renders
- [ ] CSS and images load
- [ ] Shared layout used by all pages'
gh issue create --repo "$REPO" --title 'Move configuration to environment variables (.env)' --milestone 'W02 - Rewrite start & OpenAPI' --label backend --label security --body '## Description

Secrets and configuration (secret key, database path, port) must not be hard-coded. Load them from environment variables, with a `.env` file for local development that is never committed.

## Acceptance criteria

- [ ] No secrets in the code
- [ ] `.env` in `.gitignore`
- [ ] `.env.example` committed with all variables documented

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv'
gh issue create --repo "$REPO" --title 'Generate an OpenAPI specification from our own server' --milestone 'W02 - Rewrite start & OpenAPI' --label backend --label docs --label mandatory --body '## Description

Generate an OpenAPI specification from our own Go code (e.g. with swaggo/swag) and compare it with the provided `openapi.json`. Part of Mandatory I: the analysis and hand-in must be written without AI.

## Acceptance criteria

- [ ] Spec generated from the code, not written by hand
- [ ] Matches the provided `openapi.json`
- [ ] Spec committed and/or served by the backend

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/generate_openapi_specification.md'
gh issue create --repo "$REPO" --title 'Add a pull request template' --milestone 'W03 - Cloud & deployment' --label chore --body '## Description

Create `.github/pull_request_template.md` so every PR describes what changed, why, how it was tested and which issue it closes.

## Acceptance criteria

- [ ] Template in `.github/`
- [ ] Used by new PRs

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/01._Before/github_pr_template.md'
gh issue create --repo "$REPO" --title 'Create a VM with a static IP' --milestone 'W03 - Cloud & deployment' --label infrastructure --body '## Description

Create a virtual machine (e.g. Azure for Students) with a static public IP, SSH key login and only the necessary ports open.

## Acceptance criteria

- [ ] VM running with static IP
- [ ] SSH with key, password login disabled
- [ ] Firewall/NSG only allows needed ports
- [ ] Setup steps documented

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/02._After/deploy.md'
gh issue create --repo "$REPO" --title 'Deploy the application to the VM' --milestone 'W03 - Cloud & deployment' --label infrastructure --body '## Description

Deploy the new backend to the VM so it is reachable on the static IP. Update `repositories.py` with the URLs.

## Acceptance criteria

- [ ] App reachable from the internet
- [ ] App restarts automatically if it crashes or the VM reboots
- [ ] `repositories.py` PR with backend/frontend URLs

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/02._After/deploy.md'
gh issue create --repo "$REPO" --title 'Implement all routes from the OpenAPI specification' --milestone 'W03 - Cloud & deployment' --label backend --label feature --body '## Description

Make sure every route in the provided OpenAPI spec exists in the new backend with the correct response type, even if some internals are still simple.

## Acceptance criteria

- [ ] All routes in `openapi.json` respond with the right status and content type

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/02._After/keep_rewriting.md'
gh issue create --repo "$REPO" --title 'Store secrets in GitHub Secrets' --milestone 'W04 - Software quality & CI' --label ci-cd --label security --body '## Description

Move all secrets needed by workflows (SSH keys, server address, tokens) into GitHub Secrets.

## Acceptance criteria

- [ ] No secrets in workflow files
- [ ] Secrets documented by name (not value)

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/01._Before/define_github_secrets.md'
gh issue create --repo "$REPO" --title 'Add linting to the CI pipeline' --milestone 'W04 - Software quality & CI' --label ci-cd --label backend --body '## Description

Run static analysis on every pull request (golangci-lint for Go, plus linters for other file types if relevant). Decide whether to also lint before commit (pre-commit hook).

## Acceptance criteria

- [ ] Linting runs on every PR
- [ ] PR fails if linting fails
- [ ] Decision about local/CI linting recorded

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/linting.md'
gh issue create --repo "$REPO" --title 'Choose and document a git branching strategy' --milestone 'W04 - Software quality & CI' --label docs --label mandatory --body '## Description

Choose a branching strategy, enforce it and reflect on it. Part of Mandatory I: the document must be written without AI.

## Acceptance criteria

- [ ] Strategy chosen and followed
- [ ] Document answers: what, why, why not others, pros/cons experienced

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/choose_a_git_branching_strategy.md'
gh issue create --repo "$REPO" --title 'Add branch protection rules for main' --milestone 'W04 - Software quality & CI' --label ci-cd --body '## Description

Protect `main` so changes only come in through pull requests with passing CI checks.

## Acceptance criteria

- [ ] Direct pushes to `main` blocked
- [ ] Required status checks before merge

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/branch_protection_rules.md'
gh issue create --repo "$REPO" --title 'Implement the weather page and /api/weather' --milestone 'W04 - Software quality & CI' --label backend --label frontend --label feature --body '## Description

Add a weather page and API endpoint showing a forecast from a third-party weather service, per the OpenAPI spec.

## Acceptance criteria

- [ ] `GET /weather` and `GET /api/weather` work per the OpenAPI spec
- [ ] API key loaded from environment variable
- [ ] Errors from the external service handled

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/consumer_report.md'
gh issue create --repo "$REPO" --title 'Add a CI status badge to the README' --milestone 'W04 - Software quality & CI' --label docs --label optional --body '## Description

Show the status of the CI workflow on the repository front page.

## Acceptance criteria

- [ ] Badge in `README.md` showing the workflow status for `main`

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/readme_badges.md'
gh issue create --repo "$REPO" --title 'Add software quality analysis (maintainability / technical debt)' --milestone 'W04 - Software quality & CI' --label ci-cd --label mandatory --body '## Description

Add a code quality tool (e.g. SonarCloud, Code Climate or similar) to the pipeline and fix the most prominent issues. The reflection is part of Mandatory II and must be written without AI.

## Acceptance criteria

- [ ] Tool runs on the project (preferably in CI)
- [ ] Most prominent issues fixed
- [ ] Notes kept for the Mandatory II reflection

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/software_quality.md'
gh issue create --repo "$REPO" --title 'Dockerize the backend' --milestone 'W05 - Docker' --label infrastructure --label backend --body '## Description

Create a Dockerfile for the Go backend (multi-stage build, small final image, non-root user). The image must not contain the database or secrets.

## Acceptance criteria

- [ ] `docker build` and `docker run` work
- [ ] Multi-stage build, small image
- [ ] No database or secrets in the image
- [ ] `.dockerignore` added

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/05._Docker_The_Simulation/01._Assignments/02._After/dockerize_now.md'
gh issue create --repo "$REPO" --title 'Set up health monitoring (e.g. Postman monitor)' --milestone 'W05 - Docker' --label monitoring --body '## Description

Set up an external monitor that checks the deployed application regularly and alerts by email if it fails.

## Acceptance criteria

- [ ] Monitor runs against the deployed app
- [ ] Alert received when it fails

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/05._Docker_The_Simulation/01._Assignments/02._After/setup_postman_monitoring.md'
gh issue create --repo "$REPO" --title 'Set up Docker Compose for development and production' --milestone 'W06 - Compose & Continuous Delivery' --label infrastructure --body '## Description

Create Compose files for development (hot reload) and production, with environment variables loaded securely.

## Acceptance criteria

- [ ] `docker compose up` runs the app locally with hot reload
- [ ] Separate production setup
- [ ] Secrets not in Compose files

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/06._Docker_compose_Continuous_Delivery_DevOps/01._Assignments/02._After/docker_compose_continuous_delivery.md'
gh issue create --repo "$REPO" --title 'Implement Continuous Delivery: publish Docker images' --milestone 'W06 - Compose & Continuous Delivery' --label ci-cd --label infrastructure --body '## Description

Build and publish the Docker image to a registry (e.g. GitHub Container Registry) from the pipeline when `main` changes.

## Acceptance criteria

- [ ] Image built and pushed automatically on merge to `main`
- [ ] Images tagged with version/commit
- [ ] No secrets leaked in public images

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/06._Docker_compose_Continuous_Delivery_DevOps/01._Assignments/02._After/docker_compose_continuous_delivery.md'
gh issue create --repo "$REPO" --title 'Research and choose a workflow strategy' --milestone 'W06 - Compose & Continuous Delivery' --label docs --body '## Description

Research git workflows (feature branch, Gitflow, trunk-based, etc.) and decide how to work. Record the decision in choices and challenges.

## Acceptance criteria

- [ ] Workflow chosen and recorded with pros and cons

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/06._Docker_compose_Continuous_Delivery_DevOps/01._Assignments/02._After/workflow_strategies.md'
gh issue create --repo "$REPO" --title 'Create issue templates' --milestone 'W07 - DevOps culture' --label chore --body '## Description

Create `.github/ISSUE_TEMPLATE/` with templates such as bug report and feature request.

## Acceptance criteria

- [ ] At least one issue template
- [ ] Templates used for new issues

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/07._Guest_Lecture/01._Assignments/02._After/create_an_issue_template.md'
gh issue create --repo "$REPO" --title 'Reflect: how are we DevOps?' --milestone 'W07 - DevOps culture' --label docs --label mandatory --body '## Description

Write down arguments for why the project is DevOps and what keeps it from being fully DevOps. Part of Mandatory II: must be written without AI.

## Acceptance criteria

- [ ] Reflection written by me

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/07._Guest_Lecture/01._Assignments/02._After/how_are_you_devops.md'
gh issue create --repo "$REPO" --title 'Implement Continuous Deployment' --milestone 'W08 - Continuous Deployment' --label ci-cd --label infrastructure --body '## Description

Deploy automatically to the VM when `main` changes. Aim for full CD: it should work on a fresh server with the needed tools installed, with all file transfers done by the workflow.

## Acceptance criteria

- [ ] Merge to `main` deploys automatically
- [ ] Works on a fresh server
- [ ] Deployment steps documented

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/continuous_deployment.md'
gh issue create --repo "$REPO" --title 'Add a smoke test after deployment' --milestone 'W08 - Continuous Deployment' --label ci-cd --body '## Description

Check that the deployed system is operational after each deployment (e.g. curl the health and search endpoints).

## Acceptance criteria

- [ ] Smoke test runs automatically after deploy
- [ ] Pipeline fails visibly if the smoke test fails

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/smoke_testing.md'
gh issue create --repo "$REPO" --title 'Lint the Dockerfile with hadolint' --milestone 'W08 - Continuous Deployment' --label ci-cd --label infrastructure --body '## Description

Run hadolint locally and in the CI pipeline.

## Acceptance criteria

- [ ] hadolint runs in CI
- [ ] Warnings fixed or consciously ignored

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/hadolint.md'
gh issue create --repo "$REPO" --title 'Use SQLite FTS5 for search' --milestone 'W08 - Continuous Deployment' --label database --label backend --body '## Description

Replace the `LIKE` search with an FTS5 virtual table kept in sync with triggers, and rank results by relevance.

## Acceptance criteria

- [ ] Search uses FTS5
- [ ] Triggers keep the FTS table in sync
- [ ] Pros/cons of LIKE vs FTS5 noted

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/fts5.md'
gh issue create --repo "$REPO" --title 'Log users in automatically after registration' --milestone 'W08 - Continuous Deployment' --label backend --label feature --body '## Description

User feedback: users want to be logged in right after registering instead of being sent to the login page.

## Acceptance criteria

- [ ] Successful registration logs the user in
- [ ] Test updated

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/user_feedback_survey.md'
gh issue create --repo "$REPO" --title 'Write a postmortem for an incident' --milestone 'W08 - Continuous Deployment' --label docs --label optional --body '## Description

If a major incident happens, write a blameless postmortem: what happened, root cause, and how to prevent it.

## Acceptance criteria

- [ ] Blameless postmortem written for at least one incident (if relevant)

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/postmortem.md'
gh issue create --repo "$REPO" --title 'Implement integration and end-to-end tests' --milestone 'W09 - Testing & security' --label backend --label ci-cd --body '## Description

Integration tests are required (e.g. API tests against a test database, Playwright E2E tests). Run them locally and in the pipeline.

## Acceptance criteria

- [ ] Integration tests for the main flows (search, register, login)
- [ ] Tests run in CI

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/implement_tests.md'
gh issue create --repo "$REPO" --title 'Set up HTTPS with a domain' --milestone 'W09 - Testing & security' --label infrastructure --label security --body '## Description

Register a domain, point it at the VM and set up a TLS certificate (e.g. Let'"'"'s Encrypt). Update `repositories.py` with the new URL.

## Acceptance criteria

- [ ] Site served over HTTPS
- [ ] HTTP redirects to HTTPS
- [ ] Certificate renews automatically
- [ ] `repositories.py` updated

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/setup_https.md'
gh issue create --repo "$REPO" --title 'Harden the server with fail2ban' --milestone 'W09 - Testing & security' --label infrastructure --label security --body '## Description

Protect SSH against brute force with fail2ban, and make sure password login over SSH is disabled.

## Acceptance criteria

- [ ] fail2ban running
- [ ] SSH password authentication disabled

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/fail2ban.md'
gh issue create --repo "$REPO" --title 'Add security scanning to the pipeline' --milestone 'W09 - Testing & security' --label ci-cd --label security --body '## Description

Scan code, dependencies and container images for vulnerabilities (e.g. govulncheck, Trivy, Snyk).

## Acceptance criteria

- [ ] At least one security scanner in CI
- [ ] Found issues triaged

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/harden_yourself.md'
gh issue create --repo "$REPO" --title 'Security breach: force affected users to change password' --milestone 'W09 - Testing & security' --label backend --label security --label feature --body '## Description

A hacker has leaked user data. Inform the affected users and force them to change their password before they can use the system again.

## Acceptance criteria

- [ ] Affected users cannot use the system until they change password
- [ ] Users are informed

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/security_breach.md'
gh issue create --repo "$REPO" --title 'Upgrade the database from SQLite' --milestone 'W10 - Databases & scraping' --label database --label infrastructure --body '## Description

Move to a database suited for the domain (e.g. PostgreSQL). Make an informed choice of database, ORM/query tool and migration tool, and discuss it publicly in GitHub Discussions.

## Acceptance criteria

- [ ] New database running in the deployed setup
- [ ] Migrations versioned
- [ ] Data migrated from SQLite
- [ ] Choice recorded in GitHub Discussions / choices and challenges

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/10._Databases_ORM_Data_scraping_Web_crawling/01._Assignments/02._After/upgrade_the_database.md'
gh issue create --repo "$REPO" --title 'Add database indexes' --milestone 'W10 - Databases & scraping' --label database --body '## Description

Create indexes where they help, and preferably measure performance before and after.

## Acceptance criteria

- [ ] Indexes created via migrations
- [ ] Before/after measurement noted (optional)

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/10._Databases_ORM_Data_scraping_Web_crawling/01._Assignments/02._After/indexing.md'
gh issue create --repo "$REPO" --title 'Log searches and scrape new content' --milestone 'W10 - Databases & scraping' --label backend --label database --label feature --body '## Description

Log what users search for, then scrape and index web pages based on that, so search covers more than the 2009 programming articles.

## Acceptance criteria

- [ ] Search queries logged
- [ ] Scraper chosen and implemented
- [ ] New pages added to the database and searchable

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/10._Databases_ORM_Data_scraping_Web_crawling/01._Assignments/02._After/let_them_search.md'
gh issue create --repo "$REPO" --title 'Set up monitoring with a dashboard' --milestone 'W11 - Logging & monitoring' --label monitoring --label infrastructure --body '## Description

Collect metrics about users and the system (e.g. Prometheus + Grafana) and show them on a dashboard. Choose metrics that answer real questions about the system. Update `repositories.py` with the dashboard URL.

## Acceptance criteria

- [ ] Metrics exposed by the backend
- [ ] Dashboard reachable
- [ ] Chosen metrics and reasons written down
- [ ] `repositories.py` updated

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/11._Searching_Logging_Monitoring_Serverless/01._Assignments/02._After/monitoring.md'
gh issue create --repo "$REPO" --title 'Monitoring realization' --milestone 'W11 - Logging & monitoring' --label monitoring --label docs --label mandatory --body '## Description

Describe something the monitoring made you realize and fix. Part of Mandatory II: must be written without AI.

## Acceptance criteria

- [ ] Realization and fix documented by me

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/11._Searching_Logging_Monitoring_Serverless/01._Assignments/02._After/monitoring_realization.md'
gh issue create --repo "$REPO" --title 'Version control reflection (Mandatory II)' --milestone 'W11 - Logging & monitoring' --label docs --label mandatory --body '## Description

Reflect on how version control has been used in the project (branching, PRs, releases). Part of Mandatory II: must be written without AI.

## Acceptance criteria

- [ ] Reflection written by me

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/00._Mandatories/mandatory_II.md'
gh issue create --repo "$REPO" --title 'Prioritise maintenance tasks' --milestone 'W12 - Infrastructure as Code' --label chore --body '## Description

Go through the backlog: bugs, performance, security patches, documentation, backups. Reprioritise and finish what matters most.

## Acceptance criteria

- [ ] Backlog reprioritised
- [ ] Backup/restore of the database in place

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/12._Infrastructure_as_Code/01._Assignments/02._After/software_maintenance.md'
gh issue create --repo "$REPO" --title 'Describe infrastructure as code with Terraform' --milestone 'W12 - Infrastructure as Code' --label infrastructure --label optional --body '## Description

Recreate (parts of) the infrastructure with Terraform.

## Acceptance criteria

- [ ] Terraform config for the VM/network committed (without secrets)

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/12._Infrastructure_as_Code/01._Assignments/02._After/your_infrastructure_as_code.md'
gh issue create --repo "$REPO" --title 'Consider a deployment strategy' --milestone 'W13 - Deployment strategy & SLA' --label infrastructure --label docs --body '## Description

Discuss deployment strategies (blue-green, rolling, canary) and scaling for high availability. Implementation is not required, but the considerations must be written down for the exam.

## Acceptance criteria

- [ ] Strategy and considerations recorded in choices and challenges

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/13._Deployment_Strategies_Orchestration_Maintenance/01._Assignments/02._After/consider_a_deployment_strategy.md'
gh issue create --repo "$REPO" --title 'Write and publish an SLA' --milestone 'W13 - Deployment strategy & SLA' --label docs --body '## Description

Create and publish a service level agreement (scope, availability, support, compensation). Add the link to `repositories.py`.

## Acceptance criteria

- [ ] SLA published
- [ ] Link added to `repositories.py`

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/13._Deployment_Strategies_Orchestration_Maintenance/01._Assignments/02._After/service_level_agreement.md'
gh issue create --repo "$REPO" --title 'Rebuild the system from scratch' --milestone 'W13 - Deployment strategy & SLA' --label infrastructure --label optional --body '## Description

Take down the system (or build a parallel one) and recreate it from the documentation and automation, to make sure it can be redeployed for the exam.

## Acceptance criteria

- [ ] System recreated from scratch using the docs
- [ ] Documentation updated with what was missing

## Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/13._Deployment_Strategies_Orchestration_Maintenance/01._Assignments/02._After/take_down_your_system.md'

echo "Done: 55 issues created."
