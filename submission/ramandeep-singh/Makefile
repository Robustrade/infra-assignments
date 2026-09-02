# Kubernetes Config Service — Makefile
# Usage: make <target>
# Run `make help` for a list of all targets.

SHELL := /bin/bash
.DEFAULT_GOAL := help

# ── Configuration ─────────────────────────────────────────────────────────────
CLUSTER_NAME   ?= config-service
NAMESPACE      ?= config-service
RELEASE_NAME   ?= config-service
IMAGE_NAME     ?= config-service
IMAGE_TAG      ?= latest
CHART_PATH     ?= ./helm/config-service
TERRAFORM_DIR  ?= ./infra/terraform
APP_PORT       ?= 8080
NODE_PORT      ?= 30080
EXTRA_VALUES   ?=

export CLUSTER_NAME NAMESPACE RELEASE_NAME IMAGE_NAME IMAGE_TAG CHART_PATH EXTRA_VALUES TERRAFORM_DIR

# ── Colours ───────────────────────────────────────────────────────────────────
BOLD  := \033[1m
RESET := \033[0m
GREEN := \033[32m
CYAN  := \033[36m

.PHONY: help
help: ## Show this help message
	@echo ""
	@echo "$(BOLD)Kubernetes Config Service$(RESET)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ \
	      { printf "  $(CYAN)%-20s$(RESET) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""

# ── Cluster lifecycle ─────────────────────────────────────────────────────────
.PHONY: cluster-up
cluster-up: ## Create the Kind cluster
	@echo "$(GREEN)→ Creating Kind cluster '$(CLUSTER_NAME)'$(RESET)"
	@if kind get clusters 2>/dev/null | grep -q "^$(CLUSTER_NAME)$$"; then \
	  echo "  Cluster already exists — skipping."; \
	else \
	  kind create cluster --name $(CLUSTER_NAME) --config ./kind-config.yaml --wait 60s; \
	fi

.PHONY: cluster-down
cluster-down: ## Destroy the Kind cluster
	@echo "$(GREEN)→ Deleting Kind cluster '$(CLUSTER_NAME)'$(RESET)"
	kind delete cluster --name $(CLUSTER_NAME)

# ── Infrastructure ────────────────────────────────────────────────────────────
.PHONY: infra-apply
infra-apply: ## Terraform init + apply (namespace, RBAC)
	@echo "$(GREEN)→ Applying Terraform$(RESET)"
	cd $(TERRAFORM_DIR) && terraform init -input=false && terraform apply -input=false -auto-approve

.PHONY: infra-destroy
infra-destroy: ## Terraform destroy
	@echo "$(GREEN)→ Destroying Terraform-managed resources$(RESET)"
	cd $(TERRAFORM_DIR) && terraform destroy -input=false -auto-approve

# ── Docker image ──────────────────────────────────────────────────────────────
.PHONY: image-build
image-build: ## Build the Docker image
	@echo "$(GREEN)→ Building $(IMAGE_NAME):$(IMAGE_TAG)$(RESET)"
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

.PHONY: image-load
image-load: ## Load the Docker image into Kind
	@echo "$(GREEN)→ Loading image into Kind$(RESET)"
	kind load docker-image $(IMAGE_NAME):$(IMAGE_TAG) --name $(CLUSTER_NAME)

# ── Helm deploy ───────────────────────────────────────────────────────────────
.PHONY: deploy
deploy: image-build image-load ## Build image, load, and helm upgrade --install
	@echo "$(GREEN)→ Deploying via Helm$(RESET)"
	@./scripts/deploy.sh

.PHONY: undeploy
undeploy: ## Helm uninstall the release
	helm uninstall $(RELEASE_NAME) --namespace $(NAMESPACE) || true

# ── Testing ───────────────────────────────────────────────────────────────────
.PHONY: test
test: ## Run unit tests
	@echo "$(GREEN)→ Running unit tests$(RESET)"
	go test ./... -race -count=1 -v

.PHONY: test-short
test-short: ## Run unit tests (short mode, skip integration)
	go test ./... -race -count=1 -short

# ── Port-forwarding ───────────────────────────────────────────────────────────
.PHONY: port-forward
port-forward: ## Port-forward the service to localhost:8080
	@echo "$(GREEN)→ Port-forwarding $(NAMESPACE)/svc/$(RELEASE_NAME) → localhost:$(APP_PORT)$(RESET)"
	@echo "  (Ctrl-C to stop)"
	kubectl -n $(NAMESPACE) port-forward svc/$(RELEASE_NAME) $(APP_PORT):$(APP_PORT)

# ── Smoke tests ───────────────────────────────────────────────────────────────
.PHONY: smoke-test
smoke-test: ## Run smoke tests via NodePort (no port-forward needed)
	@echo "$(GREEN)→ Running smoke tests against http://localhost:$(NODE_PORT)$(RESET)"
	BASE_URL=http://localhost:$(NODE_PORT) ./scripts/smoke-test.sh

.PHONY: smoke-test-pf
smoke-test-pf: ## Run smoke tests via port-forward (requires make port-forward in another terminal)
	@echo "$(GREEN)→ Running smoke tests against http://localhost:$(APP_PORT)$(RESET)"
	BASE_URL=http://localhost:$(APP_PORT) ./scripts/smoke-test.sh

# ── Observability ─────────────────────────────────────────────────────────────
.PHONY: logs
logs: ## Tail logs from the app pods
	kubectl -n $(NAMESPACE) logs -l app.kubernetes.io/name=config-service -f --max-log-requests=5

.PHONY: status
status: ## Show pod and deployment status
	@echo "$(GREEN)→ Pods$(RESET)"
	kubectl -n $(NAMESPACE) get pods -o wide
	@echo ""
	@echo "$(GREEN)→ Deployments$(RESET)"
	kubectl -n $(NAMESPACE) get deployments
	@echo ""
	@echo "$(GREEN)→ StatefulSets$(RESET)"
	kubectl -n $(NAMESPACE) get statefulsets

# ── Full lifecycle ────────────────────────────────────────────────────────────
.PHONY: all
all: cluster-up infra-apply deploy ## Full bootstrap + deploy (single command)
	@echo ""
	@echo "$(BOLD)$(GREEN)✓ Config Service is running!$(RESET)"
	@echo ""
	@echo "  Access via NodePort: http://localhost:$(NODE_PORT)/ping"
	@echo "  Run: make smoke-test"

.PHONY: clean
clean: undeploy infra-destroy cluster-down ## Destroy everything
	@echo "$(GREEN)→ Cleanup complete$(RESET)"

# ── Observability & Monitoring ────────────────────────────────────────────────
.PHONY: monitoring-up
monitoring-up: ## Deploy Prometheus + Grafana monitoring stack
	@echo "$(GREEN)→ Deploying local monitoring stack (Prometheus + Grafana)$(RESET)"
	./scripts/monitoring.sh deploy

.PHONY: monitoring-down
monitoring-down: ## Destroy Prometheus + Grafana monitoring stack
	@echo "$(GREEN)→ Tearing down monitoring stack$(RESET)"
	./scripts/monitoring.sh destroy

# ── Go tooling ────────────────────────────────────────────────────────────────
.PHONY: tidy
tidy: ## Run go mod tidy
	go mod tidy

.PHONY: vet
vet: ## Run go vet
	go vet ./...

.PHONY: lint
lint: ## Run golangci-lint (requires golangci-lint installed)
	golangci-lint run ./...

.PHONY: helm-lint
helm-lint: ## Lint the Helm chart
	helm lint $(CHART_PATH)

.PHONY: tf-validate
tf-validate: ## Validate Terraform configuration
	cd $(TERRAFORM_DIR) && terraform init -backend=false && terraform validate
