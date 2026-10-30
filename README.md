# ai-cv-evaluator

Backend service that ingests a candidate CV + project report, evaluates against a job description + study case brief, and returns structured results. Built with Go and Clean Architecture.

## Admin UI & Dashboards

### Production Site & Admin Login

- **Production site**: https://example.com
- **Admin Dashboard**: https://example.com/app/dashboard
- **SSO Login** (Authelia):
  - Username: `admin`
  - Password: `admin123`

### Observability Stack — not deployed

Grafana, Prometheus, Loki, Jaeger, OTEL, Promtail, cAdvisor and Mailpit sit behind a compose
`profiles: ["observability"]` gate and are **not started by a production deploy**. They do not fit
the host's memory budget. The production URLs these dashboards would live at return nothing today.
See [Observability was deprecated in production](knowledge/decisions/observability-was-deprecated-in-production.md).

They do run locally (see Local Development below) and in production only when started explicitly
with `--profile observability`. Dashboards available: HTTP Metrics (RED), Job Queue Metrics, AI
Provider Metrics (p50/p95/p99/max latency, token usage, request rates), Request Drilldown.

### AI Metrics Features

- **Token Counting**: Accurate LLM token counting using `tiktoken-go` (Go port of OpenAI's
  tiktoken)
- **Latency Percentiles**: p50, p95, p99, and max latency tracking for AI provider calls
- **Provider Metrics**: Request rates and response times by provider (Groq, OpenRouter, OpenAI)
- **Prometheus Metrics**: `ai_tokens_total`, `ai_requests_total`, `ai_request_duration_seconds`

### Local Development

- **Frontend**: http://localhost:3001 (Vue 3 + Vite with HMR)
- **Backend API**: http://localhost:8080
- **Grafana**: http://localhost:3000
- **Prometheus**: http://localhost:9090
- **Jaeger**: http://localhost:16686
- **Redpanda Console**: http://localhost:8090

## Status

- **CI (unit tests, 80% coverage gate, dev Playwright)**
  [![CI](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/ci.yml)
- **Coverage (Codecov)**
  [![codecov](https://codecov.io/gh/fairyhunter13/ai-cv-evaluator/branch/main/graph/badge.svg)](https://codecov.io/gh/fairyhunter13/ai-cv-evaluator)
- **Security Scans** [![Security
  Scans](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/security.yml)
- **Docker Publish** [![Docker
  Publish](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/docker-publish.yml/badge.svg)](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/docker-publish.yml)
- **Secrets Healthcheck** [![Secrets
  Healthcheck](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/secrets-healthcheck.yml/badge.svg)](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/secrets-healthcheck.yml)
- **Deploy (strict semantic versioning required)**
  [![Deploy](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/deploy.yml/badge.svg)](https://github.com/fairyhunter13/ai-cv-evaluator/actions/workflows/deploy.yml)

## 📚 Documentation

| Document | What it covers |
|---|---|
| [Architecture](docs/architecture/ARCHITECTURE.md) | System design, layering, the evaluation pipeline |
| [Frontend development](docs/development/FRONTEND_DEVELOPMENT.md) | Admin frontend setup and workflow |
| [Operations](docs/operations.md) | Running it in production |
| [Observability](docs/observability.md) | Metrics, traces, dashboards (opt-in profile, not deployed) |
| [Data retention](docs/data-retention.md) | What is stored, for how long |
| [SSO rate limiting](docs/security/SSO_RATE_LIMITING.md) | Auth gate behaviour |

## Quick Start

- Prereqs: Docker, Docker Compose, Go 1.24+, Node.js 18+
- Set up env for dev (one of):
  ```bash
  cp .env.sample .env
  # or, if available
  make decrypt-env   # uses secrets/env.sops.yaml -> .env
  ```

### Development Environment
```bash
# Start complete development environment
make dev-full
```
This starts:
- Backend services (PostgreSQL, Redpanda, Qdrant, Tika)
- **Database migrations run automatically** via Docker Compose dependencies
- Backend API server (port 8080)
- Frontend development server with HMR (port 3001)
- Redpanda Console (port 8090)

### Production Deployment
```bash
# Start production environment
docker compose -f docker-compose.prod.yml up -d
```
- **Database migrations run automatically** before app services start
- Backend API server
- Frontend (served by Nginx)
- Worker containers
- All supporting services

### API Endpoints
- `POST /v1/upload` (multipart: `cv`, `project`)
- `POST /v1/evaluate` (JSON)
- `GET /v1/result/{id}`
- `GET /healthz`, `GET /readyz`, `GET /metrics`
- `GET /openapi.yaml`
- Admin API: `POST /admin/token`, `GET /admin/api/status`

## API (Contract-first)
See `api/openapi.yaml` for the complete schema. Examples:

- POST `/v1/evaluate` request
  ```json
  {
    "cv_id": "...",
    "project_id": "...",
    "job_description": "...",
    "study_case_brief": "..."
  }
  ```
- Queued response
  ```json
  { "id": "456", "status": "queued" }
  ```
- Completed response
  ```json
  {
    "id": "456",
    "status": "completed",
    "result": {
      "cv_match_rate": 0.82,
      "cv_feedback": "...",
      "project_score": 7.5,
      "project_feedback": "...",
      "overall_summary": "..."
    }
  }
  ```

## Architecture
- **Split Architecture**: Separate server, worker, and frontend containers for optimal scalability
- **Server Container**: Handles HTTP requests, file uploads, and job creation (API-only)
- **Worker Container**: Single optimized worker tuned for free-tier AI providers
	- **1 concurrent worker by default** (`CONSUMER_MAX_CONCURRENCY=1`) for Groq/OpenRouter free tiers
	- Safe to increase `CONSUMER_MAX_CONCURRENCY` in higher-capacity environments when needed
	- Handles all 8 Kafka partitions with dynamic internal scaling when concurrency > 1
	- Exactly-once processing with auto-commit offsets
	- Push-based delivery for immediate job processing
	- Simplified deployment (single worker vs previous 4-worker setup)
- **Frontend Container**: Vue 3 + Vite admin dashboard with Hot Module Replacement
- **Queue System**: Redpanda (Kafka-compatible) for reliable message delivery
  - 8 partitions for parallel processing within single worker
  - Redpanda Console for monitoring topics, consumer groups, and messages
  - Modern SPA with Tailwind CSS styling
  - API communication with backend via HTTP
  - Development: HMR-enabled dev server (port 3001)
  - Production: Static files served by Nginx
- **Clean Architecture** in `internal/` with ports and adapters:
  - `domain/` entities, errors, ports (Queue, AIClient, TextExtractor)
  - `usecase/` orchestration services
  - `adapter/` http, repo (pgx), queue (redpanda), textextractor (Tika), observability, vector (Qdrant)
- **Async Processing**: Redpanda/Kafka queue with worker processes
- **Text Extraction**: Out-of-process using Apache Tika container
- **Observability**: OpenTelemetry traces + Prometheus metrics

See `docs/README.md` for complete documentation index and `docs/architecture/ARCHITECTURE.md` for detailed diagrams.

## Secrets and SOPS

This repository uses SOPS (with age) to encrypt sensitive files so they can be committed safely.

- Encrypted artifacts (all under `secrets/`):
  - `secrets/env.sops.yaml` – encrypted development environment configuration
  - `secrets/env.production.sops.yaml` – encrypted production environment configuration
  - `secrets/project.md.sops` and `secrets/project.md.enc` – encrypted study case project brief
  - `secrets/rfc/**.sops` – encrypted RFC submission markdowns
  - `secrets/cv/**.sops` – encrypted CV files (optimized + original)
- Plaintext counterparts such as `.env`, `.env.production`, and `submissions/**` (CVs, RFCs,
  project.md) are **gitignored** and should not be committed.

### Local prerequisites
- Install `sops` and `age`.
- Ensure your age private key exists at `~/.config/sops/age/keys.txt`.
- Your public recipient is printed by:
  ```bash
  age-keygen -y ~/.config/sops/age/keys.txt
  ```

### Decrypt
- Dev/prod env (recommended):
  ```bash
  # From secrets/env.sops.yaml -> .env
  make decrypt-env

  # From secrets/env.production.sops.yaml -> .env.production
  make decrypt-env-production
  ```
- Project brief (for local inspection):
  ```bash
  # From secrets/project.md.enc -> submissions/project.md
  make decrypt-project
  ```

### Edit and re-encrypt
For `secrets/project.md.sops` (binary), decrypt to plaintext, edit, then re-encrypt:
```bash
# decrypt to plaintext, edit it
SOPS_AGE_KEY_FILE="$HOME/.config/sops/age/keys.txt" \
  sops -d --input-type binary --output-type binary secrets/project.md.sops > submissions/project.md

# re-encrypt to .sops using your age key (or use Makefile target for .enc)
SOPS_AGE_KEY_FILE="$HOME/.config/sops/age/keys.txt" \
  sops --encrypt --input-type binary --output-type binary submissions/project.md > secrets/project.md.sops
```

For env files, you can edit the encrypted YAML in place and SOPS will re-encrypt on save:
```bash
sops secrets/env.sops.yaml
# or
sops secrets/env.production.sops.yaml
```

### CI/CD
- Store the age private key in a secret (e.g., `SOPS_AGE_KEY`).
- In CI, write the key to `~/.config/sops/age/keys.txt`, then use Make targets to decrypt:
  ```bash
  make decrypt-env           # for dev/test
  make decrypt-env-production  # for production deploy
  ```
- See the CI rules for full examples in `.github/workflows/ci.yml` and `.github/workflows/deploy.yml`.

## Observability
- Metrics:
  - HTTP: `http_requests_total`, `http_request_duration_seconds`
  - Queue: `jobs_enqueued_total`, `jobs_processing`, `jobs_completed_total`, `jobs_failed_total`
- Evaluation distributions: `evaluation_cv_match_rate` [0..1], `evaluation_project_score` [1..10]
- Traces:
  - HTTP, DB, queue worker spans; export via OTLP (`OTEL_EXPORTER_OTLP_ENDPOINT`).

## RAG Seeding
- Seed files live under `configs/rag/`.
- Supported YAML shapes:
  - `items: ["...", "..."]` (list of strings)
  - `texts: ["...", "..."]` (list of strings)
  - `data: [{text: "...", type: rubric|job|..., section: "...", weight: 0.30}]`
- Metadata is carried to Qdrant payload as `source`, `type`, `section`, `weight` and used for simple re-ranking (by `weight` desc).
- Seed both corpora with:
  ```bash
  make seed-rag  # requires QDRANT_URL (defaults http://localhost:6333); uses configured embeddings (e.g., OPENAI_API_KEY)
  ```

## Testing
- Unit tests:
  ```bash
  make test
  ```
- E2E (tagged):
  ```bash
  make test-e2e     # single-job test against an already running stack
  make run-e2e-ci   # start the stack with the fake provider, run the test, clean up
  make run-e2e-live # same, against live providers (manual, spends quota)
  ```

## Deployment (Overview)
- CI validates code, tests, and builds the container.
- Deploy via GitHub Actions to a Docker-capable VPS using SSH keys.
- **Database migrations run automatically** via dedicated migration container.
- App runs behind Docker Compose, with Postgres, Redpanda, Qdrant, and Tika on internal network.

## Configuration
Environment variables (see `.env.sample`):
- Core: `APP_ENV`, `PORT`, `DB_URL`, `KAFKA_BROKERS`
- AI: `OPENROUTER_API_KEY`, `OPENROUTER_API_KEY_2`, `OPENAI_API_KEY`, etc.
- Vector DB: `QDRANT_URL`, `QDRANT_API_KEY`
- Extractor: `TIKA_URL`
- Observability: `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`
- Limits & CORS: `MAX_UPLOAD_MB`, `RATE_LIMIT_PER_MIN`, `CORS_ALLOW_ORIGINS`
	- Queue / AI safety: `CONSUMER_MAX_CONCURRENCY` (defaults to 1), `OPENROUTER_MIN_INTERVAL` (defaults to 5s) for free-tier-friendly throughput
- Frontend: `FRONTEND_SEPARATED` (enables API-only mode)

- Notes:
- Groq chat uses an internal curated list of models (for example, `llama-3.1-8b-instant`,
  `llama-3.3-70b-versatile`). Groq model selection and fallback are automatic and not configurable
  via environment variables.
- OpenRouter chat uses free models discovered from the OpenRouter API; there is no fixed chat
  model environment variable.
- Embeddings are performed via OpenAI; set `OPENAI_API_KEY` and `EMBEDDINGS_MODEL` (default
  `text-embedding-3-small`). If `OPENAI_API_KEY` is not set, embeddings and RAG are skipped.
- E2E tests (`make run-e2e-ci`) call a local fake provider (`cmd/fakeai`, wired by
  `docker-compose.e2e-fake.yml`), so they cost nothing and need no provider keys. Run
  `make run-e2e-live` by hand for a smoke test against the live providers; it needs
  `OPENROUTER_API_KEY` (and `OPENAI_API_KEY` for RAG).
- Frontend separation: Set `FRONTEND_SEPARATED=true` to enable API-only backend mode.

