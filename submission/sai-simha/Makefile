CLUSTER_NAME ?= config-service
IMAGE_NAME   ?= config-service
IMAGE_TAG    ?= dev
NAMESPACE    ?= config-service
TF_DIR       ?= infra/terraform
KUBE_CONTEXT ?= kind-$(CLUSTER_NAME)
KUBECTL      ?= kubectl --context $(KUBE_CONTEXT)

.PHONY: all cluster build load deploy wait smoke clean go-test go-lint tf-validate tf-fmt

all: cluster build load deploy wait smoke

## --- Kind Cluster ---

cluster:
	@if kind get clusters 2>/dev/null | grep -q "^$(CLUSTER_NAME)$$"; then \
		echo "==> Kind cluster '$(CLUSTER_NAME)' already exists, skipping creation"; \
	else \
		echo "==> Creating Kind cluster..."; \
		kind create cluster --name $(CLUSTER_NAME) --wait 5m; \
	fi

## --- Build & Load ---

build:
	@echo "==> Building container image..."
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

load: build
	@echo "==> Loading image into Kind..."
	docker save $(IMAGE_NAME):$(IMAGE_TAG) | docker exec -i $(CLUSTER_NAME)-control-plane ctr --namespace k8s.io images import --all-platforms -

## --- Deploy (full Terraform: namespace, PostgreSQL Helm, app Helm) ---

deploy:
	@echo "==> Deploying all infrastructure and workloads via Terraform..."
	@if [ -z "$(DB_PASSWORD)" ]; then \
		read -sp "Enter DB password: " db_pw; echo; \
	else \
		db_pw="$(DB_PASSWORD)"; \
	fi; \
	cd $(TF_DIR) && terraform init -input=false && \
	terraform apply -auto-approve -var="db_password=$$db_pw"

## --- Wait & Verify ---

wait:
	@echo "==> Waiting for rollouts..."
	$(KUBECTL) -n $(NAMESPACE) rollout status statefulset/postgres-postgresql --timeout=120s
	$(KUBECTL) -n $(NAMESPACE) rollout status deployment/config-service --timeout=120s

smoke:
	@echo "==> Running smoke tests..."
	./scripts/smoke-test.sh

## --- Development ---

go-test:
	go test ./... -count=1 -race

go-lint:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:" && gofmt -l . && exit 1)
	go vet ./...

tf-validate:
	cd $(TF_DIR) && terraform fmt -check -recursive
	cd $(TF_DIR) && terraform init -backend=false -input=false
	cd $(TF_DIR) && terraform validate

tf-fmt:
	cd $(TF_DIR) && terraform fmt -recursive

## --- Cleanup ---

clean:
	@echo "==> Tearing down..."
	cd $(TF_DIR) && terraform destroy -auto-approve -var="db_password=cleanup" 2>/dev/null || true
	kind delete cluster --name $(CLUSTER_NAME) 2>/dev/null || true
