CLUSTER_NAME ?= config-service
IMAGE_NAME   ?= config-service
IMAGE_TAG    ?= latest
NAMESPACE    ?= config-service

.PHONY: all cluster infra build load deploy wait test smoke clean go-test go-lint tf-validate

all: cluster infra build load deploy-workloads wait smoke

## --- Local Cluster ---

cluster:
	@echo "==> Creating kind cluster..."
	kind create cluster --name $(CLUSTER_NAME) --wait 60s

## --- Infrastructure (Terraform) ---

infra:
	@echo "==> Provisioning infrastructure..."
	cd infra/terraform && terraform init -input=false && terraform apply -auto-approve

## --- Build & Load ---

build:
	@echo "==> Building container image..."
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .

load: build
	@echo "==> Loading image into kind..."
	kind load docker-image $(IMAGE_NAME):$(IMAGE_TAG) --name $(CLUSTER_NAME)

## --- Deploy ---

deploy: infra load deploy-workloads wait

deploy-workloads:
	@echo "==> Deploying workloads..."
	kubectl apply -f k8s/postgres.yaml
	kubectl -n $(NAMESPACE) rollout status statefulset/postgres --timeout=120s
	kubectl apply -f k8s/deployment.yaml
	kubectl apply -f k8s/service.yaml

deploy-manifests:
	@echo "==> Deploying all manifests (without Terraform)..."
	kubectl apply -f k8s/

## --- Wait & Verify ---

wait:
	@echo "==> Waiting for rollouts..."
	kubectl -n $(NAMESPACE) rollout status statefulset/postgres --timeout=120s
	kubectl -n $(NAMESPACE) rollout status deployment/config-service --timeout=120s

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
	cd infra/terraform && terraform fmt -check -recursive
	cd infra/terraform && terraform init -backend=false -input=false
	cd infra/terraform && terraform validate

## --- Cleanup ---

clean:
	@echo "==> Tearing down..."
	kind delete cluster --name $(CLUSTER_NAME) 2>/dev/null || true
