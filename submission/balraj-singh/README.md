# config-service

A small configuration service in Go, running on a local Kubernetes cluster with
PostgreSQL, provisioned by Terraform and deployed from manifests. One command
takes a clean machine to a validated, running system.

```
make up
```

---

## 1. Architecture

```
┌─────────────────────── kind cluster: config-service ────────────────────────┐
│                                                                             │
│  namespace: config-service                    (created by Terraform)        │
│                                                                             │
│  ┌────────────────────────────┐          ┌────────────────────────────┐     │
│  │ Deployment                 │          │ StatefulSet                │     │
│  │ config-service             │ DATABASE │ postgres:16-alpine         │     │
│  │  · GET /ping    liveness   │─ _URL ──▶│  · PVC 1Gi                 │     │
│  │  · GET /healthz readiness  │          │  · pg_isready probes       │     │
│  │  · env from ConfigMap      │          │  · credentials from Secret │     │
│  │  · DATABASE_URL from Secret│          │  (owned by Terraform)      │     │
│  └─────────────┬──────────────┘          └────────────────────────────┘     │
│                │ Service config-service (ClusterIP :8080)                   │
└────────────────┼────────────────────────────────────────────────────────────┘
                 │ kubectl port-forward
                 ▼
             developer / smoke test
```

Inside the process, a request crosses four layers:

```
HTTP ──▶ handler ──▶ service ──▶ Repository interface ──┬── postgres  (DATABASE_URL set)
         parse,      business                           └── in-memory (fallback, tests)
         validate,   logic
         encode
```

The handler holds no business rules, the service holds no SQL, and the
repository holds no HTTP. Swapping storage is a one-line change in `cmd/main.go`
because both implementations satisfy the same interface — which is also what
makes the test suite hermetic.

---

## 2. Repository layout

```
submission/balraj-singh/
├── cmd/main.go                     wiring and process lifecycle
├── internal/
│   ├── config/                     environment parsing (the only os.Getenv)
│   ├── domain/                     Config record + the single Validate authority
│   ├── handler/                    routes, JSON codecs, status mapping, tests
│   ├── logging/                    slog JSON logger
│   ├── repository/                 storage interface and its implementations
│   │   ├── memory.go               in-memory, for tests and un-provisioned runs
│   │   ├── postgres.go             database/sql implementation + migration runner
│   │   └── migrations/*.sql        schema, embedded into the binary
│   └── service/                    business-logic seam
├── infra/terraform/                environment layer: namespace, secrets, PostgreSQL
├── k8s/                            deployment layer: ConfigMap, Deployment, Service
├── scripts/smoke.sh                end-to-end validation against a live cluster
├── Dockerfile                      multi-stage build to a distroless image
└── Makefile                        every workflow command, including CI parity
```

Application code and infrastructure code sit side by side but never mix: nothing
under `internal/` knows what a namespace is, and nothing under `infra/` or `k8s/`
knows what a handler is. The split is by layer rather than by environment
because there is exactly one environment here; a second one would become
`infra/terraform/environments/<name>` with the current files moved into a module.

---

## 3. Prerequisites

| Tool | Version used | Needed for |
|---|---|---|
| Docker | 24+ | building the image, running the cluster, running every `verify` gate |
| kind | 0.23+ | creating the local Kubernetes cluster |
| kubectl | 1.29+ | applying manifests, port-forwarding, troubleshooting |
| Terraform | 1.8.5 | provisioning the namespace, secrets and PostgreSQL |
| make | any | the command surface below |
| bash + curl | any | the smoke test |

Go is **not** required on the host: the image build compiles inside a container,
and `make verify` runs the Go toolchain in a container too.

---

## 4. Running it

### Quickstart

```bash
make up
```

That is the whole path from nothing to a validated system. It runs, in order:

| Step | Target | What happens |
|---|---|---|
| 1 | `cluster` | `kind create cluster --name config-service --wait 120s` |
| 2 | `provision` | `terraform init` + `apply`: namespace, generated password, both Secrets, PostgreSQL StatefulSet and Service |
| 3 | `image` | `docker build -t config-service:latest .` |
| 4 | `load` | `kind load docker-image` — no registry needed, which is why the image tag is fixed and `imagePullPolicy` is `IfNotPresent` |
| 5 | `deploy` | `kubectl apply -f k8s/` then wait on the rollout |
| 6 | `smoke` | write a record, read it back, assert the round trip |

A successful run ends with `SMOKE OK`.

### The same thing without make

```bash
kind create cluster --name config-service --wait 120s
terraform -chdir=infra/terraform init -input=false
terraform -chdir=infra/terraform apply -auto-approve -input=false
docker build -t config-service:latest .
kind load docker-image config-service:latest --name config-service
kubectl apply -f k8s/
kubectl -n config-service rollout status deploy/config-service --timeout=120s
bash scripts/smoke.sh
```

### Reaching the API

```bash
kubectl -n config-service port-forward svc/config-service 8080:8080
```

### Tearing down

```bash
make destroy
```

`make destroy` deletes the cluster, and with it the namespace, the database and
its volume. Because every input is either generated or defaulted, `make up`
afterwards produces an equivalent system from scratch — that repeatability is
the point of the split between generated credentials and committed manifests.

---

## 5. API

Base URL below assumes the port-forward above.

### `GET /ping`

Liveness. Always answers while the process is serving.

```bash
$ curl -s localhost:8080/ping
pong
```

### `GET /healthz`

Readiness. Answers `200` only when storage responds to a ping.

```bash
$ curl -s localhost:8080/healthz
{"status":"ok"}
```

`503 {"status":"unavailable"}` when the database is unreachable.

### `POST /configs`

Creates or replaces a configuration record. `id` is a caller-supplied opaque
identifier — the service does not generate one — and it is the conflict key, so
the same `id` posted twice replaces the earlier record in a single statement
rather than a read-modify-write.

```bash
$ curl -s -X POST localhost:8080/configs \
    -H 'Content-Type: application/json' \
    -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'
{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}
```

Returns `200` for both create and update. Distinguishing them would need an
extra `RETURNING`-based check; the endpoint is documented as idempotent-by-id
instead, which is what a configuration store wants.

Validation, applied by `domain.Config.Validate()` and mirrored by database
constraints:

| Field | Rule |
|---|---|
| `id` | required, non-blank |
| `host` | required, non-blank |
| `port` | integer, 1–65535 |
| `app_name` | required, non-blank |
| `log_level` | one of `DEBUG`, `INFO`, `WARN`, `ERROR`; normalised to upper case before storage |

A failure returns `400` naming the offending field:

```bash
$ curl -s -X POST localhost:8080/configs \
    -d '{"id":"cfg_1","host":"localhost","port":70000,"app_name":"svc","log_level":"INFO"}'
{"error":"port must be between 1 and 65535"}
```

### `GET /configs/{id}`

```bash
$ curl -s localhost:8080/configs/cfg_1
{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}

$ curl -s localhost:8080/configs/nope
{"error":"config not found"}
```

### Status codes

| Condition | Status |
|---|---|
| Success | `200` |
| Malformed JSON or failed validation | `400` |
| Unknown id | `404` |
| Storage failure | `500`, generic body, cause in the logs |
| Readiness with unreachable storage | `503` |

Every error body is `{"error":"..."}` — one shape, one encoder.

---

## 6. Configuration

| Variable | Source | Default | Purpose |
|---|---|---|---|
| `APP_PORT` | ConfigMap `config-service` | `8080` | Listen port; rejected at startup if outside 1–65535 |
| `LOG_LEVEL` | ConfigMap `config-service` | `INFO` | slog level; an unrecognised value falls back to `INFO` rather than failing |
| `DATABASE_URL` | Secret `config-service-db` (Terraform-generated) | unset | PostgreSQL DSN; unset selects in-memory storage |

Non-secret values live in a ConfigMap, the credential lives in a Secret, and
`internal/config` is the only package that reads the environment — so the full
set of knobs is visible in one file. Values are read once at startup, so a
ConfigMap change needs `kubectl -n config-service rollout restart
deploy/config-service`.

The Secret reference is marked `optional: true`. Before `terraform apply` has
run, the pod still starts and serves from memory with a warning in its logs
instead of crash-looping on a missing Secret. That is a deliberate degraded
mode, not an accident: it keeps `docker run config-service:latest` useful and
keeps the failure legible.

---

## 7. Health model

| Probe | Endpoint | Question it answers | Consequence of failure |
|---|---|---|---|
| Liveness | `GET /ping` | Is the process serving? | kubelet restarts the container |
| Readiness | `GET /healthz` | Is storage reachable? | Pod leaves the Service endpoints; no restart |

They are deliberately different endpoints. If liveness also checked the
database, a database outage would restart every application pod — which cannot
fix the database, loses in-flight work, and turns one incident into two. The
correct behaviour is to stop routing traffic and keep the process alive so it
recovers the moment the dependency does.

PostgreSQL uses `pg_isready` for both probes, which reports the server accepting
connections rather than merely the port being open.

---

## 8. Database and migrations

```sql
CREATE TABLE IF NOT EXISTS configs (
    id         TEXT PRIMARY KEY,
    host       TEXT        NOT NULL,
    port       INTEGER     NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name   TEXT        NOT NULL,
    log_level  TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

The identifier is caller-supplied and opaque, so it is the natural primary key,
and its index is the only one the access pattern needs — every read is a lookup
by id. `NOT NULL` and the port `CHECK` restate the application's validation at
the storage boundary, so the invariant survives anything that writes without
going through the API. The timestamps give basic audit visibility; `updated_at`
is maintained by the upsert statement.

Migrations are `.sql` files embedded into the binary with `go:embed` and applied
during startup, before the server accepts traffic. Each file runs inside one
transaction that first claims its version row:

```sql
INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT DO NOTHING
```

If the claim affects zero rows the migration has already been applied and the
transaction rolls back untouched. Because `version` is a primary key, two
replicas starting at once serialise on it: one applies the change, the other
observes the conflict and skips. Startup is therefore idempotent and safe to
repeat, which is what makes `make up` re-runnable.

**In production this would move out of the process.** Migration-at-startup ties
schema changes to boot time and to replica count. The next step is a Kubernetes
`Job` (or an init container) running `golang-migrate`, gated in the deployment
pipeline before the rollout, so schema and application version advance
independently.

---

## 9. Infrastructure split

Terraform owns the **environment**: the namespace, the generated database
password, both Secrets, and PostgreSQL itself. Manifests own the **application**:
ConfigMap, Deployment, Service.

The boundary follows change frequency and ownership of state. The application is
redeployed constantly and holds nothing, so it belongs to `kubectl apply` —
shipping a code change should not require a `terraform apply` against
infrastructure it does not touch. The database and its credential change rarely
and hold state that must not be recreated by accident, so they belong to
Terraform, where the plan is reviewable and the credential is generated rather
than typed.

PostgreSQL is a StatefulSet with a `volumeClaimTemplate` rather than a
Deployment: it gets a stable identity and a volume whose lifecycle is not tied
to a rescheduled pod. `PGDATA` points at a subdirectory of the mount because the
image refuses to initialise into a volume root that is not empty.

The official `postgres:16-alpine` image is used directly rather than a community
Helm chart, which keeps the dependency surface to one image and the failure
modes readable.

`terraform apply` is idempotent, so `make up` on an existing cluster converges
rather than duplicates.

---

## 10. Secrets

| Value | Locally | In production |
|---|---|---|
| Database password | `random_password` generated during apply, delivered as a Kubernetes Secret | External secret manager (Vault, External Secrets Operator, cloud secret manager) |
| `DATABASE_URL` | Composed by Terraform into Secret `config-service-db` | Same, sourced from the manager, with `sslmode=require` |
| `APP_PORT`, `LOG_LEVEL` | ConfigMap | Unchanged, with per-environment overlays |

No credential is written to git, typed into a manifest, or passed on a command
line — there is deliberately no `db_password` variable to set.

**The honest caveat:** Terraform state is local here, and state records the
generated password in plain text. That is acceptable for a laptop cluster whose
entire lifetime is `make up` to `make destroy`, and `.gitignore` keeps it out of
the repository, but it is not a production posture. In a real environment the
state moves to an encrypted remote backend with locking, and the password comes
from a secret manager that Terraform references rather than generates. In-cluster,
the next steps are encryption at rest for etcd and a NetworkPolicy restricting
who can reach PostgreSQL.

---

## 11. Validating a change

```bash
make verify
```

Reproduces all six CI jobs locally, entirely in containers, pinned to the same
versions CI uses:

| Gate | Tool |
|---|---|
| Formatting | `gofmt -l` |
| Correctness | `go vet`, `go test ./... -count=1 -race` |
| Lint | `golangci-lint` v1.59.1 |
| Terraform | `fmt -check -recursive`, `init -backend=false`, `validate` (1.8.5) |
| YAML | `yamllint` against the repository's `.yamllint.yml` |
| Manifests | `kubeconform -strict` |
| Image | `docker build` |

```bash
make smoke
```

Validates the deployed system rather than the source: it waits for the rollout,
port-forwards, checks `/ping` and `/healthz`, writes a record, reads it back and
asserts the value survived, and confirms an unknown id returns `404`. A pass
means the HTTP layer, the service, the database connection and the migration
that created the table are all correct together — which no unit test can show.

The Go test suite covers endpoint behaviour against the in-memory repository:
liveness, readiness, the create-and-read round trip, upsert replacement, `404`
for a missing record, a table of rejected field values, and a malformed body. It
is hermetic — no database, no network, no sleeps — so it is fast and safe under
`-race`.

**What is not automated, and why:** there is no Go test against a real
PostgreSQL. It would need a container per run (testcontainers or a CI service
container) for coverage that `scripts/smoke.sh` already provides against the
real deployed stack. If this grew, the first additions would be an integration
test for the migration runner's concurrent path, and one for `ErrNotFound`
translation, since those are the two places where the Postgres implementation
can diverge from the in-memory one in a way the current tests cannot see.

---

## 12. Troubleshooting

Work down this list; each step narrows the problem.

```bash
make status                                        # what exists and what phase it is in
kubectl -n config-service rollout status deploy/config-service
make logs                                          # structured JSON, one line per request
kubectl -n config-service describe pod -l app=config-service
kubectl -n config-service logs statefulset/postgres
```

| Symptom | Likely cause | Fix |
|---|---|---|
| Pod `ErrImagePull` / `ImagePullBackOff` | Image was built but not loaded into Kind | `make image load` |
| Pod is `Running` but never `Ready` | `/healthz` failing: PostgreSQL not up, or credentials mismatched | `kubectl -n config-service get pods -l app=postgres`, then `make logs` |
| Logs say `falling back to in-memory storage` | `DATABASE_URL` Secret is absent — Terraform has not been applied | `make provision`, then `kubectl -n config-service rollout restart deploy/config-service` |
| App pod `CrashLoopBackOff` at startup | Migration failed, or the database refused the connection for 30s | `make logs` — the error names which |
| PostgreSQL pod `Pending` | No PersistentVolume available on the cluster | `kubectl -n config-service describe pvc` |
| `terraform apply` cannot reach the cluster | Wrong context | check `kubectl config current-context` against the `kube_context` variable |

Every log line is JSON on stdout with a level, and each request logs its method,
path, status and duration, so a failing endpoint is greppable rather than
guessable.

---

## 13. Known limitations

- Single-node Kind and a single PostgreSQL replica. There is no HA story
  locally, and no PodDisruptionBudget, because there is nothing to disrupt.
- Migrations run at application startup. Documented above, with the production
  alternative.
- No Prometheus metrics endpoint. Logs and probes cover the operational
  questions this service raises; metrics would be the next addition, exposing
  request rate, latency and database pool saturation on `/metrics`.
- `POST /configs` returns `200` for both create and update.
- No integration test against a real PostgreSQL — covered end to end by
  `scripts/smoke.sh` instead, as explained above.
- Terraform state is local and contains the generated password.
- The driver is `lib/pq` rather than `pgx`. CI pins Go 1.22, and every `pgx/v5`
  release that still builds on 1.22 transitively requires `golang.org/x/crypto`
  and `golang.org/x/text` at versions carrying unpatched HIGH advisories, whose
  fixes require Go 1.23 or newer. `lib/pq` has no dependencies at all, so the
  module graph is a single package and the vulnerability scan is clean by
  construction. `pgx` is the better-maintained driver and would be the choice on
  a newer toolchain; because the repository sits behind `database/sql`, moving
  back is an import and a driver name.
- The service exposes no authentication. Anything reachable in the namespace can
  write configuration; a real deployment would need authentication and a
  NetworkPolicy.
