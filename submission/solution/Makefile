# Config Service — local automation (macOS / Linux).
# Windows users: use the equivalent PowerShell scripts in scripts/*.ps1
# (see RUNBOOK.md). Every target here is a thin wrapper over scripts/*.sh so
# both platforms run identical logic.

CLUSTER ?= config-service
IMAGE   ?= config-service:local
NS      ?= config-service

export CLUSTER IMAGE NS

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "} {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: test
test: ## Run unit tests with the race detector
	go test ./... -count=1 -race

.PHONY: fmt
fmt: ## Format Go and Terraform
	gofmt -w .
	terraform -chdir=infra/terraform fmt

.PHONY: up
up: ## One command: cluster + image + Postgres (TF) + app (kubectl)
	./scripts/deploy.sh

.PHONY: smoke
smoke: ## Port-forward and exercise the API end-to-end
	./scripts/smoke.sh

.PHONY: logs
logs: ## Tail application logs
	kubectl -n $(NS) logs -l app.kubernetes.io/name=config-service -f --tail=100

.PHONY: status
status: ## Show pods, services, and rollout status
	kubectl -n $(NS) get pods,svc,statefulset,deploy

.PHONY: down
down: ## Tear everything down (app, Terraform, kind cluster)
	./scripts/teardown.sh
