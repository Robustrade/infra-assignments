# Config Service

A Go HTTP API for managing configuration records, deployed to a local Kubernetes cluster via Helm, with infrastructure provisioned by Terraform.

**Author:** Ramandeep Singh — `solution/ramandeep-singh`

---

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                 Kind Cluster (local)                 │
│                                                      │
│   ┌──────────────────┐       ┌───────────────────┐  │
│   │  config-service  │──────▶│   PostgreSQL       │  │
│   │  (Go HTTP API)   │       │   (StatefulSet)    │  │
│   │  Deployment x2   │       │   PVC + Secret     │  │
│   └──────────────────┘       └───────────────────┘  │
│           │                                          │
│   ┌───────▼────────┐                                 │
│   │  NodePort :30080│                                │
│   └────────────────┘                                 │
└─────────────────────────────────────────────────────┘

Provisioned by:
  Terraform  →  Kind namespace + RBAC
  Helm       →  config-service chart (app + postgres)
  Makefile   →  orchestrates the full lifecycle
```

### Code Layout

```
submission/ramandeep-singh/
├── cmd/server/main.go       ← entrypoint, wiring, migration, graceful shutdown
├── internal/
│   ├── domain/config.go     ← data model
│   ├── handler/             ← thin HTTP layer
│   ├── service/             ← validation + business logic
│   ├── repository/          ← DB interface + postgres (metrics instrumented) + in-memory
│   ├── metrics/             ← Prometheus metric definitions (RED metrics)
│   └── middleware/          ← Request-ID tracing, logging & metrics middleware
├── migrations/              ← embedded SQL (golang-migrate)
├── infra/terraform/         ← namespace + RBAC
├── helm/config-service/     ← Helm chart (app + postgres + scrape annotations)
├── k8s/                     ← standard Kubernetes manifests
├── monitoring/              ← Prometheus + Grafana manifests & pre-loaded dashboard
├── scripts/                 ← bootstrap / deploy / smoke-test / monitoring (.sh & .ps1)
├── Dockerfile               ← multi-stage distroless build
├── go.mod / go.sum          ← Go 1.22 module definition
└── Makefile                 ← top-level lifecycle automation
```

---

## Quick Start (single command)

```bash
make all
```

This runs: `cluster-up → infra-apply → deploy`

The service will be available at **http://localhost:30080** (NodePort).

### Windows PowerShell Quick Start

If developing on Windows without `make` or WSL:

```powershell
# 1. Bootstrap cluster + infrastructure (Kind + Terraform)
.\scripts\bootstrap.ps1

# 2. Build image, load into Kind, and deploy Helm chart
.\scripts\deploy.ps1

# 3. Run end-to-end smoke tests
.\scripts\smoke-test.ps1
```

---

## Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Docker | 20+ | https://docs.docker.com/get-docker/ |
| Kind | 0.20+ | `brew install kind` / https://kind.sigs.k8s.io |
| kubectl | 1.28+ | `brew install kubectl` |
| Helm | 3.14+ | `brew install helm` |
| Terraform | 1.8+ | `brew install terraform` |
| Go | 1.22+ | https://go.dev/dl/ (for running tests) |

---

## Step-by-Step Setup

### 1. Create the Kind cluster

```bash
make cluster-up
```

### 2. Provision namespace + RBAC (Terraform)

```bash
make infra-apply
```

### 3. Build image, load, and deploy

```bash
make deploy
```

### 4. Verify

```bash
make status            # pod + deployment status
make smoke-test        # 7 end-to-end tests via NodePort
```

---

## API Reference

### `GET /ping` — Liveness

```bash
curl http://localhost:30080/ping
# → pong
```

### `GET /ready` — Readiness (checks DB)

```bash
curl http://localhost:30080/ready
# → ok
```

### `POST /configs` — Upsert

Returns **201 Created** on insert, **200 OK** on update.

```bash
curl -X POST http://localhost:30080/configs \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"my-app","log_level":"INFO"}'
```

Response:
```json
{
  "id": "cfg_1",
  "host": "localhost",
  "port": 8080,
  "app_name": "my-app",
  "log_level": "INFO",
  "created_at": "2026-09-01T10:00:00Z",
  "updated_at": "2026-09-01T10:00:00Z"
}
```

Required fields: `id`, `host`, `port` (1–65535), `app_name`, `log_level` (DEBUG|INFO|WARN|ERROR)

### `GET /configs/:id` — Retrieve

```bash
curl http://localhost:30080/configs/cfg_1
# → 200 OK with JSON body

curl http://localhost:30080/configs/nonexistent
# → 404 {"error": "config not found"}
```

### `GET /metrics` — Prometheus

```bash
curl http://localhost:30080/metrics
```

---

## Configuration

### Non-sensitive (ConfigMap)

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | `8080` | HTTP listen port |
| `LOG_LEVEL` | `INFO` | Log level (DEBUG/INFO/WARN/ERROR) |
| `DB_HOST` | `postgres` | PostgreSQL hostname |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `configdb` | Database name |

### Sensitive (Secret)

| Variable | Description |
|----------|-------------|
| `DB_USER` | PostgreSQL username |
| `DB_PASSWORD` | PostgreSQL password |

Override locally:

```bash
# Option A: --set flag
make deploy EXTRA_VALUES="--set db.password=mysecret"

# Option B: gitignored override file
cp helm/config-service/values.example.yaml values.override.yaml
# edit values.override.yaml
make deploy EXTRA_VALUES="values.override.yaml"
```

**Production approach:** Source secrets from AWS Secrets Manager or HashiCorp Vault using `ExternalSecret` or Vault Agent Injector. Never store credentials in `values.yaml`.

---

## Database Schema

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

Migrations run automatically on startup via `golang-migrate` with SQL files embedded in the binary using `//go:embed`.

---

## Health Checks

| Probe | Endpoint | Purpose |
|-------|----------|---------|
| Liveness | `GET /ping` | Process alive; no DB call |
| Readiness | `GET /ready` | DB reachable; pod removed from load-balancer if failing |
| Startup | `GET /ready` | Extra time (20×5s = 100s) for cold-start migration |

---

## Observability

### Structured Logs

All logs are emitted as JSON via `log/slog`:

```json
{"time":"2026-09-01T10:00:00Z","level":"INFO","msg":"http request","method":"GET","path":"/configs/cfg_1","status":200,"duration_ms":3}
```

View live:
```bash
make logs
```

### Prometheus Metrics & RED Signals

The application exposes standard Go runtime metrics and custom **RED** (Rate, Errors, Duration) metrics on `GET /metrics`:

| Metric Name | Type | Labels | Description |
|-------------|------|--------|-------------|
| `config_service_http_requests_total` | Counter | `method`, `path`, `status` | Total incoming HTTP requests by route and status code |
| `config_service_http_request_duration_seconds` | Histogram | `method`, `path` | Request latency distribution ($p_{50}, p_{95}, p_{99}$) |
| `config_service_db_operations_total` | Counter | `operation`, `status` | Total database queries (`upsert`, `get`, `ping`) by outcome |
| `config_service_db_operation_duration_seconds` | Histogram | `operation` | Database query execution latency |

Query raw metrics:
```bash
curl http://localhost:8080/metrics
```

### Full Monitoring Stack (Prometheus + Grafana)

A self-contained, pre-configured monitoring stack is included under `monitoring/`:
- **Prometheus** (`:30090`): Automatically scrapes `config-service` pods every 5 seconds.
- **Grafana** (`:30300`): Auto-provisions the Prometheus datasource and loads the pre-configured **Kubernetes Config Service Overview** dashboard.

#### Quickstart (Windows PowerShell)
```powershell
# 1. Deploy Prometheus & Grafana with pre-configured dashboard
.\scripts\monitoring.ps1 -Action deploy

# 2. Port-forward in background or browse NodePorts
# Grafana:    http://localhost:30300 (or port-forward :3000)
# Prometheus: http://localhost:30090 (or port-forward :9090)
.\scripts\monitoring.ps1 -Action port-forward

# 3. Teardown monitoring
.\scripts\monitoring.ps1 -Action destroy
```

#### Quickstart (Linux / macOS)
```bash
make monitoring-up      # Deploy Prometheus + Grafana
make monitoring-down    # Teardown monitoring stack
```

#### Pre-Configured Dashboard Panels
1. **Total HTTP Requests & Success Rate %**
2. **Total DB Operations & Active Goroutines**
3. **HTTP Request Rate (RPS)** broken down by route & status code (`2xx`, `4xx`, `5xx`)
4. **Latency Percentiles ($p_{50}, p_{95}, p_{99}$)**
5. **Database Operations Rate & Query Latency**
6. **Go Memory Allocation & Heap In-Use**

---

## Failure Behaviour

| Scenario | Behaviour |
|----------|-----------|
| DB unavailable at startup | Exponential backoff retry (0.5s→8s, 30s timeout); exits non-zero → K8s restarts pod |
| DB unavailable mid-request | `503 Service Unavailable` with JSON error |
| Migration failure | App exits non-zero; pod restarted by K8s |
| Config not found | `404 Not Found` (not `500`) |
| Invalid request | `400 Bad Request` with field-level error message |
| Pod restart | Stateless app; safe to restart; Postgres PVC retains data |

---

## Running Tests

```bash
make test            # all unit tests with race detector
make test-short      # skip integration tests
```

Unit tests use an in-memory repository — no Docker or database required.

---

## Makefile Targets

```
make help            # list all targets
make all             # full bootstrap + deploy
make cluster-up      # create Kind cluster
make cluster-down    # destroy Kind cluster
make infra-apply     # terraform apply
make infra-destroy   # terraform destroy
make image-build     # build Docker image
make image-load      # load image into Kind
make deploy          # build + load + helm upgrade --install
make test            # go test ./... -race
make smoke-test      # 7 end-to-end tests
make port-forward    # forward :8080 to localhost
make logs            # tail pod logs
make status          # pod + deployment status
make clean           # destroy everything
make helm-lint       # lint the Helm chart
make tf-validate     # validate Terraform config
```

---

## Troubleshooting

**Pods stuck in `Init` or `Pending`:**
```bash
kubectl -n config-service describe pod <pod-name>
kubectl -n config-service get events --sort-by='.lastTimestamp'
```

**App can't reach Postgres:**
```bash
kubectl -n config-service logs -l app.kubernetes.io/name=postgres
# Check postgres pod is Ready before app pods start
```

**Port 30080 not reachable:**
```bash
# Kind exposes NodePort on the container network; use port-forward instead:
make port-forward
# then:
curl http://localhost:8080/ping
```

**Terraform state issues:**
```bash
cd terraform && terraform state list
```

---

## Known Limitations & Tradeoffs

| Area | Current | Production approach |
|------|---------|---------------------|
| Secrets | Plaintext in `values.yaml` | ExternalSecret + AWS Secrets Manager / Vault |
| TLS | No TLS | cert-manager + mTLS |
| Postgres HA | Single replica | Bitnami HA chart or CloudNativePG |
| Auth | No auth | API key middleware or mTLS client certs |
| Multi-env | Local only | Terraform workspaces with remote state |
| Observability | Logs + Prometheus | Add Grafana + alerting |

---

## Responsible AI Usage

AI tools were used for:
- Boilerplate scaffolding (handler/service/repo structure)
- Terraform and Helm syntax lookups
- Test case generation

All decisions personally reviewed:
- Architecture choices (Kind, Terraform+Helm split, golang-migrate)
- SQL schema design and constraints
- Kubernetes resource sizing, probe configuration, security contexts
- All Terraform plans reviewed before apply
- Smoke tests run and verified locally
