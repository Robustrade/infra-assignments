# Config Service

A small HTTP configuration service backed by PostgreSQL, deployed to a local Kubernetes (k3d) cluster. Terraform provisions the cluster itself, then provisions PostgreSQL and the application as two ordered Helm releases.

## Architecture

```
cmd/config-service/main.go       — entrypoint: config load, DB connect+retry, router, graceful shutdown
internal/config/                 — environment variable loading
internal/domain/                  — Config struct + validation rules
internal/handler/                 — HTTP layer (thin: parse, delegate, respond) + request logging middleware
internal/service/                 — business logic: validation, upsert/get, readiness check
internal/repository/              — storage interface; Postgres implementation + in-memory fake for tests
migrations/                        — golang-migrate SQL files, loaded into a ConfigMap by Terraform, applied by an init container on every rollout
helm/application/                  — the application's own Helm chart (Deployment, Service, ConfigMap)
helm/postgres/local-values.yaml    — values override for the upstream bitnami/postgresql chart (no local chart — it's not ours)
infra/terraform/k3d-cluster/       — root module: installs Docker/k3d/kubectl if missing, creates the k3d cluster
infra/terraform/application/       — root module: namespace, migrations ConfigMap, PostgreSQL (Helm), DATABASE_URL Secret, application (Helm)
scripts/smoke-test.sh              — post-deploy end-to-end check
```

**Why two separate Terraform root modules instead of one:** `k3d-cluster` answers "does a cluster exist" and `application` answers "what's running on it" — different lifecycles. You tear down and recreate the cluster far less often than you redeploy the app, and keeping them as separate `terraform apply` targets (each with its own state and `tfvars/`) means a redeploy never risks touching cluster-level infrastructure. Each module's `tfvars/local.tfvars` is where per-environment values live; a `staging.tfvars` alongside it is how a second environment would be added, without touching any `.tf` file.

**Why Helm charts instead of raw manifests/Kustomize:** the application is a real chart (`helm/application/`, generated with `helm create` and trimmed to what this service needs) with its own `values.yaml` defaults and a `local-values.yaml` override for this environment — the same pattern a staging or prod values file would follow. PostgreSQL uses the upstream `bitnami/postgresql` chart rather than a hand-rolled StatefulSet — a maintained chart already handles PVC wiring, readiness, and credential generation correctly. Terraform's `helm_release` resource drives both, so `terraform apply` is the one command that reconciles the whole application layer.

**Why the two Helm releases are explicitly ordered:** `infra/terraform/application/main.tf` has `helm_release.application` `depends_on` the DATABASE_URL Secret and the migrations ConfigMap, which themselves depend on `helm_release.postgres`. A single `terraform apply` still does everything, but Postgres is guaranteed up (and its generated password known) before the application release — rather than both racing to start.

**Why k3d:** fast to start/tear down, runs on plain Docker with no VM driver, and keeps the whole local setup (see "Local setup" below) to a few minutes on a laptop.

## API

| Method | Path | Description |
|--------|------|--------------|
| GET | `/ping` | Liveness: process is up. Never touches the database. |
| GET | `/readyz` | Readiness: liveness plus a database ping. |
| GET | `/configs/{id}` | Retrieve a config by ID. 404 if it doesn't exist. |
| POST | `/configs` | Create or update a config (upsert by `id`). |

`{id}` is a caller-supplied opaque string identifier — there's no server-side ID generation. Callers choose it (e.g. `cfg_1`, a service name, an environment name) and use the same value on every subsequent `GET`/`POST` for that record.

### POST /configs

```json
{
  "id": "cfg_1",
  "host": "localhost",
  "port": 8080,
  "app_name": "config-service",
  "log_level": "INFO"
}
```

- `id`, `host`, `app_name` are required strings.
- `port` must be an integer in `1..65535`.
- `log_level` must be one of `DEBUG`, `INFO`, `WARN`, `ERROR` (case-sensitive); if omitted, it defaults to `INFO`.
- Any validation failure returns `400` with a message describing which field failed.
- If a record with the same `id` already exists, all fields are overwritten and `updated_at` is refreshed; `created_at` is preserved from the original insert. There is no partial-update/PATCH semantics — every `POST` replaces the full record.
- Response on success: `200` with the full stored record, including `created_at`/`updated_at`.

### GET /configs/{id}

- `200` with the record as JSON if found.
- `404` (plain text body) if no record exists for that ID.
- `500` if the database call itself fails (distinct from "not found").

## Database

```sql
CREATE TABLE configs (
    id         TEXT PRIMARY KEY,
    host       TEXT NOT NULL,
    port       INTEGER NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name   TEXT NOT NULL,
    log_level  TEXT NOT NULL DEFAULT 'INFO',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

- `id` is the primary key and the only column ever queried by; no secondary index is needed since every read is a point lookup by `id`.
- The `port` CHECK constraint enforces the valid TCP port range at the database level too, not just in application validation — belt-and-suspenders against any code path that bypasses the service layer.
- Migrations live in `migrations/*.sql` (golang-migrate format). Terraform reads them into a ConfigMap (`kubernetes_config_map.migrations` in `infra/terraform/application/main.tf`, using `fileset()`/`file()`), and the application chart's `migrate` init container applies them on every rollout, against the same `DATABASE_URL` the app uses. Schema setup is never a manual step.

## Configuration and secrets

| Variable | Source | Required | Default |
|----------|--------|----------|---------|
| `APP_PORT` | ConfigMap (chart-rendered) | no | `8080` |
| `APP_NAME` | ConfigMap (chart-rendered) | no | `config-service` |
| `LOG_LEVEL` | ConfigMap (chart-rendered) | no | `INFO` in `helm/application/values.yaml`, overridden to `DEBUG` in `local-values.yaml` (currently informational only; the app always logs at `slog.LevelInfo`) |
| `DATABASE_URL` | Secret (`config-service-db`, created by Terraform) | **yes** | none — the app exits at startup if unset |

The app fails fast on a missing `DATABASE_URL` rather than silently falling back to some default datastore. Once running, a *lost* database connection is handled differently from a *missing* configuration: see "Operational readiness" below.

**Local secret handling:** the database password is generated by Terraform's `random_password` resource (never committed to source), passed to the postgres Helm release via `set_sensitive` (never written to a values file), and assembled into a `DATABASE_URL` that Terraform writes to a plain Kubernetes Secret. The application chart never sees the raw credential — only the Secret's *name*, passed in via a `set` block in `helm_release.application` so the name can't drift between the two resources. The password also lives in Terraform state (`infra/terraform/application/terraform.tfstate`, gitignored) — acceptable for a disposable local cluster, not acceptable for a shared or production environment.

**What would change for production:**
- Terraform state would move to a remote backend with encryption at rest and access control, instead of a local state file holding a database password in plaintext.
- The Secret itself would come from a proper secret manager (Vault, Sealed Secrets, or a cloud KMS-backed CSI driver) instead of a plain Kubernetes Secret, which is only base64-encoded, not encrypted, at rest by default.
- `DATABASE_URL` would use `sslmode=require` (or stronger) against a Postgres instance with TLS actually configured; the current `sslmode=disable` matches the bitnami chart's default local install, which has no TLS listener.

## Operational readiness

- **Liveness vs. readiness:** `/ping` reports only that the process is serving HTTP; it never touches the database. `/readyz` additionally pings the database. This split matters operationally — if Postgres is briefly unavailable, Kubernetes removes the pod from the Service's endpoints (via the readiness probe) without killing and restarting a perfectly healthy process (which the liveness probe would otherwise do if it also checked the database).
- **Database unavailable at startup:** `main.go` retries the initial connectivity check up to 10 times (2s apart) before proceeding, logging each failed attempt. This covers the common local case where the Postgres pod is still starting when the app container starts. If the database is still unreachable after retries, the app starts anyway — it doesn't crash-loop — and `/readyz` will correctly report not-ready until the database becomes reachable, at which point traffic resumes without a restart.
- **Database unavailable after startup:** requests to `/configs/*` will surface a `500` and get logged with the underlying error; `/readyz` starts failing so the pod stops receiving new traffic. Nothing crashes.
- **Rollout/restart:** the migrate init container re-runs `up` migrations on every rollout; `golang-migrate` is idempotent (it tracks applied versions in a `schema_migrations` table), so repeated rollouts are safe.
- **Logging:** structured JSON via `log/slog` — one line per HTTP request (method, path, status, latency) plus explicit startup/shutdown/error events. This is what you'd `kubectl logs` and grep/parse in any log aggregator.

## Observability

- `/ping` and `/readyz` are wired into the chart's `livenessProbe`/`readinessProbe` (`helm/application/templates/deployment.yaml`).
- Every request produces one structured log line; every unexpected error (DB failure, etc.) is logged with context (`id`, error).
- **Not included, and why:** a `/metrics` Prometheus endpoint was left out to keep the assignment scoped to its 3-5 hour budget; the natural next step would be `promhttp` wrapping request count/latency histograms, which the request-logging middleware already collects the raw data for.

## Testing

- **Unit tests** (`internal/service`, `internal/handler`): table-driven, run against the in-memory `Repository` fake, covering validation rules, upsert/update semantics, not-found handling, and HTTP status-code mapping. Run with `go test ./... -race`.
- **What's intentionally not included:** a Postgres-backed integration test (e.g. via testcontainers-go). Adding that dependency pulled in a newer Go toolchain requirement than this repo's CI pins (see "A note on dependency versions" below), and the smoke test below already exercises the real Postgres path end-to-end. Given more time, the next thing to add would be a `-tags=integration` gated test file using testcontainers-go against a real Postgres container, verifying the SQL in `internal/repository/postgres.go` (particularly the `ON CONFLICT` upsert) directly.
- **End-to-end smoke test** (`scripts/smoke-test.sh`): port-forwards the deployed Service and checks `/ping`, `/readyz` (i.e., the real database is reachable), then does a real `POST /configs` + `GET /configs/{id}` round trip against the actually-deployed app and actually-deployed Postgres. This is the test that proves the whole stack — not just the Go code — works.

## Local setup

There's no Makefile or wrapper script — each step below is a plain `terraform`/`docker`/`kubectl` command run directly. This keeps every step visible and inspectable; nothing hides behind a target name.

### Prerequisites

`infra/terraform/k3d-cluster` installs Docker, k3d, and kubectl for you if they're missing (macOS or Ubuntu — see its `scripts/bootstrap.sh`). You need at minimum:

- Terraform >= 1.8
- Go 1.22+ (only needed to build outside Docker or run tests)
- Helm (only needed if you want to inspect a chart directly; Terraform drives both releases)

### Step by step

```bash
# 1. Install deps if missing (Docker/k3d/kubectl) and create the k3d cluster
cd infra/terraform/k3d-cluster
terraform init
terraform apply -auto-approve -var-file=tfvars/local.tfvars
cd -

# 2. Build the application image
docker build -t config-service:latest .

# 3. Import it into the k3d cluster (no registry needed)
k3d image import config-service:latest -c config-service

# 4. Provision namespace, migrations ConfigMap, PostgreSQL (Helm), the
#    DATABASE_URL Secret, and the application (Helm) — in that order
cd infra/terraform/application
terraform init
terraform apply -auto-approve -var-file=tfvars/local.tfvars
cd -

# 5. Wait for the rollout, then check pod status
kubectl -n config-service rollout status deploy/config-service --timeout=120s
kubectl -n config-service get pods -o wide

# 6. End-to-end check
./scripts/smoke-test.sh
```

### Everyday commands

```bash
# tail application logs
kubectl -n config-service logs -l app.kubernetes.io/name=config-service --tail=100 -f

# dump all resources + recent events in the namespace (troubleshooting)
kubectl -n config-service get all
kubectl -n config-service get events --sort-by=.lastTimestamp | tail -20

# tear down the application only, cluster stays up
cd infra/terraform/application && terraform destroy -auto-approve -var-file=tfvars/local.tfvars
```

### Tear down everything

```bash
cd infra/terraform/application && terraform destroy -auto-approve -var-file=tfvars/local.tfvars
cd ../k3d-cluster && terraform destroy -auto-approve -var-file=tfvars/local.tfvars
```

### Running tests without Kubernetes

```bash
go test ./... -race
gofmt -l .
go vet ./...
```

### A note on dependency versions

This module's `go.mod` pins `go 1.22` and `github.com/jackc/pgx/v5 v5.7.4` deliberately, matching the Go version this repo's CI workflow installs (`actions/setup-go@v5` with `go-version: "1.22"`). Newer pgx releases (v5.10+) require Go 1.23+; letting `go mod tidy` pick the latest would silently bump the `go` directive past what CI has installed. If you upgrade pgx here, bump the CI workflow's `go-version` in the same change.

## Repository structure

Everything for this submission lives under `submission/dhruv-bundheliya/` (this directory), matching the layout the repo's CI workflow (`.github/workflows/infra-pr-checks.yml`) expects: it auto-detects the changed `submission/<candidate>/` folder from the PR diff and runs `go build`/`test`, `terraform fmt`/`validate` (scoped to `infra/terraform`), YAML manifest linting, `docker build`, and security scanning (`gosec`, Trivy, gitleaks) against it. Go application code, Helm charts, Terraform modules, migrations, and automation scripts are separated exactly as shown in the Architecture section above — each has one job and one place to change it.
