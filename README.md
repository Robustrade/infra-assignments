# Config Service

A cloud-native Configuration Service built using Go, PostgreSQL, Docker, Kubernetes, Helm, and GitHub Actions.

## Tech Stack

- Go (Golang)
- PostgreSQL
- Docker
- Kubernetes (Minikube)
- Helm
- GitHub Actions (CI)

---

## Project Structure

```
.
├── cmd/
├── internal/
├── k8s/
│   └── config-app/
│       ├── Chart.yaml
│       ├── values.yaml
│       └── templates/
├── Dockerfile
├── go.mod
└── README.md
```

---

## Features

- REST APIs to manage configuration
- PostgreSQL backend
- Dockerized application
- Kubernetes deployment using Helm
- Liveness and Readiness probes
- Health endpoints
- GitHub Actions CI pipeline
- Helm chart for deployment
- Monitoring-ready with Prometheus and Grafana

---

## Prerequisites

Install the following:

- Docker Desktop
- Minikube
- kubectl
- Helm
- Go 1.24+

---

# Running the Project

## 1. Start Minikube

```bash
minikube start
```

Verify:

```bash
kubectl get nodes
```

---

## 2. Deploy PostgreSQL

```bash
helm upgrade --install postgres ./k8s/postgres -n config-app --create-namespace
```

Wait until PostgreSQL is running:

```bash
kubectl get pods -n config-app
```

---

## 3. Deploy Config Service

```bash
helm upgrade --install config-app ./k8s/config-app -n config-app
```

Verify:

```bash
kubectl get all -n config-app
```

---

## 4. Port Forward

```bash
kubectl port-forward svc/config-app-service 8080:8080 -n config-app
```

---

## API Endpoints

### Health Check

```
GET /health/live
```

```
GET /health/ready
```

### Ping

```
GET /ping
```

Response

```
pong
```

### Create Configuration

```
POST /configs
```

Example

```json
{
  "id": "app1",
  "name": "Config Service",
  "value": "v1"
}
```

### Get Configuration

```
GET /configs/{id}
```

---

## Health Verification

```
curl http://localhost:8080/health/live
```

```
curl http://localhost:8080/health/ready
```

```
curl http://localhost:8080/ping
```

---

## CI Pipeline

GitHub Actions performs:

- Go Build
- Unit Tests
- Docker Image Build
- Trivy Security Scan
- Docker Push
- Helm Lint

---

## Future Improvements

- Infrastructure provisioning using Terraform
- Automatic deployment using Terraform + Helm
- ArgoCD GitOps deployment
- Horizontal Pod Autoscaler
- Production-grade monitoring and alerting

---

## Author

**Pavithran Chandrasekaran**
