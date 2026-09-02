#!/usr/bin/env bash
# monitoring.sh — Deploy or destroy local Prometheus + Grafana stack (Linux/macOS).
set -euo pipefail

ACTION="${1:-deploy}"
NAMESPACE="${NAMESPACE:-config-service}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MONITORING_DIR="${SCRIPT_DIR}/../monitoring"

log() {
  echo -e "\033[0;36m[monitoring]\033[0m $*"
}

case "${ACTION}" in
  deploy)
    log "Deploying Prometheus to namespace '${NAMESPACE}'..."
    kubectl apply -f "${MONITORING_DIR}/prometheus.yaml" -n "${NAMESPACE}"

    log "Creating Grafana dashboard ConfigMap..."
    kubectl create configmap grafana-dashboard-config-service \
      --from-file="config-service.json=${MONITORING_DIR}/dashboard.json" \
      -n "${NAMESPACE}" \
      --dry-run=client -o yaml | kubectl apply -f -

    log "Deploying Grafana to namespace '${NAMESPACE}'..."
    kubectl apply -f "${MONITORING_DIR}/grafana.yaml" -n "${NAMESPACE}"

    log "Waiting for Prometheus and Grafana pods to be ready..."
    kubectl rollout status deployment/prometheus -n "${NAMESPACE}" --timeout=300s
    kubectl rollout status deployment/grafana -n "${NAMESPACE}" --timeout=300s

    echo ""
    echo "================================================================"
    echo " Monitoring Stack Deployed Successfully!"
    echo "================================================================"
    echo " Prometheus : http://localhost:30090 (or port-forward 9090)"
    echo " Grafana    : http://localhost:30300 (or port-forward 3000)"
    echo " Pre-loaded : 'Kubernetes Config Service Overview' Dashboard"
    echo " Login      : Anonymous Admin (or user: admin / pass: admin)"
    echo "================================================================"
    ;;

  destroy)
    log "Removing Grafana and Prometheus from namespace '${NAMESPACE}'..."
    kubectl delete -f "${MONITORING_DIR}/grafana.yaml" -n "${NAMESPACE}" --ignore-not-found
    kubectl delete configmap grafana-dashboard-config-service -n "${NAMESPACE}" --ignore-not-found
    kubectl delete -f "${MONITORING_DIR}/prometheus.yaml" -n "${NAMESPACE}" --ignore-not-found
    log "Monitoring stack removed."
    ;;

  status)
    log "Checking monitoring pods in namespace '${NAMESPACE}'..."
    kubectl get pods -n "${NAMESPACE}" -l "app.kubernetes.io/part-of=monitoring"
    kubectl get svc -n "${NAMESPACE}" -l "app.kubernetes.io/part-of=monitoring"
    ;;

  port-forward)
    log "Starting port-forward for Grafana (3000) and Prometheus (9090)..."
    kubectl -n "${NAMESPACE}" port-forward svc/grafana 3000:3000 &
    kubectl -n "${NAMESPACE}" port-forward svc/prometheus 9090:9090 &
    echo "Background port-forwards started."
    ;;

  *)
    echo "Usage: $0 [deploy|destroy|status|port-forward]"
    exit 1
    ;;
esac
