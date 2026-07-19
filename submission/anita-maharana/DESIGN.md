# Design Notes — Config Service

Written before implementation, per the assignment's documentation-first requirement.
This is the intended behavior and operating model; the final README reconciles this
with anything that changed during build.

## API Contract

### `GET /ping`
Liveness only — always returns `200 pong` if the process is up. Does **not** touch
the database, so a slow/unavailable DB never causes liveness failures and pod
restart loops.

### `GET /healthz/ready`
Readiness — pings the database (`SELECT 1`). Returns `200 ok` if reachable, `503`
otherwise. This is what a readiness probe should use so traffic isn't routed to a
pod that can't serve `/configs`. (Addition beyond the minimum spec, justified by the
assignment explicitly asking "how does the service signal readiness vs liveness".)

### `GET /configs/{id}`
- `id` — the config's primary key, a caller-supplied string slug (e.g. `cfg_1`).
  Not a DB-generated surrogate key, since configs are named/referenced by callers,
  not auto-incremented.
- `200` — JSON body of the config record.
- `404` — `{"error": "config not found"}` when no row matches.
- `400` — empty/invalid `id` path segment.
- `500` — DB error, logged with request context, generic message returned (no
  internal error strings leaked to the client).

### `POST /configs`
Upsert by `id` (insert if new, full replace of the other fields if it exists —
`ON CONFLICT (id) DO UPDATE`). Chosen over partial-patch semantics because the
assignment describes this as a single record representing full config state, and
upsert-by-replace is simpler to reason about and test than merge semantics.

Required fields: `id`, `host`, `port`, `app_name`, `log_level`.
Validation:
- `id`: non-empty, max 128 chars
- `host`: non-empty
- `port`: 1–65535
- `log_level`: one of `DEBUG|INFO|WARN|ERROR` (case-insensitive, normalized to upper)

`400` on validation failure with a field-level error message. `201` on insert,
`200` on update.

## Local Architecture

```
                 ┌─────────────────────────┐
 developer  ───► │ kind cluster             │
 (kubectl/  ───► │  ┌────────────────────┐  │
  curl)          │  │ config-service      │  │
                 │  │ (Deployment,        │  │
                 │  │  2 replicas)        │  │
                 │  │  - liveness /ping   │  │
                 │  │  - readiness        │  │
                 │  │    /healthz/ready   │  │
                 │  └─────────┬──────────┘  │
                 │            │ DATABASE_URL │
                 │            ▼              │
                 │  ┌────────────────────┐  │
                 │  │ postgres            │  │
                 │  │ (Deployment + PVC)  │  │
                 │  └────────────────────┘  │
                 └─────────────────────────┘
```

- Cluster: `kind`, chosen because it's Docker-native (no VM/hypervisor overhead),
  fast to bring up/tear down repeatedly during iteration, and lets us `kind load
  docker-image` straight from a local build without pushing to a registry.
- Service exposure: `kubectl port-forward` for local validation (simplest,
  no ingress controller needed for a local assignment). Documented as the
  first thing to swap for a real Ingress/LoadBalancer in production.

## Infra / Deployment Flow

1. `make cluster` — create kind cluster if not already present (idempotent).
2. `make build` — `docker build` the app image, `kind load docker-image` into the cluster.
3. `make apply` — `terraform apply` in `infra/terraform`, which uses the
   Kubernetes provider to create the namespace, ConfigMap, Secret, Postgres
   Deployment/PVC/Service, and the app's Helm release (via `helm_release`
   resource) — so Terraform is the single entrypoint that owns "what's running",
   while Helm owns "how the app manifests are templated". This gives Terraform
   a real, non-trivial job (state tracking, drift detection, dependency
   ordering DB → app) rather than a token bootstrap file.
4. `make migrate` — Postgres schema migrations run automatically: the app
   embeds its migration files and applies them on startup before it starts
   listening. No separate manual migration step is required, but `make migrate`
   is available to run migrations against a port-forwarded DB in isolation
   (e.g., to inspect schema state without starting the app).
5. `make validate` — smoke test script: waits for rollout, curls `/ping`, curls
   `/healthz/ready`, POSTs a config, GETs it back, asserts the round-trip.
6. `make down` — tear down the kind cluster.

## Infrastructure Components

- **kind** — local Kubernetes cluster.
- **Terraform (`kubernetes` + `helm` providers)** — provisions namespace,
  Postgres (Deployment, PVC, Service, ConfigMap, Secret), and installs the
  app's Helm chart. Terraform state is local (`terraform.tfstate`, gitignored)
  since this is a single-operator local environment.
- **Helm chart** — templates the app's Deployment, Service, ConfigMap, Secret,
  and probes. Chosen over raw YAML/Kustomize because it's reusable across
  environments via `values.yaml` and is explicitly called out as earning bonus
  credit in the assignment.
- **PostgreSQL** — single-replica Deployment + PVC for this local assignment
  (not a StatefulSet — a single pod doesn't need stable network identity or
  ordered scaling; a real production setup would use a managed Postgres or a
  StatefulSet/operator with replication).

## Configuration and Secrets Strategy

| Value | Source | Why |
|---|---|---|
| `APP_PORT`, `LOG_LEVEL` | ConfigMap | non-sensitive, safe to read in `kubectl describe` |
| `DB_HOST`, `DB_PORT`, `DB_NAME` | ConfigMap | topology info, not sensitive on a local cluster |
| `DB_USER`, `DB_PASSWORD` | Secret | credentials — kept out of ConfigMap/manifests entirely |

- Nothing is hardcoded in the Docker image or source code; all of the above are
  read from environment variables at startup, injected via `envFrom` in the
  Helm chart.
- Locally, the Postgres password is generated by Terraform (`random_password`)
  and written directly into the Kubernetes Secret — it is **never** committed
  to git, never appears in `values.yaml`, and Terraform state (which does
  contain it) is gitignored.
- **What changes for production**: pull credentials from a real secrets
  manager (Vault, AWS Secrets Manager, or Sealed Secrets/External Secrets
  Operator for GitOps flows) instead of letting Terraform generate and store
  them in local state; enable encryption-at-rest for the Secret objects (etcd
  encryption); rotate credentials; use mTLS between app and DB.

## Health Checking

- **Liveness** (`/ping`): process-level only, no DB dependency, restart the pod
  if this fails since it indicates the HTTP server itself is wedged.
- **Readiness** (`/healthz/ready`): DB-dependent, pulls the pod out of the
  Service endpoints if the DB is unreachable, without killing the pod — the app
  keeps retrying and rejoins once the DB recovers.
- On startup, the app retries the initial DB connection with backoff (5
  attempts, exponential) before failing the readiness check; it does not crash
  the process on transient DB unavailability.

## Persistence Setup

`configs` table:
```sql
CREATE TABLE IF NOT EXISTS configs (
    id          TEXT PRIMARY KEY,
    host        TEXT NOT NULL,
    port        INTEGER NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name    TEXT NOT NULL,
    log_level   TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
```
- `id` as primary key (TEXT, not SERIAL) since callers name their own configs
  and look them up by that same name — no separate surrogate key needed.
- `CHECK` constraint on `port` enforces validity at the DB layer as a second
  line of defense behind application-level validation.
- `created_at`/`updated_at` support future auditing/troubleshooting without
  being required by the current API.
- No additional indexes beyond the primary key — at this scale and with only
  point lookups by `id`, the PK index is sufficient.

## Operational Assumptions

- Single Postgres replica is acceptable for a local/dev assignment; not
  suitable as-is for production HA.
- One operator/developer at a time runs this locally — local Terraform state
  is not designed for concurrent use.
- No TLS between app and DB locally (cluster-internal traffic only); would be
  required before this touched a shared/production network.

## Known Limitations (anticipated up front)

- No connection pooling tuning beyond driver defaults.
- No rate limiting or auth on the API — out of scope for a local config
  service assignment, but would be required before any external exposure.
- No Prometheus metrics in the first pass (stretch goal, added if time
  remains after the core path is solid).
