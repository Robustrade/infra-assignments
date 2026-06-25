# Config Service

A Kubernetes-native configuration management service written in Go, backed by PostgreSQL.

## Architecture

```
cmd/main.go                        — entrypoint, dependency wiring, graceful shutdown
internal/domain/config.go          — Config struct (shared data type)
internal/repository/repository.go  — Repository interface + ErrNotFound
internal/repository/postgres.go    — PostgreSQL implementation (parameterized queries)
internal/service/service.go        — business logic, input validation
internal/handler/handler.go        — HTTP handlers (thin, delegates to service)
migrations/001_create_configs.sql  — reference SQL schema
charts/config-service/             — Helm chart for the application
infra/terraform/                   — IaC (Kind cluster, PostgreSQL Helm, app Helm)
scripts/smoke-test.sh              — end-to-end validation
Makefile                           — automation targets
```

### Design Decisions

- **Standard library HTTP server** with Go 1.22 path-value routing (`{id}` patterns) — no framework dependencies.
- **Structured JSON logging** via `log/slog` for machine-parseable output.
- **Graceful shutdown** on SIGINT/SIGTERM with a 15-second drain period.
- **Layered architecture**: handler -> service -> repository. Handlers stay thin; validation lives in the service layer; persistence is behind an interface for testability.
- **Auto-migration on startup**: the app creates the `configs` table if it doesn't exist, keeping the deployment simple for local use.

## API

| Method | Path           | Description                          |
|--------|----------------|--------------------------------------|
| GET    | `/ping`        | Health check — returns `pong`        |
| GET    | `/configs/{id}`| Retrieve a config by its identifier  |
| POST   | `/configs`     | Create or update a config (upsert)   |

### GET /ping

Returns `pong` with status `200` if the service and database are healthy.
Returns `503` if the database connection is down.

### GET /configs/{id}

- `id` is a free-form string identifier (e.g., `cfg_1`).
- Returns `200` with the config JSON if found.
- Returns `404` with `{"error": "config not found"}` if the id doesn't exist.

### POST /configs

Accepts a JSON body to create or update a config record:

```json
{
  "id": "cfg_1",
  "host": "localhost",
  "port": 8080,
  "app_name": "config-service",
  "log_level": "INFO"
}
```

**Upsert behavior**: if a config with the given `id` exists, all fields are overwritten and `updated_at` is refreshed. If it doesn't exist, a new record is created.

**Validation rules**:
- `id`, `host`, `app_name` — required, non-empty strings
- `port` — integer between 1 and 65535
- `log_level` — one of `TRACE`, `DEBUG`, `INFO`, `WARN`, `ERROR`, `FATAL` (case-insensitive)

Returns `400` with an error message on validation failure.

## Database

### Schema

```sql
CREATE TABLE IF NOT EXISTS configs (
    id         TEXT PRIMARY KEY,
    host       TEXT NOT NULL,
    port       INTEGER NOT NULL CHECK (port > 0 AND port <= 65535),
    app_name   TEXT NOT NULL,
    log_level  TEXT NOT NULL DEFAULT 'INFO',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_configs_app_name ON configs (app_name);
```

**Why this schema**:
- `TEXT` primary key allows human-readable identifiers like `cfg_1`.
- `CHECK` constraint on port enforces valid range at the database level.
- `created_at`/`updated_at` timestamps enable auditing and debugging.
- Index on `app_name` supports lookup-by-application queries.

**Migration strategy**: the application runs `CREATE TABLE IF NOT EXISTS` on startup. For a production system, a dedicated migration tool (e.g., golang-migrate) with versioned SQL files and an init container would be preferred.

## Prerequisites

- Go 1.22+
- Docker
- [kind](https://kind.sigs.k8s.io/)
- kubectl
- Terraform >= 1.8
- Helm 3

## Quick Start

```bash
cd submission/sai-simha

# Full setup — cluster, build, deploy, test (one command)
make all
```

`make all` is **idempotent** — it can be run repeatedly without errors. If the cluster already exists, creation is skipped. Terraform detects no-change state and applies nothing. This ensures  the full workflow can be re-run at any time without needing `make clean` first.

Or step by step:

```bash
# 1. Create Kind cluster
make cluster

# 2. Build container image and load into Kind
make load

# 3. Deploy PostgreSQL (Bitnami Helm) + app (custom Helm) via Terraform
make deploy

# 4. Wait for rollouts
make wait

# 5. Run smoke tests
make smoke
```

## Running Tests

```bash
make go-test     # unit tests with race detector
make go-lint     # gofmt + go vet
make tf-validate # terraform fmt + validate
make smoke       # end-to-end smoke tests (requires running cluster)
```

### Smoke test coverage

The smoke test (`scripts/smoke-test.sh`) validates both happy-path and failure scenarios:

- **Health**: `GET /ping` returns `pong`
- **Create**: `POST /configs` creates a config and returns it
- **Read**: `GET /configs/{id}` retrieves the created config
- **Update**: `POST /configs` with the same `id` updates fields (upsert)
- **Persistence**: `GET` after update confirms changes are persisted
- **Not found**: `GET /configs/nonexistent` returns `404`
- **Missing fields**: `POST` with incomplete body returns `400`
- **Invalid log_level**: rejects values outside `TRACE, DEBUG, INFO, WARN, ERROR, FATAL`
- **Invalid port**: rejects port outside 1–65535
- **Empty host**: rejects empty host string
- **Malformed JSON**: rejects unparseable request body

## CI/CD

A GitHub Actions pipeline is defined in `.github/workflows/ci.yml` with five parallel jobs:

| Job | What it checks |
|-----|---------------|
| **Go Lint** | `gofmt` formatting + `go vet` static analysis |
| **Go Test** | Unit tests with race detector (`-count=1 -race`) |
| **Terraform Validate** | `fmt -check`, `init`, `validate` on IaC |
| **Helm Lint** | `helm lint` on the application chart |
| **Docker Build** | Verifies the container image builds successfully |
| **Integration Test** | Runs `make all` end-to-end (Kind cluster, build, deploy, smoke tests) |

The integration job runs after all lint/validate/build jobs pass. It provisions a Kind cluster on the runner and executes the full deployment pipeline including smoke tests.

The database password is supplied via the `DB_PASSWORD` GitHub Actions secret — configure it under **Settings > Secrets and variables > Actions** in the repository.

The pipeline triggers on pushes to `main` and pull requests that touch `submission/sai-simha/`. A shared repo-level pipeline (`.github/workflows/infra-pr-checks.yml`) additionally runs security scans (gosec, Trivy, gitleaks) and Kubernetes manifest validation.

## Configuration

| Variable      | Source    | Default     | Description                  |
|---------------|----------|-------------|------------------------------|
| `APP_PORT`    | ConfigMap| `8080`      | HTTP listen port             |
| `LOG_LEVEL`   | ConfigMap| `INFO`      | Log level (TRACE/DEBUG/INFO/WARN/ERROR/FATAL) |
| `DATABASE_URL`| Secret   | —           | PostgreSQL connection string |

### How config is supplied

Non-sensitive values (`APP_PORT`, `LOG_LEVEL`) are injected via a Kubernetes ConfigMap created by the application Helm chart using `envFrom`. Sensitive values (`DATABASE_URL`) come from a Kubernetes Secret managed by Terraform, referencing the Helm-deployed PostgreSQL service.

### How secrets are handled locally

The `db_password` Terraform variable has **no default** — it must be explicitly supplied. During `make deploy`, the user is **prompted interactively** for the database password (input is hidden). To skip the prompt, pass it via the command line or environment:

```bash
# Interactive (prompts for password)
make deploy

# Non-interactive
make deploy DB_PASSWORD=my-secure-password
# or
export TF_VAR_db_password=my-secure-password
cd infra/terraform && terraform apply
```

**For production**: secrets would be managed via a secrets manager (e.g., HashiCorp Vault, AWS Secrets Manager) with Kubernetes External Secrets Operator or sealed-secrets. The `TF_VAR_db_password` would be injected by CI/CD pipelines — never stored in source control.

## Infrastructure Design

### Cluster

**Kind** (Kubernetes in Docker) provisioned via the `kind` CLI. The cluster lifecycle is managed separately from the on-cluster resources — this avoids the Terraform provider chicken-and-egg problem (kubernetes/helm providers cannot initialize until the cluster exists) and follows the standard Kind workflow. Terraform then targets the running cluster via kubeconfig.

### Database provisioning

PostgreSQL is deployed via the **Bitnami PostgreSQL Helm chart** through Terraform's `helm_release` resource. This provides:
- Production-grade defaults (health checks, security context, resource limits)
- PersistentVolumeClaim for data durability
- Configurable auth via Terraform variables
- Stable DNS at `postgres-postgresql.<namespace>.svc.cluster.local`

### Application deployment

The config-service is packaged as a **custom Helm chart** (`charts/config-service/`) and deployed via Terraform's `helm_release`. The chart manages:
- Deployment with security context (non-root, read-only rootfs)
- Service (ClusterIP)
- ConfigMap for non-sensitive configuration
- Liveness and readiness probes

### Terraform scope

The infrastructure lifecycle is split between two tools:
- **Kind CLI**: cluster creation and deletion
- **Terraform**: all on-cluster resources — namespace (`hashicorp/kubernetes`), PostgreSQL (Bitnami Helm chart via `hashicorp/helm`), application secret (DATABASE_URL), and application deployment (custom Helm chart via `hashicorp/helm`)

### Networking

- PostgreSQL: ClusterIP Service created by the Bitnami chart.
- Application: ClusterIP Service, accessed locally via `kubectl port-forward`.
- For production: an Ingress controller or LoadBalancer Service would expose the API.

## Operational Readiness

### Health checks

- **Liveness probe**: `GET /ping` — verifies the process is alive and can reach the database. Failure triggers a pod restart.
- **Readiness probe**: `GET /ping` — identical check; failure removes the pod from Service endpoints.
- PostgreSQL has its own probes configured by the Bitnami chart.

### What happens when the database is unavailable

- **On startup**: the application retries the database connection up to 5 times with exponential backoff (2s, 4s, 6s, 8s, 10s). This handles the common case where the app starts before PostgreSQL is fully ready.
- `/ping` returns `503 Service Unavailable`
- The readiness probe fails, so the pod is removed from the Service — no traffic is routed to an unhealthy instance.
- Write endpoints return `500` with a generic error message (internal details are never leaked to the client).

### Rollout/restart

- Deployments use the default `RollingUpdate` strategy.
- `make deploy` waits for rollout completion before running smoke tests.

### Security

- Application container runs as non-root (`runAsUser: 65532`) with a read-only root filesystem.
- No privilege escalation allowed.
- All SQL queries use parameterized statements to prevent injection.
- Distroless base image minimizes attack surface.

## Observability

- **Structured JSON logs** via `log/slog` — every log line includes structured fields for parsing by log aggregators.
- **Startup logging**: database connection, migration execution, and server start are all logged.
- **Request-level error logging**: failed database operations log the error and affected config ID.
- **Probes**: liveness and readiness probes surface health to Kubernetes.

**Next steps for production**:
- Add a `/metrics` endpoint with Prometheus-compatible metrics (request count, latency histograms, error rates).
- Add request tracing with OpenTelemetry.
- Add a Grafana dashboard for request throughput and database connection pool stats.

## Repository Structure

```
submission/sai-simha/
├── cmd/main.go                  # application entrypoint
├── internal/                    # Go packages (handler, service, repository, domain)
├── migrations/                  # reference SQL migration
├── charts/config-service/       # Helm chart for the application
├── infra/terraform/             # IaC (Kind cluster, PostgreSQL, app deployment)
├── scripts/smoke-test.sh        # end-to-end smoke tests
├── Dockerfile                   # multi-stage container build
├── Makefile                     # automation targets
└── README.md                    # this file
```

**Why this layout**: Go code follows the standard `cmd/` + `internal/` convention. The Helm chart lives in `charts/` following Helm conventions. Infrastructure is centralized in `infra/terraform/` managing the full lifecycle — from cluster creation through database and application deployment. The Makefile ties everything together into a reproducible workflow.

## Known Limitations

- **Single-replica PostgreSQL**: not highly available. Production would use a managed database or an operator like CloudNativePG.
- **No TLS**: local-only setup uses plaintext connections. Production would terminate TLS at an ingress or sidecar.
- **Startup migration**: suitable for single-instance deployments. Multi-replica deployments need a migration job or init container with advisory locking.
- **No rate limiting or authentication**: the API is open. Production would add middleware for auth and rate limiting.
- **Local secrets in plaintext**: acceptable for development; production needs a secrets manager.

## Cleanup

```bash
make clean
```

This runs `terraform destroy` and deletes the Kind cluster along with all associated resources.
