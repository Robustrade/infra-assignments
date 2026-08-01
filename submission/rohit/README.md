# Kubernetes Config Service

A production-style configuration management service built in Go, deployed on Kubernetes, with PostgreSQL as the backing store.

---

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Repository Structure](#repository-structure)
3. [API Contracts](#api-contracts)
4. [Local Setup — Quick Start](#local-setup--quick-start)
5. [Step-by-Step Walkthrough](#step-by-step-walkthrough)
6. [Infrastructure Design](#infrastructure-design)
7. [Configuration and Secret Handling](#configuration-and-secret-handling)
8. [Database Schema](#database-schema)
9. [Operational Readiness](#operational-readiness)
10. [Observability](#observability)
11. [Testing Strategy](#testing-strategy)
12. [Known Limitations and Production Gaps](#known-limitations-and-production-gaps)
13. [Responsible AI Usage](#responsible-ai-usage)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                  Kubernetes Cluster (Minikube)           │
│  Namespace: config-service                               │
│                                                          │
│  ┌──────────────────────┐    ┌───────────────────────┐  │
│  │   config-service     │    │      postgres         │  │
│  │   Deployment (x2)    │───▶│   StatefulSet (x1)    │  │
│  │                      │    │                       │  │
│  │  /ping    (liveness) │    │   PersistentVolume    │  │
│  │  /ready   (readiness)│    │   (1Gi)               │  │
│  │  /configs (CRUD)     │    └───────────────────────┘  │
│  │  /metrics (Prometheus│                                │
│  └──────────────────────┘                                │
│           │                                              │
│  ┌────────┴────────┐                                     │
│  │ NodePort :30080 │ ◀── local curl / smoke tests        │
│  └─────────────────┘                                     │
└─────────────────────────────────────────────────────────┘

Provisioning:
  Terraform  ──▶  Namespace, Secrets (DB creds, DATABASE_URL)
  kubectl    ──▶  StatefulSet, Deployment, Services, ConfigMaps
```

### Application Layers

```
cmd/server/main.go      ← entrypoint: wires deps, runs HTTP server
internal/
  handler/              ← HTTP layer: decode request, call service, encode response
  service/              ← business logic: validation, orchestration
  repository/           ← persistence: SQL queries, DB error mapping
  domain/               ← shared types: Config, UpsertConfigRequest, sentinel errors
migrations/             ← SQL migration files (golang-migrate)
```

Handlers stay thin. Handlers never touch SQL. Repository never touches HTTP. The domain package defines the language all layers share.

---

## Repository Structure

```
k8s-config-service/
├── cmd/
│   └── server/
│       └── main.go               # Application entrypoint
├── internal/
│   ├── domain/
│   │   └── config.go             # Config model, request DTO, sentinel errors
│   ├── handler/
│   │   ├── config.go             # GET /configs/:id, POST /configs
│   │   ├── health.go             # GET /ping, GET /ready
│   │   └── config_test.go        # Unit tests (fake service)
│   ├── service/
│   │   └── config.go             # ConfigService interface + implementation
│   └── repository/
│       └── config.go             # ConfigRepository interface + pgx implementation
├── migrations/
│   ├── 000001_create_configs.up.sql
│   └── 000001_create_configs.down.sql
├── k8s/
│   └── base/
│       ├── namespace.yaml
│       ├── postgres.yaml         # StatefulSet, Service, Secret, ConfigMap
│       └── app.yaml              # Deployment, Services, ConfigMap, Secret
├── terraform/
│   └── main.tf                   # Namespace + Secrets provisioning
├── scripts/
│   ├── bootstrap.sh              # One-time cluster + Terraform setup
│   ├── deploy.sh                 # Build image + apply manifests
│   └── smoke-test.sh             # Live endpoint validation
├── Dockerfile
├── Makefile
└── README.md
```

**Why this layout?**  
- `cmd/` is the Go convention for runnable binaries.  
- `internal/` prevents external packages from importing application code.  
- `k8s/base/` follows the Kustomize convention; an `overlays/prod/` could patch resource limits, replica counts, or image tags for production.  
- `terraform/` is separate from `k8s/` because they have different lifecycles: Terraform runs once per environment; manifests run on every deploy.

---

## API Contracts

### `GET /ping` — Liveness

Returns a plain-text `pong`. Does **not** probe the database intentionally — a liveness check should only restart the process if the process itself is broken, not if a downstream dependency is temporarily unavailable.

```
200 OK
Content-Type: text/plain

pong
```

---

### `GET /ready` — Readiness

Probes the PostgreSQL connection pool. Returns `200` only when the DB is reachable. Kubernetes uses this to gate traffic; pods that cannot reach the DB will be removed from the Service endpoint list until they recover.

```
200 OK
{"status": "ready"}

503 Service Unavailable
{"status": "not ready", "reason": "database unreachable"}
```

---

### `GET /configs/:id` — Retrieve Config

`:id` is the user-supplied string identifier provided at creation time (e.g., `cfg_1`, `service-auth-prod`).

**Success (200)**
```json
{
  "id":         "cfg_1",
  "host":       "localhost",
  "port":       8080,
  "app_name":   "config-service",
  "log_level":  "INFO",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

**Not Found (404)**
```json
{"error": "config not found"}
```

**Validation rules for `:id`**  
- Must not be empty (enforced by Gin routing)  
- A non-existent ID returns 404, not 400

---

### `POST /configs` — Upsert Config

Creates the config if the `id` does not exist; updates all fields if it does.  
The operation is idempotent — calling it twice with the same payload returns the same result.

**Request**
```json
{
  "id":        "cfg_1",
  "host":      "localhost",
  "port":      8080,
  "app_name":  "config-service",
  "log_level": "INFO"
}
```

| Field       | Type    | Required | Constraints                            |
|-------------|---------|----------|----------------------------------------|
| `id`        | string  | yes      | ≤ 255 characters                       |
| `host`      | string  | yes      | non-empty                              |
| `port`      | integer | yes      | 1–65535                                |
| `app_name`  | string  | yes      | non-empty                              |
| `log_level` | string  | yes      | one of: `DEBUG`, `INFO`, `WARN`, `ERROR` |

**Success (200)** — returns the full stored record (same shape as GET response)

**Bad Request (400)**
```json
{"error": "<validation detail>"}
```

**Upsert behavior:**  
- `created_at` is set once at insertion and never changed  
- `updated_at` is refreshed to `now()` on every update  
- No partial updates — all fields must be provided on every call (PUT semantics, POST route)

---

### `GET /metrics` — Prometheus Metrics

Exposes default Go runtime and HTTP metrics in Prometheus text format.  
Scraped automatically when the Prometheus annotation is present on the pod.

---

## Local Setup — Quick Start

### Prerequisites

| Tool       | Minimum version | Install |
|------------|-----------------|---------|
| Docker     | 24+             | https://docs.docker.com/get-docker/ |
| Minikube   | 1.32+           | https://minikube.sigs.k8s.io/docs/start/ |
| kubectl    | 1.28+           | https://kubernetes.io/docs/tasks/tools/ |
| Terraform  | 1.7+            | https://developer.hashicorp.com/terraform/downloads |
| Go         | 1.22+           | https://go.dev/dl/ (for tests only) |
| curl       | any             | system package manager |

### One-liner bootstrap

```bash
git clone https://github.com/example/k8s-config-service
cd k8s-config-service

make bootstrap   # start Minikube + Terraform provisioning
make deploy      # build image + apply Kubernetes manifests
```

Wait ~60 seconds for pods to become ready, then:

```bash
# Get the service URL
minikube service config-service-nodeport -n config-service --url
# → http://192.168.49.2:30080

# Run smoke tests
BASE_URL=http://192.168.49.2:30080 make smoke-test
```

---

## Step-by-Step Walkthrough

### 1. Start the cluster

```bash
minikube start --driver=docker --cpus=2 --memory=4096
```

### 2. Provision infrastructure with Terraform

```bash
cd terraform
terraform init
terraform apply   # creates namespace, postgres-secret, app-secret
```

Terraform manages the **Namespace** and **Secrets** so that credentials are never hardcoded in static YAML committed to source control. The Kubernetes Secret values flow from Terraform variables (which can be sourced from a `.tfvars` file or environment variables like `TF_VAR_db_password`).

### 3. Apply remaining Kubernetes manifests

```bash
kubectl apply -f k8s/base/postgres.yaml
kubectl apply -f k8s/base/app.yaml
```

Or use the automated script which does steps 3–5:

```bash
./scripts/deploy.sh minikube
```

### 4. Build and load the image

```bash
docker build -t config-service:local .
minikube image load config-service:local
```

The `deploy.sh` script handles this automatically.

### 5. Verify the deployment

```bash
# Check pod status
kubectl get pods -n config-service

# Expected:
# NAME                              READY   STATUS    RESTARTS
# config-service-7d8b9c5f6-xxxxx   1/1     Running   0
# config-service-7d8b9c5f6-yyyyy   1/1     Running   0
# postgres-0                        1/1     Running   0

# Check logs
kubectl logs -l app=config-service -n config-service

# Test endpoints
curl http://$(minikube ip):30080/ping
curl -X POST http://$(minikube ip):30080/configs \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"myapp","log_level":"INFO"}'
curl http://$(minikube ip):30080/configs/cfg_1
```

---

## Infrastructure Design

### Cluster choice: Minikube

Minikube was chosen because:
- Single binary, minimal OS-level requirements
- Supports `minikube image load` for local image injection (no registry needed)
- Built-in `minikube service` for NodePort URL discovery
- Good documentation for beginners reviewing the assignment

`kind` is an equally valid alternative — `deploy.sh` supports both via the `CLUSTER_TYPE` variable.

### Database provisioning: StatefulSet + PVC

PostgreSQL runs as a **StatefulSet** with a **PersistentVolumeClaim** for data durability across pod restarts. A StatefulSet (vs a Deployment) is appropriate because:
- It provides stable network identity (`postgres-0`)
- It preserves PVC binding across rescheduling
- It has ordered startup/shutdown semantics

For production, this would be replaced by a managed service (AWS RDS, Cloud SQL) or a Helm chart like `bitnami/postgresql` with proper backup, failover, and connection pooling (PgBouncer).

### Networking / Service exposure

| Service                      | Type      | Port  | Purpose                              |
|------------------------------|-----------|-------|--------------------------------------|
| `postgres`                   | ClusterIP | 5432  | Internal DB access only              |
| `config-service`             | ClusterIP | 80    | Internal app access                  |
| `config-service-nodeport`    | NodePort  | 30080 | External access for local testing    |

No Ingress controller is required locally. In production, a NodePort would be replaced with a LoadBalancer or an Ingress resource backed by nginx or a cloud controller.

### Terraform scope

Terraform provisions:
1. **Namespace** — ensures the namespace exists before manifests are applied
2. **`postgres-secret`** — DB credentials as a Kubernetes Secret
3. **`app-secret`** — pre-assembled `DATABASE_URL` as a Kubernetes Secret

The remaining resources (StatefulSet, Deployment, Services, ConfigMaps) are applied with `kubectl` because they change on every deploy and Terraform's state tracking adds overhead for frequently-changing resources. This split is a deliberate tradeoff: Terraform owns long-lived env-level state; kubectl owns the deploy lifecycle.

---

## Configuration and Secret Handling

### How configuration is supplied

All application configuration is injected via environment variables following [12-factor app](https://12factor.net/config) principles:

| Variable       | Source               | Sensitive |
|----------------|----------------------|-----------|
| `DATABASE_URL` | Kubernetes Secret    | ✅ Yes    |
| `PORT`         | Kubernetes ConfigMap | No        |

The application reads these at startup via `os.Getenv`. It will **exit immediately** if `DATABASE_URL` is not set.

### How secrets are managed locally

In this local setup:
- Credentials are stored as Kubernetes Secrets (base64-encoded, not encrypted at rest by default in Minikube)
- Terraform variables (`var.db_password`) can be overridden via `TF_VAR_db_password` or a local `.tfvars` file (gitignored)
- The Secret values are never committed as plaintext

### What would change for production

| Concern          | Local approach               | Production approach                     |
|------------------|------------------------------|-----------------------------------------|
| Secret storage   | K8s Secret (base64)          | HashiCorp Vault / AWS Secrets Manager  |
| Secret injection | `secretRef` in pod spec      | External Secrets Operator              |
| DB credentials   | Static password              | IAM auth (RDS) or short-lived tokens   |
| TLS              | None (sslmode=disable)       | TLS cert from cert-manager             |
| Encryption       | None (Minikube default)      | KMS envelope encryption for etcd       |

---

## Database Schema

```sql
CREATE TABLE configs (
    id         TEXT         PRIMARY KEY,
    host       TEXT         NOT NULL,
    port       INTEGER      NOT NULL CHECK (port >= 1 AND port <= 65535),
    app_name   TEXT         NOT NULL,
    log_level  TEXT         NOT NULL CHECK (log_level IN ('DEBUG','INFO','WARN','ERROR')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX idx_configs_app_name ON configs (app_name);
```

### Schema decisions

| Decision                    | Rationale                                                                                     |
|-----------------------------|-----------------------------------------------------------------------------------------------|
| `id TEXT PRIMARY KEY`       | User-supplied string keys are ergonomic and avoid an extra lookup. No UUID needed here.      |
| `port INTEGER` + CHECK      | Explicit domain constraint keeps invalid data out without an application-layer enum.          |
| `log_level TEXT` + CHECK    | Avoids a Postgres `ENUM` type, which requires a migration to extend.                         |
| `TIMESTAMPTZ`               | Stores timezone offset; safer than `TIMESTAMP` for cross-timezone deployments.               |
| `idx_configs_app_name`      | Anticipates future `WHERE app_name = ?` filters without adding query cost now.               |

### Migration strategy

Migrations are managed by [golang-migrate](https://github.com/golang-migrate/migrate) and run **automatically at startup** before the HTTP server starts. This means:
- Schema is always in sync with the binary
- No separate migration job or init container required
- `migrate.ErrNoChange` is treated as success (idempotent)

For production, a dedicated migration job (run as a Kubernetes Job before the Deployment rollout) would be preferable to avoid multiple replicas racing on migrations simultaneously.

---

## Operational Readiness

### Liveness vs Readiness — design rationale

| Probe       | Endpoint | DB check | Restart on failure |
|-------------|----------|----------|--------------------|
| Liveness    | `/ping`  | ❌ No    | Yes (by kubelet)   |
| Readiness   | `/ready` | ✅ Yes   | No (removed from LB) |

**Why `/ping` does not check the DB:**  
If the DB is temporarily unavailable (restart, network blip), we do NOT want Kubernetes to restart the application pod — the app will reconnect when the DB comes back. Restarting the app pod would be unnecessary churn. Instead, readiness failure removes the pod from the Service, preventing new traffic from reaching it until the DB recovers.

### Startup race condition handling

The application handles the DB-not-ready-yet case in two ways:

1. **InitContainer** (`wait-for-postgres`): blocks pod start until port 5432 is open
2. **Retry loop** in `connectWithRetry()`: retries with exponential backoff up to 10 times

This double protection handles the case where the port is open but Postgres is still initializing.

### Rollout safety

- `maxUnavailable: 0` ensures at least one replica serves traffic during a rolling update
- `maxSurge: 1` spins up the new pod before terminating the old one
- Readiness probe gates traffic to the new pod — it won't receive requests until `/ready` returns 200

### What happens when the DB is unavailable after startup

- New requests: `/ready` returns 503; the pod is removed from the Service endpoints — no new traffic
- In-flight requests: the pgxpool returns an error; the handler returns 500 with a logged error
- Recovery: when DB reconnects, `/ready` returns 200 again; the pod is re-added to the Service

---

## Observability

### Structured logs

The application uses [zap](https://github.com/uber-go/zap) for structured JSON logging:

```json
{"level":"info","ts":1705312800.123,"msg":"request","method":"POST","path":"/configs","status":200,"latency":"3.2ms"}
{"level":"error","ts":1705312800.456,"msg":"upsert config failed","id":"cfg_1","error":"..."}
```

### Startup logs

On startup the app logs:
- The configured port
- Each DB connection attempt (with attempt number)
- Migration outcome
- Server listen address

### Prometheus metrics

Default Go runtime metrics are exposed at `/metrics`. The pod annotation `prometheus.io/scrape: "true"` enables automatic scraping by Prometheus (if deployed in the cluster).

Future work: custom counters for `config_get_total`, `config_upsert_total`, `db_errors_total`.

### Troubleshooting guide

```bash
# Pod not starting?
kubectl describe pod <pod-name> -n config-service

# App can't reach DB?
kubectl logs <app-pod> -n config-service | grep "database"

# DB pod not ready?
kubectl logs postgres-0 -n config-service

# Check events for scheduling issues
kubectl get events -n config-service --sort-by='.lastTimestamp'

# Manually test DB connectivity from within the cluster
kubectl run psql-debug --rm -it --image=postgres:16-alpine -n config-service \
  -- psql postgres://configuser:configpass@postgres:5432/configdb

# Port-forward for local debugging
kubectl port-forward svc/config-service 8080:80 -n config-service
curl http://localhost:8080/ping
```

---

## Testing Strategy

### Unit tests (`internal/handler/config_test.go`)

The handler tests use a **fake in-memory service** (dependency injection via interface). This keeps tests:
- Fast (no network, no DB)
- Focused on HTTP behavior (status codes, JSON encoding, validation)

Tests cover:
- 404 for missing config
- Successful upsert + get roundtrip
- 400 for missing required fields
- 400 for invalid `log_level`
- `/ping` returns `pong`

Run with:
```bash
make test
# or
go test ./... -v
```

### Smoke tests (`scripts/smoke-test.sh`)

Integration tests against the live deployed service. Covers:
1. `/ping` liveness
2. `/ready` readiness
3. `POST /configs` — create
4. `GET /configs/:id` — retrieve
5. `POST /configs` — update (idempotency)
6. `GET /configs/does-not-exist` — 404

Run with:
```bash
BASE_URL=http://$(minikube ip):30080 make smoke-test
```

### What's not tested and why

| Missing                   | Reason / Next step                                               |
|---------------------------|------------------------------------------------------------------|
| Repository integration tests | Would require a real or dockerized Postgres; skipped for time  |
| Service layer tests       | Logic is thin; covered indirectly by handler + smoke tests       |
| Migration tests           | Would run against a test DB; worth adding in CI                  |
| Load / concurrency tests  | Out of scope for this assignment                                 |

---

## Known Limitations and Production Gaps

| Gap                         | Impact                              | Production fix                           |
|-----------------------------|-------------------------------------|------------------------------------------|
| Migrations run in-process   | Race condition with multiple replicas | Dedicated K8s Job pre-deployment        |
| No DB connection pooling    | pgxpool is used but not tuned       | Add `pool_max_conns`, `pool_min_conns`  |
| Secrets stored as K8s Secrets | Not encrypted at rest in Minikube | External Secrets Operator + Vault/KMS  |
| No TLS                      | Traffic unencrypted                 | cert-manager + Ingress TLS              |
| Single Postgres replica     | No HA, no failover                  | Managed DB (RDS, Cloud SQL) or Patroni  |
| No backup strategy          | Data loss on PVC deletion           | Velero, pg_dump CronJob                 |
| No rate limiting            | API abuse possible                  | nginx-ingress rate limit annotations    |
| No authentication           | Endpoint open to anyone             | API key, mTLS, or JWT middleware        |
| Image tag `local`           | Not reproducible across machines    | Content-addressed tags (git SHA)        |

---

## Responsible AI Usage

AI assistance (Claude) was used in this assignment for:

- **Boilerplate acceleration**: generating the initial scaffold for Gin routes, zap logger setup, and pgxpool retry logic
- **Reviewing schema tradeoffs**: validating the decision to use `TEXT` PK vs UUID vs serial integer
- **Dockerfile best practices**: suggesting distroless base image and layer caching order

**What was personally verified and written:**
- All architectural decisions (liveness vs readiness split, StatefulSet vs Deployment for Postgres, Terraform scope)
- The retry-with-backoff logic and its relationship to the initContainer
- The Terraform/kubectl responsibility split and the reasoning documented above
- All test cases — the fake service pattern and test coverage decisions
- The migration-runs-at-startup tradeoff and its documented production gap
- All operational documentation in this README

AI output was treated as a starting point, not a final answer. Every generated file was reviewed, adjusted for correctness, and integrated deliberately.
