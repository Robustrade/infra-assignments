CLUSTER_NAME := config-service
IMAGE := config-service:local
NAMESPACE := config-service

.PHONY: all cluster build apply migrate validate down logs status fmt lint test security

all: cluster build apply validate

## Create the local kind cluster if it doesn't already exist.
cluster:
	@if kind get clusters | grep -q "^$(CLUSTER_NAME)$$"; then \
		echo "kind cluster '$(CLUSTER_NAME)' already exists"; \
	else \
		kind create cluster --name $(CLUSTER_NAME) --config kind-config.yaml; \
	fi

## Build the app image and load it into the kind cluster.
build:
	docker build -t $(IMAGE) .
	kind load docker-image $(IMAGE) --name $(CLUSTER_NAME)

## Provision everything (namespace, Postgres, app) via Terraform + Helm.
apply:
	cd infra/terraform && terraform init -upgrade && terraform apply -auto-approve

## Run migrations in isolation against a port-forwarded DB (the app also
## applies migrations automatically on startup; this target is for
## inspecting/re-running migrations without starting the app).
migrate:
	./scripts/migrate.sh

## Smoke-test the deployed system end-to-end.
validate:
	./scripts/validate.sh

## Tear down the Terraform-managed resources and the kind cluster.
down:
	-cd infra/terraform && terraform destroy -auto-approve
	-kind delete cluster --name $(CLUSTER_NAME)

logs:
	kubectl -n $(NAMESPACE) logs -l app.kubernetes.io/name=config-service --tail=100 -f

status:
	kubectl -n $(NAMESPACE) get pods,svc,deploy

fmt:
	gofmt -l .
	cd infra/terraform && terraform fmt -recursive

lint:
	go vet ./...
	golangci-lint run

test:
	go test ./... -count=1 -race

security:
	gosec ./...
	trivy fs .
	gitleaks detect --no-banner --redact
