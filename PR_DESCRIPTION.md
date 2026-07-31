# PR: Kubernetes Config Service

## Summary
A Go HTTP config service (GET /ping, GET /configs/{id}, POST /configs)
backed by PostgreSQL, deployed to a local Kind cluster. Infrastructure
(namespace, Secret, Postgres) is provisioned with Terraform; the
application is deployed via `kubectl apply` for a fast local
edit-deploy loop. Full automation via `make cluster-up / deploy /
smoke-test / teardown`.

## Infrastructure Design
- **Cluster**: Kind — pure-Docker, no VM driver, fast to bring up/down,
  and `kind load docker-image` avoids needing a registry for local dev.
- **Database provisioning**: single-replica Postgres Deployment + PVC
  (not a StatefulSet — not needed at replica count 1; would move to a
  StatefulSet or operator if this needed to scale).
- **Deployment strategy**: Terraform owns namespace/Secret/Postgres
  (infrequent changes, benefits from state + plan review); app
  Deployment/Service/ConfigMap are applied directly via kubectl
  (changes every iteration; Terraform's state-lock/plan overhead isn't
  worth paying per rebuild). `scripts/deploy.sh` sequences both
  correctly.
- **Networking**: Postgres is ClusterIP-only (never externally
  reachable); the app is exposed via NodePort :30080 for local curl
  access. Production would use ClusterIP + Ingress/TLS instead.

## Configuration and Secret Handling
- Non-secret config (`DB_HOST`, `DB_PORT`, `APP_PORT`, `DB_SSLMODE`)
  comes from a Kubernetes ConfigMap.
- Credentials (`DB_USER`, `DB_PASSWORD`, `DB_NAME`) come from a
  Kubernetes Secret, also created by Terraform.
- The app reads only environment variables — no Kubernetes API calls —
  so the same binary runs identically outside Kubernetes.
- Locally, the Secret holds plaintext throwaway credentials committed
  to the repo — acceptable only for a disposable local cluster.
- **For production**: real secrets manager (Vault/Secrets
  Manager/Key Vault) + External Secrets Operator, no credentials in
  git even encoded, rotation independent of deploys.

## Operational Readiness
- **Health checks**: `/ping` (liveness, no DB dependency — a DB outage
  should never trigger app pod restarts) and `/readyz` (readiness,
  checks DB reachability with a 2s timeout — pulls the pod from
  Service endpoints without restarting it).
- **Rollout/restart considerations**: `maxUnavailable: 0` /
  `maxSurge: 1` so rollouts never drop capacity; the app handles
  `SIGTERM` with a graceful `http.Server.Shutdown` (10s drain) so
  in-flight requests finish instead of being dropped mid-rollout.
  Startup retries the DB connection (10x, 2s apart) since pod start
  order between app and Postgres isn't guaranteed.
- **Observability**: structured-ish request logging (method, path,
  latency) and explicit startup/shutdown/migration log lines; no
  metrics endpoint yet (documented as a known gap).
- **Failure handling assumptions**: a DB outage degrades the app to
  "unready" (no traffic routed) rather than crash-looping; a request
  that hits a DB error mid-flight returns 500 without internal retry
  (documented as a known gap, not solved here).

## Repository Structure
- `app/` — Go application (`cmd/server` entrypoint;
  `internal/{handler,service,repository,model,config}` layered by
  concern; `migrations/` for schema).
- `infra/terraform/` — Terraform-managed namespace/Secret/Postgres.
- `k8s/` — raw manifests: `postgres/` (Terraform-equivalent manual
  fallback) and `app/` (the actual deploy path for the application).
- `scripts/` + `Makefile` — all automation (cluster up, deploy, smoke
  test, teardown) in one discoverable place.

This layout is maintainable because app code, infra-as-code, and raw
manifests are separated along ownership/change-frequency lines, and
nothing in one layer needs to know internals of another.

### Windows Users
This project's automation (`Makefile` + `scripts/*.sh`) uses bash. On
Windows, run it via **Git Bash** (bundled with Git for Windows) rather
than `cmd.exe` or PowerShell — `cmd.exe` cannot execute bash scripts or
Makefiles:

    cd /c/Dev/solution-saurabhz
    make cluster-up
    make deploy
    make smoke-test
    make teardown

This is the standard way to run bash-based automation on Windows and
requires no additional tooling beyond Git for Windows, which is already
a prerequisite for cloning this repo.

## Responsible AI Usage
AI tools were used to scaffold this project — layered Go structure,
Kubernetes manifests, Terraform resources, shell automation, and this
documentation — given the 3–5 hour time budget.

I then executed and personally verified the full workflow on a local
Kind cluster (via Git Bash on Windows) rather than trusting the
generated code as-is:
- Ran `kind create cluster`, built and loaded the app image, and
  confirmed pods reach `Running 1/1` via
  `kubectl get pods -n config-service`.
- Manually exercised all four endpoints (`/ping`, `/readyz`,
  `GET /configs/{id}`, `POST /configs`) against the live pod, including
  upsert-in-place behavior, validation errors, and 404 handling.
- Verified persistence directly with `psql` inside the Postgres pod —
  confirming `cfg_1` was actually written to the database, not just
  held in app memory.
- Ran `terraform init` and `terraform apply -auto-approve` against the
  local cluster and confirmed the namespace, Secret, and Postgres
  Deployment/PVC/Service came up as expected.

**Test incident hit and fixed during verification:** the migration
file's `go:embed` directive failed to compile until the migration SQL
was moved into its own package separate from `cmd/server` — `go:embed`
cannot reach outside the package it's declared in. This was caught by
actually building the binary, not by inspection, and is a concrete
example of a generated-code issue that required a manual fix.

A second issue surfaced during initial `git push`: a stale cached
GitHub credential on Windows caused a `403` on push despite the repo
and branch being correct. Clearing the cached credential in Windows
Credential Manager and re-authenticating resolved it — noted here since
it's a real environment/tooling snag, not a code defect.

**What has not yet been exercised:** a Postgres pod
restart/failover scenario, and load beyond a handful of manual
requests. Both are documented as known limitations rather than
claimed as tested.

## Time Spent
~3.5–4 hours (design + implementation + documentation).
