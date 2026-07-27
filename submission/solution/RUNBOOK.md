# RUNBOOK — Run the Config Service locally (macOS & Windows)

This guide takes you from a clean machine to a working, validated deployment.
The container/cluster commands are identical on both OSes; only the
prerequisite install and the automation wrapper differ (`make` + `*.sh` on
macOS/Linux, `*.ps1` on Windows).

All commands are run from this folder:

```
submission/solution/
```

---

## 0. Prerequisites

You need: **Docker**, **kind**, **kubectl**, **Terraform**, and (for building
the app outside the container) **Go 1.22+**. `curl` is used by the smoke test
and ships with modern macOS and Windows 10/11.

### Automated check + install (recommended)

A helper script verifies each tool and installs anything missing, logging every
step to `scripts/req.log`.

```bash
# macOS / Linux
./scripts/req.sh                 # check and auto-install missing tools
./scripts/req.sh --check-only    # only report status, install nothing
```

```powershell
# Windows (PowerShell, run "as administrator" for Docker Desktop)
./scripts/req.ps1                 # check and auto-install missing tools
./scripts/req.ps1 -CheckOnly      # only report status, install nothing
```

On macOS it uses Homebrew (bootstrapping it if absent); on Linux it uses your
distro package manager plus official binaries; on Windows it uses winget (or
Chocolatey). After it finishes, **open a new terminal** so freshly-installed
tools are on `PATH`, and make sure **Docker Desktop is running** before
continuing. If you prefer to install manually, follow the OS sections below.

### macOS (Homebrew)

```bash
brew install go kind kubectl terraform
brew install --cask docker    # Docker Desktop; then launch it once
```

Verify:

```bash
docker version && kind version && kubectl version --client && terraform version && go version
```

### Windows (winget + Docker Desktop)

Install **Docker Desktop for Windows** from docker.com and launch it (enable
the WSL2 backend when prompted). Then, in **PowerShell**:

```powershell
winget install -e --id Kubernetes.kind
winget install -e --id Kubernetes.kubectl
winget install -e --id Hashicorp.Terraform
winget install -e --id GoLang.Go
```

Close and reopen PowerShell so `PATH` updates, then verify:

```powershell
docker version; kind version; kubectl version --client; terraform version; go version
```

> Docker Desktop must be **running** before any of the steps below.

---

## 1. One-command bring-up

### macOS / Linux

```bash
make up
```

### Windows (PowerShell)

```powershell
./scripts/deploy.ps1
```

Either command will (idempotently):

1. create a kind cluster named `config-service`,
2. build the `config-service:local` image,
3. load the image into the cluster,
4. `terraform apply` the namespace + PostgreSQL + DB Secret,
5. `kubectl apply` the ConfigMap + Deployment (+ migrate init container) +
   Service,
6. wait for PostgreSQL and the app rollout to become ready.

Expect it to take ~1–3 minutes the first time (image pulls). It is safe to
re-run.

---

## 2. Validate end-to-end

### macOS / Linux

```bash
make smoke
```

### Windows (PowerShell)

```powershell
./scripts/smoke.ps1
```

This port-forwards the Service and drives every endpoint, including a
create → update → read round-trip. A successful run ends with
`Smoke test passed.`

### Manual check (either OS)

In one terminal:

```bash
kubectl -n config-service port-forward svc/config-service 8080:8080
```

In another:

```bash
curl http://localhost:8080/ping                      # -> pong
curl http://localhost:8080/ready                     # -> ready
curl -X POST http://localhost:8080/configs \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'
curl http://localhost:8080/configs/cfg_1             # -> the stored JSON
curl -i http://localhost:8080/configs/nope           # -> HTTP/1.1 404
curl http://localhost:8080/metrics | head            # -> Prometheus metrics
```

(On Windows PowerShell, prefer `Invoke-RestMethod` or run these in Git Bash /
WSL. `curl.exe` also works in `cmd.exe`.)

---

## 3. Inspect / operate

```bash
# macOS/Linux via Makefile:
make status      # pods, services, statefulset, deployment
make logs        # tail structured app logs

# Any OS via kubectl:
kubectl -n config-service get pods,svc,statefulset,deploy
kubectl -n config-service logs -l app.kubernetes.io/name=config-service -f
kubectl -n config-service describe pod -l app.kubernetes.io/name=config-service
```

Verify persistence survives a restart:

```bash
kubectl -n config-service delete pod -l app.kubernetes.io/name=config-service
# re-run the GET — cfg_1 is still there because it lives in PostgreSQL.
```

---

## 4. Run tests and static checks (optional, needs Go)

```bash
go test ./... -count=1 -race          # unit tests
gofmt -l .                            # should print nothing
go vet ./...
terraform -chdir=infra/terraform fmt -check
terraform -chdir=infra/terraform validate   # after: terraform ... init -backend=false

# Integration test against the running DB (optional):
kubectl -n config-service port-forward svc/postgres 5432:5432 &
DATABASE_URL="postgres://config:<pw>@localhost:5432/config?sslmode=disable" \
  go test -tags=integration ./internal/repository/...
# (<pw>: kubectl -n config-service get secret config-service-db -o jsonpath='{.data.POSTGRES_PASSWORD}' | base64 -d)
```

---

## 5. Tear down

### macOS / Linux

```bash
make down
```

### Windows (PowerShell)

```powershell
./scripts/teardown.ps1
```

This removes the app, destroys the Terraform resources, and deletes the kind
cluster.

---

## 6. Troubleshooting

| Symptom | Likely cause / fix |
|---------|--------------------|
| `Cannot connect to the Docker daemon` | Docker Desktop isn't running — start it and retry. |
| `ErrImageNeverPull` / `ImagePullBackOff` on the app pod | Image not loaded into kind. Re-run `make up` / `deploy.ps1` (step 3 loads it). Image is `config-service:local` with `imagePullPolicy: IfNotPresent`. |
| App pod stuck in `Init:` | The `migrate` init container is waiting for PostgreSQL. Check `kubectl -n config-service logs <pod> -c migrate` and `... get pods` for `postgres`. |
| App `Running` but `0/2 ready` | Readiness probe (`/ready`) failing because the DB isn't reachable. `kubectl -n config-service logs deploy/config-service` and check the `postgres` pod. |
| `terraform apply` context error | The kube context doesn't exist yet. Ensure the kind cluster is created (step 1); context is `kind-config-service`. |
| Port 8080 already in use | Change the forward: `LOCAL_PORT=18080 make smoke`, or forward to another local port. |
| PowerShell "running scripts is disabled" | `Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass` then re-run the `.ps1`. |
| `make` not found on Windows | Use the `scripts/*.ps1` equivalents (this runbook lists them); `make` is not required on Windows. |
