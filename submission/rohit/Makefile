# Makefile — k8s-config-service
#
# All commands are designed to be idempotent and safe to re-run.
#
# Prerequisites: docker, minikube (or kind), kubectl, terraform, go, curl

CLUSTER_TYPE ?= minikube
BASE_URL      ?= http://localhost:8080
NAMESPACE     = config-service

.PHONY: help bootstrap deploy test smoke-test port-forward logs teardown lint build

## help: print this message
help:
	@grep -E '^## ' Makefile | sed 's/## //'

## bootstrap: start local cluster and provision infrastructure
bootstrap:
	chmod +x scripts/bootstrap.sh
	./scripts/bootstrap.sh

## build: build Docker image only
build:
	docker build -t config-service:local .

## deploy: build image and deploy to local cluster
deploy:
	chmod +x scripts/deploy.sh
	./scripts/deploy.sh $(CLUSTER_TYPE)

## smoke-test: run smoke tests against the deployed service
smoke-test:
	chmod +x scripts/smoke-test.sh
	BASE_URL=$(BASE_URL) ./scripts/smoke-test.sh

## port-forward: forward the service to localhost:8080
port-forward:
	kubectl port-forward svc/config-service 8080:80 -n $(NAMESPACE)

## logs: stream app logs
logs:
	kubectl logs -l app=config-service -n $(NAMESPACE) --follow

## test: run Go unit tests
test:
	go test ./... -v -count=1

## lint: run golangci-lint
lint:
	golangci-lint run ./...

## teardown: delete all cluster resources
teardown:
	kubectl delete namespace $(NAMESPACE) --ignore-not-found

## tf-plan: show terraform plan without applying
tf-plan:
	cd terraform && terraform plan

## tf-apply: apply terraform changes
tf-apply:
	cd terraform && terraform apply -auto-approve
