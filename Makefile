cluster:
    kind create cluster --name config-cluster

infra:
    cd infra/terraform && terraform init && terraform apply -auto-approve

deploy:
    kubectl apply -f k8s/

validate:
    curl http://localhost:8080/ping
