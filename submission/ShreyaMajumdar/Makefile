# Single entrypoint for the local environment. `make up` takes a clean machine
# from nothing to a deployed, smoke-tested service; `make down` removes it.
SHELL := /bin/bash

CLUSTER   ?= config-service
NAMESPACE ?= config-service
IMAGE     ?= config-service:latest
TF_DIR    := infra/terraform
KUBECTL   := kubectl --context kind-$(CLUSTER)

.DEFAULT_GOAL := help

.PHONY: help up down cluster build load provision migrate deploy smoke \
        status logs test lint verify destroy

help: ## Show available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

up: cluster load provision migrate deploy smoke ## Full local bring-up, end to end
	@echo
	@echo "config-service is deployed and verified."
	@echo "Reach it with: kubectl -n $(NAMESPACE) port-forward svc/config-service 8080:8080"

down: ## Delete the cluster and the local Terraform state that described it
	-kind delete cluster --name $(CLUSTER)
	-rm -rf $(TF_DIR)/.terraform $(TF_DIR)/terraform.tfstate \
	        $(TF_DIR)/terraform.tfstate.backup

cluster: ## Create the kind cluster if it does not already exist
	@if kind get clusters 2>/dev/null | grep -qx "$(CLUSTER)"; then \
	  echo "cluster $(CLUSTER) already exists"; \
	else \
	  kind create cluster --name "$(CLUSTER)" --config infra/kind-cluster.yaml; \
	fi

build: ## Build the application image
	docker build -t $(IMAGE) .

load: build ## Side-load the image into the kind cluster
	kind load docker-image $(IMAGE) --name $(CLUSTER)

provision: ## Terraform: namespace, PostgreSQL, and the application DB secret
	cd $(TF_DIR) && terraform init -input=false
	cd $(TF_DIR) && terraform apply -input=false -auto-approve \
	  -var 'kube_context=kind-$(CLUSTER)' \
	  -var 'namespace=$(NAMESPACE)'
	$(KUBECTL) -n $(NAMESPACE) rollout status statefulset/postgres --timeout=300s

migrate: ## Apply pending database migrations via a Kubernetes Job
	# The ConfigMap is built from db/ so the SQL has one source of truth in the
	# repository rather than being duplicated into a manifest.
	$(KUBECTL) -n $(NAMESPACE) create configmap config-service-migrations \
	  --from-file=db/migrations/ \
	  --from-file=migrate.sh=db/migrate.sh \
	  --dry-run=client -o yaml | $(KUBECTL) apply -f -
	# A completed Job's pod template is immutable, so replace rather than apply.
	-$(KUBECTL) -n $(NAMESPACE) delete job config-service-migrate --ignore-not-found
	$(KUBECTL) apply -f k8s/migration-job.yaml
	$(KUBECTL) -n $(NAMESPACE) wait --for=condition=complete \
	  job/config-service-migrate --timeout=300s
	$(KUBECTL) -n $(NAMESPACE) logs job/config-service-migrate

deploy: ## Apply the application manifests and wait for the rollout
	# Applied by name, not `-f k8s/`, so the migration Job is not re-applied
	# here; `make migrate` owns its lifecycle.
	$(KUBECTL) apply -f k8s/configmap.yaml -f k8s/service.yaml -f k8s/deployment.yaml
	$(KUBECTL) -n $(NAMESPACE) rollout status deployment/config-service --timeout=180s

smoke: ## End-to-end checks against the deployed service
	CLUSTER=$(CLUSTER) NAMESPACE=$(NAMESPACE) ./scripts/smoke.sh

status: ## Show what is running in the namespace
	$(KUBECTL) -n $(NAMESPACE) get pods,svc,statefulset,job

logs: ## Tail application logs
	$(KUBECTL) -n $(NAMESPACE) logs -f deployment/config-service

test: ## Run unit tests with the race detector
	go test ./... -count=1 -race

lint: ## Formatting and static analysis
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)
	go vet ./...

verify: lint test ## Run every check that CI runs, locally
	cd $(TF_DIR) && terraform fmt -check -recursive
	yamllint .
	find k8s -name '*.yaml' | xargs -r kubeconform -strict -summary
	docker build -t config-service:verify .

destroy: ## Tear down Terraform-managed resources but keep the cluster
	cd $(TF_DIR) && terraform destroy -input=false -auto-approve \
	  -var 'kube_context=kind-$(CLUSTER)' \
	  -var 'namespace=$(NAMESPACE)'
