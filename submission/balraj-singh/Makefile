# Every command needed to go from a clean machine to a validated running system,
# and back. `make up` is the one-shot path a reviewer should use; the individual
# targets exist so that a single step can be repeated in isolation while
# debugging. `make verify` reproduces all six CI jobs through containers, so it
# needs nothing installed but Docker — no Go, Terraform, yamllint or kubeconform
# on the host.

CLUSTER ?= config-service
IMAGE   ?= config-service:latest
NS      ?= config-service
TF_DIR  ?= infra/terraform

GO_IMAGE         := golang:1.22
LINT_IMAGE       := golangci/golangci-lint:v1.59.1
TF_IMAGE         := hashicorp/terraform:1.8.5
YAMLLINT_IMAGE   := cytopia/yamllint:latest
KUBECONFORM_IMAGE := ghcr.io/yannh/kubeconform:latest-alpine

DOCKER_GO := docker run --rm -v "$(CURDIR):/app" -w /app

.PHONY: help cluster provision image load deploy smoke up status logs destroy \
        verify verify-go verify-terraform verify-yaml verify-image

help:
	@echo "make up        create cluster, provision infra, build, deploy, smoke test"
	@echo "make cluster   create the local Kind cluster"
	@echo "make provision terraform apply: namespace, secrets, PostgreSQL"
	@echo "make image     build the application container image"
	@echo "make load      load the image into the Kind cluster"
	@echo "make deploy    apply k8s/ and wait for the rollout"
	@echo "make smoke     end-to-end check against the deployed service"
	@echo "make status    pods, services and statefulsets in the namespace"
	@echo "make logs      tail application logs"
	@echo "make verify    run every CI gate locally through Docker"
	@echo "make destroy   delete the cluster and everything in it"

cluster:
	kind create cluster --name $(CLUSTER) --wait 120s

provision:
	terraform -chdir=$(TF_DIR) init -input=false
	terraform -chdir=$(TF_DIR) apply -auto-approve -input=false

image:
	docker build -t $(IMAGE) .

load:
	kind load docker-image $(IMAGE) --name $(CLUSTER)

deploy:
	kubectl apply -f k8s/
	kubectl -n $(NS) rollout status deploy/config-service --timeout=120s

smoke:
	bash scripts/smoke.sh

up: cluster provision image load deploy smoke

status:
	kubectl -n $(NS) get pods,svc,statefulset

logs:
	kubectl -n $(NS) logs deploy/config-service --tail=100

destroy:
	kind delete cluster --name $(CLUSTER)

verify: verify-go verify-terraform verify-yaml verify-image
	@echo "VERIFY OK"

verify-go:
	$(DOCKER_GO) $(GO_IMAGE) sh -c 'test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)'
	$(DOCKER_GO) $(GO_IMAGE) go vet ./...
	$(DOCKER_GO) $(GO_IMAGE) go test ./... -count=1 -race
	$(DOCKER_GO) $(LINT_IMAGE) golangci-lint run ./...

verify-terraform:
	docker run --rm -v "$(CURDIR)/$(TF_DIR):/tf" -w /tf $(TF_IMAGE) fmt -check -recursive
	docker run --rm -v "$(CURDIR)/$(TF_DIR):/tf" -w /tf $(TF_IMAGE) init -backend=false -input=false
	docker run --rm -v "$(CURDIR)/$(TF_DIR):/tf" -w /tf $(TF_IMAGE) validate

verify-yaml:
	docker run --rm -v "$(CURDIR)/../..:/data" -w /data $(YAMLLINT_IMAGE) submission/$(notdir $(CURDIR))/
	docker run --rm -v "$(CURDIR)/k8s:/k8s" $(KUBECONFORM_IMAGE) -strict -summary /k8s

verify-image:
	docker build -t config-service:verify .
