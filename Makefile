.PHONY: all cluster-up deploy smoke-test teardown test fmt

## Full local workflow: cluster -> deploy -> validate
all: cluster-up deploy smoke-test

## Create the local kind cluster (idempotent)
cluster-up:
	./scripts/setup-cluster.sh

## Build image, provision infra via Terraform, apply app manifests, wait for rollout
deploy:
	./scripts/deploy.sh

## Run end-to-end validation against the running deployment
smoke-test:
	./scripts/smoke-test.sh

## Run Go unit tests
test:
	cd app && go test ./...

## Format Go code
fmt:
	cd app && gofmt -l -w .

## Tear down everything: app, infra, and the cluster itself
teardown:
	./scripts/teardown.sh
