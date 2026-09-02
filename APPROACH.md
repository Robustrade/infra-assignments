# Kubernetes Config Service — Understanding & Approach

**Author:** Ramandeep Singh  
**Branch:** `solution/ramandeep-singh`  
**Status:** 🟢 Completed — Full implementation delivered in [`submission/ramandeep-singh/`](./submission/ramandeep-singh/)

> This document communicates the understanding of the problem, proposed architecture,
> and implementation plan alongside the production-grade implementation in `submission/ramandeep-singh/`.
> It serves as the documentation-first artifact requested in the assignment.

---

## 1. Problem Understanding

The goal is to build and locally deploy a small **Config Service** — a CRUD-style HTTP API backed
by PostgreSQL — running inside a Kubernetes cluster, with all infrastructure provisioned via
Terraform and deployment automated end-to-end.

The evaluation is **not** about building a large application. It is about demonstrating:

- Sound infrastructure thinking (IaC, K8s deployment, secrets, networking)
- Repeatable, automated local environment setup
- Production-style operational judgment (health checks, failure handling, observability)
- Clear documentation alongside implementation

---

## 2. Proposed Architecture

```
┌─────────────────────────────────────────────────────┐
│                   Kind Cluster (local)               │
│                                                      │
│   ┌──────────────────┐       ┌───────────────────┐  │
│   │  config-service  │──────▶│   PostgreSQL       │  │
│   │  (Go HTTP API)   │       │   (StatefulSet)    │  │
│   │  Deployment x2   │       │   PVC + Secret     │  │
│   └──────────────────┘       └───────────────────┘  │
│           │                                          │
│   ┌───────▼────────┐                                 │
│   │  ClusterIP     │                                 │
│   │  + NodePort /  │                                 │
│   │  port-forward  │                                 │
│   └────────────────┘                                 │
└─────────────────────────────────────────────────────┘

Provisioned by:
  Terraform  →  Kind cluster bootstrap + K8s namespace/RBAC
  Helm       →  config-service chart (app + postgres)
  Makefile   →  orchestrates the full lifecycle
```

---

## 3. Technology Choices & Rationale

| Concern | Choice | Rationale |
|---|---|---|
| Local Kubernetes | **Kind** (Kubernetes in Docker) | No VM overhead, fast startup, CI-friendly, easily reproducible on any Docker host |
| Infrastructure as Code | **Terraform** (Kubernetes provider + Helm provider) | Single IaC layer for both cluster config and app provisioning; avoids tool sprawl |
| K8s packaging | **Helm** | Parameterised charts allow clean env separation; easier than raw YAML for multi-resource apps |
| Language | **Go** | Assignment requirement; natural fit for lightweight HTTP services |
| Database | **PostgreSQL** | Assignment requirement; deployed as a K8s StatefulSet inside the cluster |
| Schema migrations | **golang-migrate** | Lightweight, dependency-free migration tool; integrates cleanly with Go app startup |
| Automation | **Makefile** | Universal, no extra install required; targets map 1:1 to lifecycle stages |
| Structured logging | **log/slog** (Go stdlib, 1.21+) | Zero-dependency structured JSON logs; no external logging lib needed |

---

## 4. Repository Structure (Planned)

```
infra-assignments/
├── APPROACH.md                  ← this file
├── README.md                    ← updated with full local setup guide
│
├── app/                         ← Go application
│   ├── cmd/server/main.go       ← entrypoint
│   ├── internal/
│   │   ├── handler/             ← HTTP handlers (thin layer)
│   │   ├── service/             ← business logic
│   │   ├── repository/          ← DB access layer
│   │   └── domain/              ← models & DTOs
│   ├── migrations/              ← SQL migration files
│   ├── Dockerfile
│   └── go.mod / go.sum
│
├── helm/
│   └── config-service/          ← Helm chart
│       ├── Chart.yaml
│       ├── values.yaml
│       └── templates/
│           ├── deployment.yaml
│           ├── service.yaml
│           ├── configmap.yaml
│           ├── secret.yaml
│           ├── postgres-statefulset.yaml
│           └── _helpers.tpl
│
├── terraform/
│   ├── main.tf                  ← Kind cluster + providers
│   ├── variables.tf
│   ├── outputs.tf
│   └── modules/
│       └── k8s-config/          ← namespace, RBAC, PVC setup
│
├── scripts/
│   ├── bootstrap.sh             ← one-shot cluster + infra setup
│   ├── deploy.sh                ← build image + helm upgrade
│   └── smoke-test.sh            ← end-to-end validation
│
└── Makefile                     ← top-level orchestration
```

**Why this layout:**
- `app/` and `helm/` are fully decoupled — the chart is infra-agnostic
- `terraform/` owns cluster lifecycle; `helm/` owns application lifecycle
- `scripts/` wraps complex multi-step commands into single entrypoints
- `Makefile` is the single interface for all lifecycle operations

---

## 5. API Contract

### `GET /ping`
- **Purpose:** Liveness check
- **Response:** `200 OK`, body: `pong`
- **No DB dependency** — responds even if database is unreachable

### `GET /configs/:id`
- **`:id`** — a user-supplied string identifier (e.g. `cfg_1`)
- **200 OK** — returns config JSON
- **404 Not Found** — `{"error": "config not found"}`
- **400 Bad Request** — if `:id` is empty or malformed

```json
{
  "id": "cfg_1",
  "host": "localhost",
  "port": 8080,
  "app_name": "config-service",
  "log_level": "INFO",
  "created_at": "2026-09-01T10:00:00Z",
  "updated_at": "2026-09-01T10:00:00Z"
}
```

### `POST /configs`
- **Upsert behavior:** `INSERT ... ON CONFLICT (id) DO UPDATE SET ...`
- **201 Created** on insert, **200 OK** on update
- **400 Bad Request** — on missing required fields or invalid JSON
- Required fields: `id`, `host`, `port`, `app_name`, `log_level`

```json
{
  "id": "cfg_1",
  "host": "localhost",
  "port": 8080,
  "app_name": "config-service",
  "log_level": "INFO"
}
```

---

## 6. Database Schema

```sql
CREATE TABLE configs (
    id          TEXT        PRIMARY KEY,
    host        TEXT        NOT NULL,
    port        INTEGER     NOT NULL CHECK (port > 0 AND port <= 65535),
    app_name    TEXT        NOT NULL,
    log_level   TEXT        NOT NULL DEFAULT 'INFO'
                            CHECK (log_level IN ('DEBUG','INFO','WARN','ERROR')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_configs_app_name ON configs(app_name);
```

**Schema rationale:**
- `TEXT` primary key avoids surrogate key complexity — the natural ID is the config key
- `CHECK` on `port` prevents obviously invalid values at the DB level
- `CHECK` on `log_level` enforces a closed set at the DB level
- `created_at` / `updated_at` give basic auditability
- Index on `app_name` anticipates filtering configs by service name

**Migration approach:**
`golang-migrate` runs automatically on app startup using embedded SQL files from `app/migrations/`.
Migrations are idempotent — safe to re-run on restarts.

---

## 7. Configuration & Secrets Strategy

### Application Config (non-sensitive)
Supplied via **Kubernetes ConfigMap**, mounted as environment variables:

```
APP_PORT=8080
DB_HOST=postgres-service
DB_PORT=5432
DB_NAME=configdb
LOG_LEVEL=INFO
```

### Secrets (sensitive)
Database credentials via **Kubernetes Secret**, mounted as environment variables:

```
DB_USER=<from secret>
DB_PASSWORD=<from secret>
```

**Local approach:**
Helm chart renders the Secret from `values.yaml`. Sensitive overrides are gitignored.
A `values.example.yaml` is committed showing the expected structure without real values.

**What would change in production:**
- Secrets sourced from AWS Secrets Manager / HashiCorp Vault
- Kubernetes `ExternalSecret` or Vault Agent Injector pattern
- `values.yaml` never holds plaintext credentials

---

## 8. Health Check & Observability Strategy

### Liveness Probe
- `GET /ping` — no DB call. Responds as long as the process is alive.

### Readiness Probe
- `GET /ready` — checks DB connectivity. Pod only receives traffic when DB is reachable.

### Startup Probe
- Same as readiness, with a longer `failureThreshold` to allow for migration time on cold start.

### Structured Logging
- All logs emitted as JSON via `log/slog`
- Fields: `level`, `time`, `msg`, `request_id`, `method`, `path`, `status`, `duration_ms`
- Startup log includes: app version, listen address, DB host, migration status

### Metrics (Bonus target)
- `GET /metrics` with Prometheus-compatible counters/histograms via `prometheus/client_golang`
- Metrics: request count by method/path/status, request duration histogram, DB pool stats

---

## 9. Deployment & Automation Plan

### Makefile Targets

| Target | Action |
|---|---|
| `make cluster-up` | Create Kind cluster |
| `make cluster-down` | Destroy Kind cluster |
| `make infra-apply` | Terraform init + apply |
| `make infra-destroy` | Terraform destroy |
| `make image-build` | Build Docker image locally |
| `make image-load` | Load image into Kind |
| `make deploy` | Helm upgrade --install |
| `make smoke-test` | Run end-to-end validation |
| `make logs` | Tail app pod logs |
| `make port-forward` | Forward app port to localhost |
| `make all` | Full bootstrap + deploy (single command) |
| `make clean` | Destroy everything |

---

## 10. Failure Handling Assumptions

| Scenario | Behavior |
|---|---|
| DB unavailable at startup | App retries with exponential backoff; readiness probe fails → pod receives no traffic |
| DB unavailable mid-request | Returns `503 Service Unavailable` with JSON error body |
| DB connection pool exhausted | Request queues up to timeout; returns `503` after timeout |
| Invalid request body | Returns `400 Bad Request` with structured error |
| Config ID not found | Returns `404 Not Found` — not a `500` |
| Pod restart | Stateless app; safe to restart. Postgres StatefulSet retains PVC data |
| Migration failure | App exits non-zero on startup; K8s restarts pod; avoids serving stale state |

---

## 11. Testing Approach

### Unit Tests
- Handler layer: table-driven tests with mock service interface
- Service layer: table-driven tests with mock repository interface
- Repository layer: integration tests against real PostgreSQL via `testcontainers-go`

### Smoke Tests (`scripts/smoke-test.sh`)
```bash
# 1. Health check
curl -sf http://localhost:8080/ping | grep pong

# 2. Create config
curl -sf -X POST http://localhost:8080/configs \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_test","host":"localhost","port":8080,"app_name":"test","log_level":"INFO"}'

# 3. Retrieve config
curl -sf http://localhost:8080/configs/cfg_test | jq .id

# 4. Upsert (update existing)
curl -sf -X POST http://localhost:8080/configs \
  -d '{"id":"cfg_test","host":"remotehost","port":9090,"app_name":"test","log_level":"DEBUG"}'

# 5. 404 case
curl -o /dev/null -w "%{http_code}" http://localhost:8080/configs/nonexistent | grep 404
```

---

## 12. Known Limitations & Tradeoffs

| Area | Current Limitation | Would Address With More Time |
|---|---|---|
| Secrets | Plaintext in local `values.yaml` | Integrate `external-secrets` with a local Vault dev instance |
| TLS | No TLS in local setup | Add cert-manager + self-signed cert for in-cluster mTLS |
| PostgreSQL HA | Single replica StatefulSet | Use Bitnami Postgres HA chart or CloudNativePG operator |
| Observability | Logs + basic metrics | Add Prometheus + Grafana stack via Helm |
| Auth | No authentication on endpoints | Add API key middleware or mTLS client certs |
| Multi-env | Local only | Add `staging/` Terraform workspace with remote state backend |

---

## 13. Responsible AI Usage

AI tools (LLM assistance) will be used during implementation for:
- Boilerplate Go HTTP handler scaffolding
- Terraform provider syntax lookups
- Helm chart template structure

All decisions personally reviewed and validated:
- All infrastructure and architecture decisions are my own
- All SQL schema design is deliberate and reasoned
- All Kubernetes manifests will be validated with `kubectl --dry-run`
- All Terraform plans will be reviewed before apply
- End-to-end smoke tests will be run and verified locally

---

## 14. Implementation Timeline (Estimated)

| Phase | Task | Est. Time |
|---|---|---|
| 1 | Go app skeleton (handlers, service, repo, domain) | 1.5h |
| 2 | PostgreSQL integration + migrations | 0.5h |
| 3 | Dockerfile + Kind image load | 0.5h |
| 4 | Terraform (cluster + namespace setup) | 0.5h |
| 5 | Helm chart (app + postgres StatefulSet) | 0.75h |
| 6 | Makefile + scripts | 0.5h |
| 7 | Smoke tests + README update | 0.5h |
| **Total** | | **~4.75h** |
