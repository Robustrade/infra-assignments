# Config Service — Design & Approach

Draft PR for the design-first step. This is the plan; the code lands over the following
commits. 

## What I'm building

A small Go service that stores config records, running on a local Kubernetes cluster with
Postgres behind it, provisioned with Terraform and driven by a single make command.

Three endpoints:

- `GET /ping` — returns `pong`, used for liveness
- `GET /configs/:id` — fetch one config by its string id, 404 if it doesn't exist
- `POST /configs` — upsert a config (create or update, keyed on id)

The app itself is the easy part. What's really being tested is whether the whole stack
comes up cleanly on a fresh machine and behaves sensibly when something breaks, so that's
where the effort goes: real IaC, real Postgres, migrations, and automation that runs end to
end rather than a container that happens to start.

## Architecture

kind for the cluster, single node. Postgres runs in-cluster via the Bitnami Helm chart
(StatefulSet + PVC). The Go app runs as a Deployment behind a ClusterIP service. Config
comes from a ConfigMap, the DB URL from a Secret. The schema is applied by a migration Job
before the app takes traffic.

```
make up
  ├─ kind create cluster
  ├─ docker build + kind load
  ├─ terraform apply     → namespace, Postgres (Helm), app Secret
  ├─ migration Job       → creates the configs table
  ├─ kubectl apply k8s/  → Deployment + Service + ConfigMap
  └─ make smoke          → port-forward, curl /ping + POST + GET

in-cluster:
  [ config-service Deployment ] --pgx--> [ Postgres StatefulSet ]
        env from ConfigMap + Secret
  [ ClusterIP Service ] → port-forward → localhost:8080
```

I'm splitting it so Terraform owns the environment (namespace, Postgres, the app secret)
and plain Kubernetes YAML owns the app. The brief allows this split and I prefer it — I can
redeploy the app with `kubectl` without re-running Terraform, and the stateful pieces stay
in one place.

For local access I'll use `kubectl port-forward` instead of an ingress. No point running an
ingress controller locally, and port-forward is easy to script for the smoke test. NodePort
is the fallback if I want a fixed host port.

## Application

I'll add a Postgres repository using pgx that implements the `Repository` interface that's
already defined. The in-memory one stays for unit tests.

Schema:

```sql
CREATE TABLE IF NOT EXISTS configs (
    id         TEXT PRIMARY KEY,
    host       TEXT        NOT NULL,
    port       INTEGER     NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name   TEXT        NOT NULL,
    log_level  TEXT        NOT NULL DEFAULT 'INFO'
                           CHECK (log_level IN ('DEBUG','INFO','WARN','ERROR')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

id is a string like `cfg_1`, so the key is TEXT. The primary key already covers the lookup
for `GET /configs/:id`, so there's no separate index. The port and log_level checks keep bad
data out at the DB level. Upsert is `INSERT ... ON CONFLICT (id) DO UPDATE`.

Migrations run with golang-migrate as a Job, so I don't have replicas racing to migrate on
restart. For a single local replica an init container would work too — I'm going with the
Job but it's a close call.

Health checks: I want liveness and readiness to mean different things rather than both
pointing at `/ping` like the skeleton does.

- `/ping` stays as liveness — is the process up.
- `/healthz/ready` checks the DB pool. If Postgres is unreachable it returns 503, so the pod
  drops out of the service instead of getting killed and restarted in a loop.

If the DB is down at startup the app still comes up; readiness just stays false and queries
back off until it's reachable. A database blip shouldn't crash-loop the app.

Logging is structured JSON via slog — startup lines (resolved config, DB host, migration
result) and one line per request. I'll add a `/metrics` endpoint for Prometheus if there's
time; it's a bonus, not core.

## Config and secrets

Non-secret config (APP_PORT, LOG_LEVEL) lives in a ConfigMap, pulled in with `envFrom`. The
DB URL lives in a Secret that Terraform fills from a generated password, so the `secret.yaml`
in the repo stays empty and nothing real gets committed (keeps gitleaks quiet).

For production I'd swap the in-cluster Postgres for a managed instance, pull secrets from
Vault or a cloud secret manager through External Secrets instead of a raw Secret, put TLS on
the DB connection, use a least-privilege role, and restrict access with a NetworkPolicy.

## Operational readiness

Mostly covered above. Liveness on `/ping`, DB-aware readiness on `/healthz/ready`. Rolling
updates with maxUnavailable 0. `imagePullPolicy: IfNotPresent`, since the image is loaded
into kind rather than pulled. Migrations are a separate Job so restarts don't re-run them.

Troubleshooting notes go in the README — get pods, describe, logs, rollout status, and the
port-forward + curl check.

## Reproducibility

One Makefile, and the README matches it exactly. Targets roughly:

- `make cluster` — create the kind cluster
- `make build` / `make load` — build the image, load it into kind
- `make provision` — terraform init + apply
- `make migrate` — run the migration Job
- `make deploy` — kubectl apply the app
- `make smoke` — port-forward and check the endpoints
- `make up` — all of the above, in order
- `make down` — tear the cluster down

The point is that `make up` takes a clean machine to a working, checked deployment with
nothing done by hand.

## Testing

The handler tests are already there (ping, upsert, get, 404, 400) and I'll keep them
hermetic on the in-memory repo. For the real DB path I'll validate against the running stack
with a smoke script (`scripts/smoke.sh`, wired to `make smoke`): ping returns pong, a POST
round-trips through a GET, and a missing id returns 404. Non-zero exit on any failure.

I'm not standing Postgres up inside `go test` — it keeps the unit tests fast, and the DB
gets exercised by the smoke test against the deployed service instead. If I add a
container-backed repo test I'll put it behind a build tag.

The repo's CI already runs gofmt/vet/golangci-lint, `go test -race`, terraform fmt +
validate, yamllint + kubeconform, docker build, and gosec/trivy/gitleaks, so I'll keep
everything green against those.

## Layout

```
submission/ShreyaMajumdar/
  cmd/main.go              entrypoint, wiring + graceful shutdown
  internal/handler/        HTTP layer (+ readiness endpoint)
  internal/service/        business logic
  internal/repository/     interface, in-memory impl, postgres impl (new)
  internal/domain/         shared types
  db/migrations/           0001_init.up.sql / .down.sql (new)
  infra/terraform/         namespace + Postgres (Helm) + app secret (expanded)
  k8s/                     namespace, configmap, secret (empty), deployment,
                           service, migration Job (new)
  scripts/smoke.sh         end-to-end check (new)
  Makefile                 automation entrypoint (new)
  Dockerfile               multi-stage distroless build
  README.md                setup / deploy / validate / troubleshoot
```

## Known gaps

- Single replica, no autoscaling — fine for local.
- No ingress/TLS locally; access is via port-forward.
- No auth, list, or delete on the API — out of scope for the brief.
- One init migration.
- Container-backed integration test is a follow-up if I run short on time.

## Plan

- [ ] Create `submission/<your-name>/`, keep the sound parts of the skeleton
- [ ] Postgres repository (pgx) behind the existing interface
- [ ] `db/migrations/0001_init.{up,down}.sql`
- [ ] DB-aware readiness endpoint + slog logging
- [ ] Expand Terraform: namespace + Postgres (Helm) + app secret (generated password)
- [ ] Migration Job + empty Secret in `k8s/`
- [ ] Makefile (`up`/`down` + sub-targets)
- [ ] `scripts/smoke.sh`
- [ ] Rewrite README to match the make workflow
- [ ] Run it on a fresh kind cluster; confirm CI checks pass
- [ ] Fill in the AI-usage section with what I actually changed
