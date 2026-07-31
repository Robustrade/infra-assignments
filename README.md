# Config Service — Local Kubernetes Deployment

A small Go HTTP service backed by PostgreSQL, deployed to a local Kubernetes
cluster (Kind) with Terraform-provisioned infrastructure and scripted
deploy/validate/teardown automation.

## Contents
- [Architecture](#architecture)
- [API Contract](#api-contract)
- [Repository Layout](#repository-layout)
- [Persistence Setup](#persistence-setup)
- [Configuration & Secrets Strategy](#configuration--secrets-strategy)
- [Infrastructure Design](#infrastructure-design)
- [Health Checking](#health-checking)
- [Local Setup — Step by Step](#local-setup--step-by-step)
- [Validation](#validation)
- [Operational Assumptions](#operational-assumptions)
- [Known Limitations](#known-limitations)
- [What I'd Change for Production](#what-id-change-for-production)

---

## Architecture

```
                      ┌─────────────────────────────┐
   curl/client  ───►  │  Service: config-service      │  NodePort :30080
                      │  (k8s/app/service.yaml)       │
                      └──────────────┬───────────────┘
                                     │
                      ┌──────────────▼───────────────┐
                      │  Deployment: config-service    │  2 replicas
                      │  handler -> service -> repo     │  rolling updates
                      └──────────────┬───────────────┘
                                     │ DSN from ConfigMap + Secret
                      ┌──────────────▼───────────────┐
                      │  Service: postgres (ClusterIP) │
                      └──────────────┬───────────────┘
                                     │
                      ┌──────────────▼───────────────┐
                      │  Deployment: postgres          │  1 replica + PVC
                      └────────────────────────────────┘
```

The Go application is layered:

```
cmd/server/main.go        wiring, migrations, graceful shutdown
internal/handler          HTTP layer — decodes/encodes JSON, maps errors to status codes
internal/service          business logic — validation, orchestration
internal/repository       all SQL lives here, nothing above it knows it's Postgres
internal/model            domain types + validation rules
internal/config           env-var loading
```

Handlers never touch `database/sql` directly, and the repository never
knows about HTTP status codes — each layer has one job, which is what
the assignment asks for under "Application Structure."

## API Contract

### `GET /ping`
Liveness check. Always returns `200 pong` as plain text as long as the
HTTP server is running. Does not touch the database (see [Health
Checking](#health-checking) for why).

### `GET /readyz`
Readiness check (not explicitly required by the assignment, but
necessary to give Kubernetes a real signal — see below). Pings the
database. Returns `200 {"status":"ready"}` or `503
{"status":"not ready","reason":"database unreachable"}`.

### `GET /configs/{id}`
`{id}` is the caller-supplied primary key of a config record (e.g.
`cfg_1`) — not a database-generated surrogate id.

- **200** — returns the full record:
  ```json
  {"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service",
   "log_level":"INFO","created_at":"...","updated_at":"..."}
  ```
- **404** — `{"error":"config not found"}` if no record has that id.
- **400** — if the id path segment is empty (shouldn't normally happen given routing, kept as a defensive check).

### `POST /configs`
Upserts a record by `id`. Required fields: `id`, `host`, `port`,
`app_name`, `log_level` (one of `DEBUG`, `INFO`, `WARN`, `ERROR`).

- **200** — returns the stored record (whether it was newly created or
  overwrote an existing one — the endpoint is explicitly an upsert, so
  we don't distinguish 200 vs 201).
- **400** — `{"errors":["port must be between 1 and 65535", ...]}` if
  validation fails; all violations are returned together, not just the
  first one.

Upsert behavior: a full overwrite of the mutable fields
(`host`/`port`/`app_name`/`log_level`) keyed on `id`, implemented as a
single `INSERT ... ON CONFLICT (id) DO UPDATE` statement — atomic, so
two concurrent upserts of the same id can't race into a corrupt
read-modify-write.

## Repository Layout

```
app/                Go application
  cmd/server/        entrypoint
  internal/          handler / service / repository / model / config
  migrations/        SQL schema
  Dockerfile
infra/terraform/     Terraform: namespace, secret, Postgres
k8s/
  namespace.yaml
  postgres/          raw manifests (manual fallback / reference — see below)
  app/               application Deployment/Service/ConfigMap
scripts/             setup-cluster.sh, deploy.sh, smoke-test.sh, teardown.sh
Makefile             ties it all together
```

**Why this layout is maintainable:** application code, infra-as-code,
and Kubernetes manifests are three separate top-level concerns that
change at different rates and are usually owned/reviewed differently
(an app engineer touches `app/`, a platform engineer touches
`infra/`+`k8s/`). Nothing in `app/` knows about Kubernetes; nothing in
`k8s/`/`infra/` knows about Go internals. `scripts/` is the only place
that has to know about both, which keeps the automation glue in one
easy-to-find spot instead of scattered across READMEs.

## Persistence Setup

Schema (`app/migrations/001_init.sql`):

```sql
CREATE TABLE configs (
    id          TEXT PRIMARY KEY,
    host        TEXT NOT NULL,
    port        INTEGER NOT NULL CHECK (port > 0 AND port <= 65535),
    app_name    TEXT NOT NULL,
    log_level   TEXT NOT NULL CHECK (log_level IN ('DEBUG','INFO','WARN','ERROR')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_configs_updated_at ON configs (updated_at);
```

- **Primary key**: `id` is the natural key clients already use to
  address records — no separate surrogate key, which would just be a
  redundant unique index for no benefit.
- **Constraints**: `port` and `log_level` are constrained at the DB
  level too (`CHECK`), as defense-in-depth beyond app-level validation,
  in case something ever writes to this table directly.
- **Index**: on `updated_at`, anticipating an operational "what
  changed recently" query without a full table scan.

**How it's applied**: the SQL file is embedded into the Go binary
(`//go:embed`) and executed once at startup — idempotent because it
uses `CREATE TABLE IF NOT EXISTS`. For an app this small, this is
simpler and more reproducible than wiring in a full migration
framework and a separate migration Job. See [Known
Limitations](#known-limitations) for what this trades away.

**How it's provisioned locally**: Terraform creates the Postgres
Deployment/PVC/Service (see below); the app then creates its own
schema on boot. `scripts/deploy.sh` sequences this correctly (Postgres
up and passing readiness → app rolls out → app runs its migration on
boot → app passes its own readiness).

## Configuration & Secrets Strategy

- **Non-secret config** (`DB_HOST`, `DB_PORT`, `APP_PORT`,
  `DB_SSLMODE`) lives in a Kubernetes `ConfigMap`
  (`k8s/app/configmap.yaml`) and is injected as environment variables.
- **Secrets** (`DB_USER`, `DB_PASSWORD`, `DB_NAME`) live in a
  Kubernetes `Secret` (`k8s/postgres/secret.yaml`, also created by
  Terraform) and are injected the same way.
- The Go app never reads Kubernetes objects directly — it only reads
  environment variables (`internal/config/config.go`), so the same
  binary runs unmodified in Docker Compose, bare-metal, or Kubernetes.
- **Locally**, the Secret contains plaintext throwaway credentials
  committed to this repo. That's acceptable *only* because this is a
  disposable local Kind cluster.
- **In production**, we would never commit real credentials, even
  base64-encoded (base64 is encoding, not encryption). We'd use a
  secrets manager (AWS Secrets Manager / Vault / Azure Key Vault) with
  the External Secrets Operator or a CSI driver to sync values into
  the cluster at runtime, rotate independently of deploys, and
  restrict RBAC read access to the Secret object itself.

## Infrastructure Design

**Cluster choice**: Kind. It runs as plain Docker containers (no VM
driver required), starts in well under a minute, and `kind
load docker-image` gives a clean way to get a locally built image into
the cluster without standing up a registry — good fit for a
reproducible local-only assignment. Minikube or k3d would work
equally well; the manifests aren't Kind-specific.

**Database provisioning**: PostgreSQL runs as a Kubernetes Deployment
(not a StatefulSet) with a single replica and a PVC. A StatefulSet is
the textbook-correct choice for databases (stable identity, per-replica
storage) but adds complexity we don't need at replica count 1. If this
needed to scale or run HA, it would move to a StatefulSet or, better,
a dedicated operator (CloudNativePG/Zalando).

**Deployment strategy split** (Terraform vs. manifests) — this is the
one tradeoff the assignment explicitly asks to be justified:

| Layer | Tool | Why |
|---|---|---|
| Namespace, Postgres Secret, Postgres Deployment/PVC/Service | Terraform (`infra/terraform/`) | Changes rarely; benefits from state tracking, `plan` review, and explicit `destroy` |
| App ConfigMap/Deployment/Service | `kubectl apply` (`k8s/app/`) | Changes on every code iteration; re-running Terraform apply for every rebuild adds state-lock/plan-diff overhead not worth paying during a fast local edit-deploy loop |

The raw YAML under `k8s/postgres/*.yaml` describes the *same* Postgres
resources Terraform creates — kept as a manual fallback
(`kubectl apply -f k8s/postgres/`) for debugging without touching
Terraform state, not as a second source of truth to keep in sync by
hand in production.

**Networking / service exposure**: Postgres is `ClusterIP` only —
never reachable outside the cluster. The app is `NodePort` on `30080`
for zero-friction local `curl` access; a `kind` cluster config maps
that node port to the same host port. In production this would be
`ClusterIP` behind an Ingress/API Gateway with TLS, not a directly
exposed NodePort.

## Health Checking

Liveness (`/ping`) and readiness (`/readyz`) are deliberately split and
back different Kubernetes behaviors:

- **Liveness** answers "is the process alive and able to serve HTTP at
  all." It never touches the database. If it depended on the DB, a
  slow/down database would cause Kubernetes to kill and restart
  otherwise-healthy app pods — restarting the app can't fix a downed
  database, so this would make an outage worse by adding pointless
  restart churn on top of it.
- **Readiness** answers "can this pod serve real traffic right now."
  It pings the database with a 2s timeout. If the DB is unreachable,
  the pod is pulled out of the Service's endpoint list (traffic stops
  routing to it) but is **not** restarted — restarting doesn't fix an
  external dependency, and killing every replica during a brief DB
  blip would turn a partial degradation into a total outage.

At startup, the app also retries the DB connection (10 attempts, 2s
apart) before giving up and crashing — because in Kubernetes, Pod
start order between the app and Postgres isn't guaranteed, and a
freshly-scheduled Postgres pod may take a few seconds longer to accept
connections than the app takes to start.

## Local Setup — Step by Step

Prerequisites: Docker, [kind](https://kind.sigs.k8s.io/), `kubectl`,
[Terraform](https://developer.hashicorp.com/terraform/install) >= 1.5,
Go >= 1.22 (only needed if you want to run `go test` outside Docker).

```bash
# 1. Create the local cluster (idempotent — safe to re-run)
make cluster-up

# 2. Build the image, provision infra (Terraform), deploy the app, wait for rollout
make deploy

# 3. Validate the whole thing end-to-end
make smoke-test

# 4. When you're done
make teardown
```

Or run `make all` to do steps 1–3 in one shot.

Manual equivalent, if you want to see each step:

```bash
./scripts/setup-cluster.sh
docker build -t config-service:local ./app
kind load docker-image config-service:local --name config-service
cd infra/terraform && terraform init && terraform apply -auto-approve && cd -
kubectl -n config-service rollout status deployment/postgres
kubectl apply -f k8s/app/
kubectl -n config-service rollout status deployment/config-service
```

Then, from another terminal:

```bash
curl http://localhost:30080/ping
curl -X POST http://localhost:30080/configs \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'
curl http://localhost:30080/configs/cfg_1
```

## Validation

- **`make test`** — Go unit tests: config validation rules
  (`internal/model/config_test.go`) and a liveness-handler test proving
  `/ping` has no DB dependency (`internal/handler/health_handler_test.go`).
- **`make smoke-test`** — black-box deployment validation
  (`scripts/smoke-test.sh`): waits for `/ping`, checks `/readyz` is
  `200` (proves DB connectivity from inside the cluster), creates a
  config via `POST /configs`, reads it back via `GET /configs/{id}`,
  and checks a 404 on an unknown id.

**What's not automated, and why**: there's no automated test that
exercises the repository layer against a real Postgres instance
(e.g. via testcontainers) — that's the next thing I'd add. Today the
smoke test covers that path end-to-end through the real HTTP API
instead, which gives less isolated failure signal but does prove the
full path (handler → service → repository → Postgres → back) actually
works after a real deployment, which matters more for this assignment.

## Operational Assumptions

- Single Postgres replica; a Postgres outage is a real outage for
  writes/reads — there's no failover. Acceptable for local dev, not
  for production.
- The app retries its DB connection at startup but does not implement
  connection retry/backoff *mid-request* — a request that hits the DB
  during a transient blip returns a 500 rather than retrying
  internally. Kubernetes readiness handles the "don't route to a
  known-bad pod" case; this doesn't yet handle "this one request hit a
  1-second blip."
- Rollouts use `maxUnavailable: 0` / `maxSurge: 1` so a `kubectl
  rollout restart` never drops total capacity, at the cost of briefly
  running one extra pod during the transition.

## Known Limitations

- Schema changes are applied via a single idempotent SQL file executed
  at app startup, not a versioned migration tool. This is fine for one
  additive schema, but doesn't give you safe, reviewable, one-way
  migrations as the schema evolves — I'd introduce `golang-migrate`
  (or similar) run as a pre-deploy Job once there's more than one
  migration to sequence.
- No automated repository-level test against a real database
  (testcontainers-go would be the natural next addition).
- No metrics endpoint (e.g. Prometheus `/metrics`) yet — logs are
  structured-ish (single-line, includes method/path/latency) but
  there's no numeric time-series signal beyond that.
- Single Postgres replica, no backup/restore automation — acceptable
  for local/dev only.

## What I'd Change for Production

- Real secrets management (Vault/Secrets Manager + External Secrets
  Operator), not a committed Kubernetes `Secret`.
- Managed Postgres (RDS/Cloud SQL/Azure Database for PostgreSQL)
  instead of an in-cluster Deployment, with automated backups and
  point-in-time recovery.
- Versioned migrations via a dedicated tool, run as a pre-deploy Job
  gating the rollout.
- Ingress + TLS instead of a NodePort.
- `/metrics` endpoint scraped by Prometheus, plus dashboards and
  alerting on error rate / latency / readiness-flap frequency.
- Remote Terraform state (S3+DynamoDB or Terraform Cloud) instead of
  local state, and a real environment split (dev/staging/prod
  workspaces or directories).
- Horizontal Pod Autoscaler on the app Deployment once there's real
  traffic data to size thresholds against.

## Responsible AI Usage

I used AI assistance to scaffold this project quickly, given the 3–5
hour time expectation. What that looked like in practice:

- **Where it helped**: generating the initial boilerplate across
  layers (handler/service/repository split, Kubernetes manifest
  structure, Terraform resource definitions, shell script skeletons)
  much faster than typing it by hand, and keeping the inline rationale
  comments consistent with the actual code as it was written.
- **What I verified/would verify before merging**: I don't have a Go
  toolchain or a live Kubernetes cluster in the environment I built
  this in, so I have **not** run `go build`, `go test`, or an actual
  `make deploy` against a real cluster — the code was written
  carefully and reviewed for correctness, but treat this as
  unverified-by-execution and run the full local workflow above before
  relying on it. In a real submission I would run `make test`, `make
  deploy`, and `make smoke-test` myself, fix anything that surfaced,
  and only then open the PR.
