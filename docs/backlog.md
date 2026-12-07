# Backlog for Solo-DevOps/DevOps

Issues for the GitHub Project board, grouped by course week (milestone).
Issues labelled `mandatory` are part of Mandatory I/II and must be written without AI.

## Labels

| Label | Meaning |
|---|---|
| `feature` | New functionality |
| `bug` | Something is broken |
| `chore` | Setup, configuration, maintenance |
| `docs` | Documentation |
| `security` | Security related |
| `backend` | Go/Gin backend |
| `frontend` | Frontend / templates |
| `ci-cd` | Pipelines and automation |
| `infrastructure` | Servers, cloud, Docker, IaC |
| `database` | Database and data |
| `monitoring` | Monitoring and logging |
| `legacy` | The legacy Flask application |
| `mandatory` | Part of Mandatory I or II (write it yourself, no AI) |
| `optional` | Optional course assignment |

## W01 - Legacy system

_Get the legacy code running, understand it, first release._

### Upgrade the legacy application from Python 2 to Python 3

Labels: `legacy`, `chore`

#### Description

The legacy server only runs on Python 2.7 with Flask 0.5. Upgrade it so it runs on a current Python 3 with current dependencies, without changing its behaviour. This is how we get to know the code base.

#### Acceptance criteria

- [ ] App starts with `python3`
- [ ] Dependencies install on Python 3 (`requirements.txt` updated)
- [ ] Existing tests pass
- [ ] Makefile and scripts use `python3`
- [ ] README updated

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/upgrade_the_application.md

### Create release v0.1.0 of the legacy code

Labels: `chore`

#### Description

Create the first GitHub release with a semantic version tag, pointing at the commit where the legacy code was checked in. Create a new release after the Python 3 upgrade is merged (v0.2.0).

#### Acceptance criteria

- [ ] Tag `v0.1.0` exists on the legacy import commit
- [ ] Release published with generated release notes
- [ ] `v0.2.0` released after the Python 3 upgrade

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/git_release.md

### Add the project to repositories.py in the semester repository

Labels: `chore`

#### Description

Fork the semester repository, add our entry to `GROUP_REPOS` in `repositories.py` and open a pull request. Keep the entry up to date throughout the course (backend, frontend, monitoring URLs, stack, documentation, SLA).

#### Acceptance criteria

- [ ] Entry added with name, gitLinks and stack
- [ ] File validated with `python -m py_compile repositories.py`
- [ ] Fork synced with upstream before pushing
- [ ] PR opened to the semester repository

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/create_a_pr_to_repositories_py.md

### Create a dependency graph of the legacy system

Labels: `legacy`, `docs`, `mandatory`

#### Description

Map how all parts of the legacy system depend on each other: not only Flask and its packages, but the whole system (runtime, database, templates, tooling, server). Part of Mandatory I, so it must be made without AI.

#### Acceptance criteria

- [ ] Graph covers the whole system, not only the Flask server
- [ ] Saved as SVG or PNG in the repository (e.g. `docs/`)
- [ ] Source (e.g. DOT file) committed next to the image

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/create_a_dependency_graph.md

### Document problems with the legacy code base

Labels: `legacy`, `docs`, `mandatory`

#### Description

Analyse the legacy code and list its problems (security, outdated dependencies, structure, configuration, testing, etc.). Use the list as input for the rewrite. Part of Mandatory I, so it must be written without AI.

#### Acceptance criteria

- [ ] Problems documented in the repository
- [ ] Each problem has a short explanation and a severity/priority
- [ ] Relevant problems turned into issues for the rewrite

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/01._Introduction/01._Assignments/02._After/problems_with_the_codebase.md

## W02 - Rewrite start & OpenAPI

_Choose the stack, start the rewrite, OpenAPI, kanban._

### Decide on programming language and frameworks

Labels: `docs`

#### Description

Choose the language and framework for the rewrite (not Flask, Express or Spring Boot) and how the frontend will be served. Record the decision and the alternatives considered in the choices and challenges document.

#### Acceptance criteria

- [ ] Backend: Go + Gin (decided)
- [ ] Frontend approach decided
- [ ] Decision and alternatives recorded in choices and challenges

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/01._Before/decide_on_a_framework.md

### Create a choices and challenges document

Labels: `docs`

#### Description

Create the document where every major choice and challenge is recorded: the options considered, pros and cons at the time, and a later reflection on how it turned out. Used for the exam.

#### Acceptance criteria

- [ ] Document created in the repository (e.g. `docs/choices_and_challenges.md`)
- [ ] First entries added (framework choice, Python 3 upgrade)

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/00._Meta_Course_Material/about_the_course.md

### Set up the kanban board and issue workflow

Labels: `chore`

#### Description

Create a GitHub Project board linked to the repository with columns Backlog, Ready, In Progress, In Review and Done. Create labels and milestones, and use one issue per branch and pull request.

#### Acceptance criteria

- [ ] Project board with the five columns
- [ ] Labels and milestones created
- [ ] Backlog issues created and placed in milestones
- [ ] PRs link their issue with `Closes #<number>`

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/kanban_github_project.md

### Set up the Go backend skeleton

Labels: `backend`, `chore`

#### Description

Create the Go module, a Gin server with a health endpoint, a first test, linting configuration and a CI workflow, so the rewrite can grow in small steps alongside the legacy code.

#### Acceptance criteria

- [ ] `go run ./cmd/server` starts the server
- [ ] `GET /health` returns 200
- [ ] `go.sum` committed
- [ ] CI workflow runs lint, vet, tests and build on PRs

### Port the search page and /api/search to Gin

Labels: `backend`, `feature`

#### Description

Implement `GET /` (search page) and `GET /api/search` in the Go backend with the same behaviour as the legacy app, using SQLite. Use parameterised queries instead of string formatting.

#### Acceptance criteria

- [ ] `GET /api/search?q=&language=` returns search results as JSON per the OpenAPI spec
- [ ] `GET /` renders the search page
- [ ] Queries are parameterised (no SQL injection)
- [ ] Tests for the endpoint

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/commence_the_rewrite.md

### Port user registration to Gin

Labels: `backend`, `feature`

#### Description

Implement `GET /register` and `POST /api/register` in the Go backend with the same validation as the legacy app. Store passwords with a modern hashing algorithm (e.g. bcrypt or argon2) instead of MD5.

#### Acceptance criteria

- [ ] Registration page and API endpoint work per the OpenAPI spec
- [ ] Same validation messages as legacy
- [ ] Passwords hashed with bcrypt/argon2
- [ ] Tests for success and validation errors

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/commence_the_rewrite.md

### Port login and logout to Gin

Labels: `backend`, `feature`

#### Description

Implement `GET /login`, `POST /api/login` and `GET /api/logout` with session handling in the Go backend.

#### Acceptance criteria

- [ ] Login and logout work per the OpenAPI spec
- [ ] Sessions stored securely (secret from environment variable)
- [ ] Tests for valid login, invalid username, invalid password and logout

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/commence_the_rewrite.md

### Port the about page and static files to Gin

Labels: `frontend`, `feature`

#### Description

Serve the about page, layout template and static files (CSS, images) from the Go backend.

#### Acceptance criteria

- [ ] `GET /about` renders
- [ ] CSS and images load
- [ ] Shared layout used by all pages

### Move configuration to environment variables (.env)

Labels: `backend`, `security`

#### Description

Secrets and configuration (secret key, database path, port) must not be hard-coded. Load them from environment variables, with a `.env` file for local development that is never committed.

#### Acceptance criteria

- [ ] No secrets in the code
- [ ] `.env` in `.gitignore`
- [ ] `.env.example` committed with all variables documented

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv

### Generate an OpenAPI specification from our own server

Labels: `backend`, `docs`, `mandatory`

#### Description

Generate an OpenAPI specification from our own Go code (e.g. with swaggo/swag) and compare it with the provided `openapi.json`. Part of Mandatory I: the analysis and hand-in must be written without AI.

#### Acceptance criteria

- [ ] Spec generated from the code, not written by hand
- [ ] Matches the provided `openapi.json`
- [ ] Spec committed and/or served by the backend

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/02._Conventions_OpenAPI_DotEnv/01._Assignments/02._After/generate_openapi_specification.md

## W03 - Cloud & deployment

_Deploy the application to a VM with a static IP._

### Add a pull request template

Labels: `chore`

#### Description

Create `.github/pull_request_template.md` so every PR describes what changed, why, how it was tested and which issue it closes.

#### Acceptance criteria

- [ ] Template in `.github/`
- [ ] Used by new PRs

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/01._Before/github_pr_template.md

### Create a VM with a static IP

Labels: `infrastructure`

#### Description

Create a virtual machine (e.g. Azure for Students) with a static public IP, SSH key login and only the necessary ports open.

#### Acceptance criteria

- [ ] VM running with static IP
- [ ] SSH with key, password login disabled
- [ ] Firewall/NSG only allows needed ports
- [ ] Setup steps documented

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/02._After/deploy.md

### Deploy the application to the VM

Labels: `infrastructure`

#### Description

Deploy the new backend to the VM so it is reachable on the static IP. Update `repositories.py` with the URLs.

#### Acceptance criteria

- [ ] App reachable from the internet
- [ ] App restarts automatically if it crashes or the VM reboots
- [ ] `repositories.py` PR with backend/frontend URLs

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/02._After/deploy.md

### Implement all routes from the OpenAPI specification

Labels: `backend`, `feature`

#### Description

Make sure every route in the provided OpenAPI spec exists in the new backend with the correct response type, even if some internals are still simple.

#### Acceptance criteria

- [ ] All routes in `openapi.json` respond with the right status and content type

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/03._Github_Actions_Cloud_Azure_Deploy/01._Assignments/02._After/keep_rewriting.md

## W04 - Software quality & CI

_Linting, CI, branching strategy, weather feature._

### Store secrets in GitHub Secrets

Labels: `ci-cd`, `security`

#### Description

Move all secrets needed by workflows (SSH keys, server address, tokens) into GitHub Secrets.

#### Acceptance criteria

- [ ] No secrets in workflow files
- [ ] Secrets documented by name (not value)

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/01._Before/define_github_secrets.md

### Add linting to the CI pipeline

Labels: `ci-cd`, `backend`

#### Description

Run static analysis on every pull request (golangci-lint for Go, plus linters for other file types if relevant). Decide whether to also lint before commit (pre-commit hook).

#### Acceptance criteria

- [ ] Linting runs on every PR
- [ ] PR fails if linting fails
- [ ] Decision about local/CI linting recorded

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/linting.md

### Choose and document a git branching strategy

Labels: `docs`, `mandatory`

#### Description

Choose a branching strategy, enforce it and reflect on it. Part of Mandatory I: the document must be written without AI.

#### Acceptance criteria

- [ ] Strategy chosen and followed
- [ ] Document answers: what, why, why not others, pros/cons experienced

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/choose_a_git_branching_strategy.md

### Add branch protection rules for main

Labels: `ci-cd`

#### Description

Protect `main` so changes only come in through pull requests with passing CI checks.

#### Acceptance criteria

- [ ] Direct pushes to `main` blocked
- [ ] Required status checks before merge

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/branch_protection_rules.md

### Implement the weather page and /api/weather

Labels: `backend`, `frontend`, `feature`

#### Description

Add a weather page and API endpoint showing a forecast from a third-party weather service, per the OpenAPI spec.

#### Acceptance criteria

- [ ] `GET /weather` and `GET /api/weather` work per the OpenAPI spec
- [ ] API key loaded from environment variable
- [ ] Errors from the external service handled

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/consumer_report.md

### Add a CI status badge to the README

Labels: `docs`, `optional`

#### Description

Show the status of the CI workflow on the repository front page.

#### Acceptance criteria

- [ ] Badge in `README.md` showing the workflow status for `main`

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/readme_badges.md

### Add software quality analysis (maintainability / technical debt)

Labels: `ci-cd`, `mandatory`

#### Description

Add a code quality tool (e.g. SonarCloud, Code Climate or similar) to the pipeline and fix the most prominent issues. The reflection is part of Mandatory II and must be written without AI.

#### Acceptance criteria

- [ ] Tool runs on the project (preferably in CI)
- [ ] Most prominent issues fixed
- [ ] Notes kept for the Mandatory II reflection

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/04._Sofware_Quality_Linting_CI/01._Assignments/02._After/software_quality.md

## W05 - Docker

_Dockerize the application, health monitoring._

### Dockerize the backend

Labels: `infrastructure`, `backend`

#### Description

Create a Dockerfile for the Go backend (multi-stage build, small final image, non-root user). The image must not contain the database or secrets.

#### Acceptance criteria

- [ ] `docker build` and `docker run` work
- [ ] Multi-stage build, small image
- [ ] No database or secrets in the image
- [ ] `.dockerignore` added

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/05._Docker_The_Simulation/01._Assignments/02._After/dockerize_now.md

### Set up health monitoring (e.g. Postman monitor)

Labels: `monitoring`

#### Description

Set up an external monitor that checks the deployed application regularly and alerts by email if it fails.

#### Acceptance criteria

- [ ] Monitor runs against the deployed app
- [ ] Alert received when it fails

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/05._Docker_The_Simulation/01._Assignments/02._After/setup_postman_monitoring.md

## W06 - Compose & Continuous Delivery

_Docker Compose, publish images, workflow strategy._

### Set up Docker Compose for development and production

Labels: `infrastructure`

#### Description

Create Compose files for development (hot reload) and production, with environment variables loaded securely.

#### Acceptance criteria

- [ ] `docker compose up` runs the app locally with hot reload
- [ ] Separate production setup
- [ ] Secrets not in Compose files

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/06._Docker_compose_Continuous_Delivery_DevOps/01._Assignments/02._After/docker_compose_continuous_delivery.md

### Implement Continuous Delivery: publish Docker images

Labels: `ci-cd`, `infrastructure`

#### Description

Build and publish the Docker image to a registry (e.g. GitHub Container Registry) from the pipeline when `main` changes.

#### Acceptance criteria

- [ ] Image built and pushed automatically on merge to `main`
- [ ] Images tagged with version/commit
- [ ] No secrets leaked in public images

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/06._Docker_compose_Continuous_Delivery_DevOps/01._Assignments/02._After/docker_compose_continuous_delivery.md

### Research and choose a workflow strategy

Labels: `docs`

#### Description

Research git workflows (feature branch, Gitflow, trunk-based, etc.) and decide how to work. Record the decision in choices and challenges.

#### Acceptance criteria

- [ ] Workflow chosen and recorded with pros and cons

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/06._Docker_compose_Continuous_Delivery_DevOps/01._Assignments/02._After/workflow_strategies.md

## W07 - DevOps culture

_Issue templates, reflection on being DevOps._

### Create issue templates

Labels: `chore`

#### Description

Create `.github/ISSUE_TEMPLATE/` with templates such as bug report and feature request.

#### Acceptance criteria

- [ ] At least one issue template
- [ ] Templates used for new issues

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/07._Guest_Lecture/01._Assignments/02._After/create_an_issue_template.md

### Reflect: how are we DevOps?

Labels: `docs`, `mandatory`

#### Description

Write down arguments for why the project is DevOps and what keeps it from being fully DevOps. Part of Mandatory II: must be written without AI.

#### Acceptance criteria

- [ ] Reflection written by me

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/07._Guest_Lecture/01._Assignments/02._After/how_are_you_devops.md

## W08 - Continuous Deployment

_Automatic deployment, smoke tests, FTS5, hadolint._

### Implement Continuous Deployment

Labels: `ci-cd`, `infrastructure`

#### Description

Deploy automatically to the VM when `main` changes. Aim for full CD: it should work on a fresh server with the needed tools installed, with all file transfers done by the workflow.

#### Acceptance criteria

- [ ] Merge to `main` deploys automatically
- [ ] Works on a fresh server
- [ ] Deployment steps documented

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/continuous_deployment.md

### Add a smoke test after deployment

Labels: `ci-cd`

#### Description

Check that the deployed system is operational after each deployment (e.g. curl the health and search endpoints).

#### Acceptance criteria

- [ ] Smoke test runs automatically after deploy
- [ ] Pipeline fails visibly if the smoke test fails

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/smoke_testing.md

### Lint the Dockerfile with hadolint

Labels: `ci-cd`, `infrastructure`

#### Description

Run hadolint locally and in the CI pipeline.

#### Acceptance criteria

- [ ] hadolint runs in CI
- [ ] Warnings fixed or consciously ignored

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/hadolint.md

### Use SQLite FTS5 for search

Labels: `database`, `backend`

#### Description

Replace the `LIKE` search with an FTS5 virtual table kept in sync with triggers, and rank results by relevance.

#### Acceptance criteria

- [ ] Search uses FTS5
- [ ] Triggers keep the FTS table in sync
- [ ] Pros/cons of LIKE vs FTS5 noted

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/fts5.md

### Log users in automatically after registration

Labels: `backend`, `feature`

#### Description

User feedback: users want to be logged in right after registering instead of being sent to the login page.

#### Acceptance criteria

- [ ] Successful registration logs the user in
- [ ] Test updated

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/user_feedback_survey.md

### Write a postmortem for an incident

Labels: `docs`, `optional`

#### Description

If a major incident happens, write a blameless postmortem: what happened, root cause, and how to prevent it.

#### Acceptance criteria

- [ ] Blameless postmortem written for at least one incident (if relevant)

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/08._Continuous_Deployment/01._Assignments/02._After/postmortem.md

## W09 - Testing & security

_Integration tests, HTTPS, hardening, security breach feature._

### Implement integration and end-to-end tests

Labels: `backend`, `ci-cd`

#### Description

Integration tests are required (e.g. API tests against a test database, Playwright E2E tests). Run them locally and in the pipeline.

#### Acceptance criteria

- [ ] Integration tests for the main flows (search, register, login)
- [ ] Tests run in CI

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/implement_tests.md

### Set up HTTPS with a domain

Labels: `infrastructure`, `security`

#### Description

Register a domain, point it at the VM and set up a TLS certificate (e.g. Let's Encrypt). Update `repositories.py` with the new URL.

#### Acceptance criteria

- [ ] Site served over HTTPS
- [ ] HTTP redirects to HTTPS
- [ ] Certificate renews automatically
- [ ] `repositories.py` updated

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/setup_https.md

### Harden the server with fail2ban

Labels: `infrastructure`, `security`

#### Description

Protect SSH against brute force with fail2ban, and make sure password login over SSH is disabled.

#### Acceptance criteria

- [ ] fail2ban running
- [ ] SSH password authentication disabled

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/fail2ban.md

### Add security scanning to the pipeline

Labels: `ci-cd`, `security`

#### Description

Scan code, dependencies and container images for vulnerabilities (e.g. govulncheck, Trivy, Snyk).

#### Acceptance criteria

- [ ] At least one security scanner in CI
- [ ] Found issues triaged

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/harden_yourself.md

### Security breach: force affected users to change password

Labels: `backend`, `security`, `feature`

#### Description

A hacker has leaked user data. Inform the affected users and force them to change their password before they can use the system again.

#### Acceptance criteria

- [ ] Affected users cannot use the system until they change password
- [ ] Users are informed

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/09._Testing_Security/01._Assignments/02._After/security_breach.md

## W10 - Databases & scraping

_Upgrade the database, indexing, scrape new content._

### Upgrade the database from SQLite

Labels: `database`, `infrastructure`

#### Description

Move to a database suited for the domain (e.g. PostgreSQL). Make an informed choice of database, ORM/query tool and migration tool, and discuss it publicly in GitHub Discussions.

#### Acceptance criteria

- [ ] New database running in the deployed setup
- [ ] Migrations versioned
- [ ] Data migrated from SQLite
- [ ] Choice recorded in GitHub Discussions / choices and challenges

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/10._Databases_ORM_Data_scraping_Web_crawling/01._Assignments/02._After/upgrade_the_database.md

### Add database indexes

Labels: `database`

#### Description

Create indexes where they help, and preferably measure performance before and after.

#### Acceptance criteria

- [ ] Indexes created via migrations
- [ ] Before/after measurement noted (optional)

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/10._Databases_ORM_Data_scraping_Web_crawling/01._Assignments/02._After/indexing.md

### Log searches and scrape new content

Labels: `backend`, `database`, `feature`

#### Description

Log what users search for, then scrape and index web pages based on that, so search covers more than the 2009 programming articles.

#### Acceptance criteria

- [ ] Search queries logged
- [ ] Scraper chosen and implemented
- [ ] New pages added to the database and searchable

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/10._Databases_ORM_Data_scraping_Web_crawling/01._Assignments/02._After/let_them_search.md

## W11 - Logging & monitoring

_Monitoring of users and the system._

### Set up monitoring with a dashboard

Labels: `monitoring`, `infrastructure`

#### Description

Collect metrics about users and the system (e.g. Prometheus + Grafana) and show them on a dashboard. Choose metrics that answer real questions about the system. Update `repositories.py` with the dashboard URL.

#### Acceptance criteria

- [ ] Metrics exposed by the backend
- [ ] Dashboard reachable
- [ ] Chosen metrics and reasons written down
- [ ] `repositories.py` updated

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/11._Searching_Logging_Monitoring_Serverless/01._Assignments/02._After/monitoring.md

### Monitoring realization

Labels: `monitoring`, `docs`, `mandatory`

#### Description

Describe something the monitoring made you realize and fix. Part of Mandatory II: must be written without AI.

#### Acceptance criteria

- [ ] Realization and fix documented by me

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/11._Searching_Logging_Monitoring_Serverless/01._Assignments/02._After/monitoring_realization.md

### Version control reflection (Mandatory II)

Labels: `docs`, `mandatory`

#### Description

Reflect on how version control has been used in the project (branching, PRs, releases). Part of Mandatory II: must be written without AI.

#### Acceptance criteria

- [ ] Reflection written by me

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/00._Mandatories/mandatory_II.md

## W12 - Infrastructure as Code

_Maintenance, optional Terraform._

### Prioritise maintenance tasks

Labels: `chore`

#### Description

Go through the backlog: bugs, performance, security patches, documentation, backups. Reprioritise and finish what matters most.

#### Acceptance criteria

- [ ] Backlog reprioritised
- [ ] Backup/restore of the database in place

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/12._Infrastructure_as_Code/01._Assignments/02._After/software_maintenance.md

### Describe infrastructure as code with Terraform

Labels: `infrastructure`, `optional`

#### Description

Recreate (parts of) the infrastructure with Terraform.

#### Acceptance criteria

- [ ] Terraform config for the VM/network committed (without secrets)

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/12._Infrastructure_as_Code/01._Assignments/02._After/your_infrastructure_as_code.md

## W13 - Deployment strategy & SLA

_Deployment strategy, SLA, preparing for the exam._

### Consider a deployment strategy

Labels: `infrastructure`, `docs`

#### Description

Discuss deployment strategies (blue-green, rolling, canary) and scaling for high availability. Implementation is not required, but the considerations must be written down for the exam.

#### Acceptance criteria

- [ ] Strategy and considerations recorded in choices and challenges

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/13._Deployment_Strategies_Orchestration_Maintenance/01._Assignments/02._After/consider_a_deployment_strategy.md

### Write and publish an SLA

Labels: `docs`

#### Description

Create and publish a service level agreement (scope, availability, support, compensation). Add the link to `repositories.py`.

#### Acceptance criteria

- [ ] SLA published
- [ ] Link added to `repositories.py`

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/13._Deployment_Strategies_Orchestration_Maintenance/01._Assignments/02._After/service_level_agreement.md

### Rebuild the system from scratch

Labels: `infrastructure`, `optional`

#### Description

Take down the system (or build a parallel one) and recreate it from the documentation and automation, to make sure it can be redeployed for the exam.

#### Acceptance criteria

- [ ] System recreated from scratch using the docs
- [ ] Documentation updated with what was missing

#### Course material

https://github.com/who-knows-inc/EK_DAT_DevOps_2026_Autumn/blob/main/00._Course_Material/13._Deployment_Strategies_Orchestration_Maintenance/01._Assignments/02._After/take_down_your_system.md
