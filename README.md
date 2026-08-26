This project implements a Configuration Service in Golang, deployed on a local Kubernetes cluster with PostgreSQL as the backend. 

**It demonstrates**:
Infrastructure as Code (Terraform)
Kubernetes deployment design
Configuration and secret management
Database provisioning and schema automation
Deployment reproducibility
Observability and operational readiness

**Repository Structure**
/
├── cmd/config-service/        # Go entrypoint
├── internal/                  # Handlers, services, repository, models
├── db/init.sql                # Database schema
├── infra/terraform/           # Terraform IaC (namespace, secrets)
├── k8s/                       # Kubernetes manifests
├── Dockerfile                 # Multi-stage build for Go app
├── Makefile                   # Automation targets
└── README.md                  # Documentation

**Features
Endpoints**

GET /ping → health check, returns pong

POST /configs → upsert config record

GET /configs/:id → retrieve config by ID

**Database**

PostgreSQL with configs table

Primary key on id, sensible types, constraints

**Secrets**

Managed via Terraform (kubernetes_secret)

Injected into pods via envFrom / secretKeyRef

No plaintext secrets in YAML — optimized for security

**Infrastructure**

Local cluster (Kind/Minikube)

Terraform provisions namespace + secrets

Kubernetes manifests deploy Postgres + app

**Automation**

Makefile targets for cluster, infra, deploy, validate

**Observability**

/ping endpoint for liveness/readiness

Structured logs on startup and requests

Clear troubleshooting guidance

**Secrets Optimization**
Secrets are not hardcoded in manifests.

Terraform creates db-secret with POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB.

Pods reference secrets via secretKeyRef.

**This ensures**:

**Reproducibility**: same secret values across redeploys

**Security**: no plaintext in Git

**Flexibility**: override with terraform apply -var="postgres_password=secure123"

Setup & Commands
1. Create local cluster
bash
kind create cluster --name config-cluster
(or use minikube start if preferred)

2. Provision infra with Terraform
bash
cd infra/terraform
terraform init
terraform apply -auto-approve
3. Build Docker image
bash
docker build -t config-service:latest .
4. Load image into cluster
Kind:

bash
kind load docker-image config-service:latest --name config-cluster
Minikube:

bash
minikube image load config-service:latest
5. Deploy Kubernetes manifests
bash
kubectl apply -f k8s/
6. Verify pods
bash
kubectl get pods -n config-service
7. Port-forward service
bash
kubectl port-forward -n config-service svc/config-service 8080:8080
8. Validate endpoints
bash
curl http://localhost:8080/ping
# → pong

curl -X POST http://localhost:8080/configs \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'

curl http://localhost:8080/configs/cfg_1
# → returns JSON record
🛠️ Operational Readiness
Health checks: /ping endpoint + readiness probe

Failure handling: app logs DB connection errors, returns HTTP 500

Rollout safety: imagePullPolicy: IfNotPresent avoids unnecessary pulls

Reproducibility: Makefile + Terraform ensure clean setup

Secrets: IaC‑driven, no manual YAML duplication

📊 Observability
Structured logs at startup and per request

/ping endpoint for liveness/readiness probes

Clear troubleshooting steps in README

Extensible for Prometheus metrics

🧪 Testing
Smoke tests: curl endpoints after deployment

Integration tests: verify DB upsert + retrieval

Infrastructure validation: kubectl get pods/services/secrets

✅ Summary
This solution demonstrates:

Clear separation of concerns (app, infra, DB, secrets)

IaC‑driven reproducibility

Secure secret management

Production‑style operational thinking

Explicit validation workflow
