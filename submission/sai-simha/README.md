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
k8s/                               — Kubernetes manifests (workloads)
infra/terraform/                   — IaC (namespace, secrets, configmap)
scripts/smoke-test.sh              — end-to-end validation
Makefile                           — automation targets
```

### Design Decisions

- **Standard library HTTP server** with Go 1.22 path-value routing (`{id}` patterns) — no framework dependencies.
- **Structured JSON logging** via `log/slog` for machine-parseable output.
- **Graceful shutdown** on SIGINT/SIGTERM with a 15-second drain period.
- **Layered architecture**: handler → service → repository. Handlers stay thin; validation lives in the service layer; persistence is behind an interface for testability.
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
- `log_level` — one of `DEBUG`, `INFO`, `WARN`, `ERROR` (case-insensitive)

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

## Quick Start

```bash
cd submission/sai-simha

# 1. Create local cluster
make cluster

# 2. Provision namespace, secrets, configmap via Terraform
make infra

# 3. Build image and load into kind
make load

# 4. Deploy PostgreSQL and application
make deploy-workloads

# 5. Wait for rollouts
make wait

# 6. Run smoke tests
make smoke
```

Or run everything in one command:

```bash
make all
```

### Without Terraform

If Terraform is unavailable, deploy using raw manifests:

```bash
make cluster
make load
make deploy-manifests
make wait
make smoke
```

## Running Tests

```bash
make go-test     # unit tests with race detector
make go-lint     # gofmt + go vet
make tf-validate # terraform fmt + validate
```

## Configuration

| Variable      | Source    | Default     | Description                  |
|---------------|----------|-------------|------------------------------|
| `APP_PORT`    | ConfigMap| `8080`      | HTTP listen port             |
| `LOG_LEVEL`   | ConfigMap| `INFO`      | Log level (DEBUG/INFO/WARN/ERROR) |
| `DATABASE_URL`| Secret   | —           | PostgreSQL connection string |

### How config is supplied

Non-sensitive values (`APP_PORT`, `LOG_LEVEL`) are injected via a Kubernetes ConfigMap using `envFrom`. Sensitive values (`DATABASE_URL`) come from a Kubernetes Secret referenced as an environment variable.

### How secrets are handled locally

For local development, credentials are stored in plaintext in `k8s/secret.yaml` (using `stringData`) and in Terraform variables with defaults. This is acceptable for local-only clusters.

**For production**: secrets would be managed via a secrets manager (e.g., HashiCorp Vault, AWS Secrets Manager) with Kubernetes External Secrets Operator or sealed-secrets. Terraform variables would have no defaults and be supplied via CI/CD pipelines or a secrets backend.

## Infrastructure Design

### Cluster

**kind** (Kubernetes in Docker) — lightweight, fast to start, runs entirely in Docker. Chosen for local reproducibility without requiring a cloud provider.

### Database provisioning

PostgreSQL runs as a **StatefulSet** with a **PersistentVolumeClaim** for data durability across pod restarts. A headless Service provides stable DNS (`postgres.config-service.svc.cluster.local`).

### Terraform scope

Terraform manages infrastructure-level concerns:
- Namespace creation
- Secret provisioning (database credentials)
- ConfigMap provisioning (app configuration)

Workload deployments (StatefulSet, Deployment, Service) are managed via `kubectl apply` with YAML manifests, keeping a clean separation between infrastructure provisioning and application deployment.

### Networking

- PostgreSQL: headless `ClusterIP: None` Service for StatefulSet DNS.
- Application: `ClusterIP` Service, accessed locally via `kubectl port-forward`.
- For production: an Ingress controller or LoadBalancer Service would expose the API.

## Operational Readiness

### Health checks

- **Liveness probe**: `GET /ping` — verifies the process is alive and can reach the database. Failure triggers a pod restart.
- **Readiness probe**: `GET /ping` — identical check; failure removes the pod from Service endpoints.
- PostgreSQL has its own `pg_isready` probes.

### What happens when the database is unavailable

- **On startup**: the application retries the database connection up to 5 times with exponential backoff (2s, 4s, 6s, 8s, 10s). This handles the common case where the app starts before PostgreSQL is fully ready.
- `/ping` returns `503 Service Unavailable`
- The readiness probe fails, so the pod is removed from the Service — no traffic is routed to an unhealthy instance.
- Write endpoints return `500` with a generic error message (internal details are never leaked to the client).

### Rollout/restart

- Deployments use the default `RollingUpdate` strategy.
- StatefulSet uses `OrderedReady` pod management.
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
├── cmd/main.go              # application entrypoint
├── internal/                # Go packages (handler, service, repository, domain)
├── migrations/              # reference SQL migration
├── k8s/                     # Kubernetes manifests (workloads)
├── infra/terraform/         # IaC (namespace, secrets, configmap)
├── scripts/smoke-test.sh    # end-to-end smoke tests
├── Dockerfile               # multi-stage container build
├── Makefile                 # automation targets
└── README.md                # this file
```

**Why this layout**: Go code follows the standard `cmd/` + `internal/` convention. Infrastructure is separated into `infra/terraform/` (provisioning) and `k8s/` (deployment), making ownership and change boundaries clear. The Makefile ties everything together into a reproducible workflow.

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

This deletes the kind cluster and all associated resources.
