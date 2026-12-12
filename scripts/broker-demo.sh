#!/usr/bin/env bash
#
# End-to-end Pact Broker + can-i-deploy demo (open-source broker, SQLite).
#
# What it walks through:
#   1. Start the Pact Broker (docker compose).
#   2. Publish the consumer contracts (fe -> gateway, gateway -> product/inventory).
#   3. Verify the providers against the contracts fetched from the broker.
#      The gateway verification runs against product/inventory *stubs* so the
#      real downstream services are not needed.
#   4. Record the verified provider versions as deployed to production.
#   5. Run can-i-deploy for the top consumer to show "Computer says yes".
#
# Prereqs: docker, docker-compose, go (with pact-go libraries installed).
# Run from the repository root: ./scripts/broker-demo.sh
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BROKER_URL="${PACT_BROKER_URL:-http://localhost:9292}"
BROKER_USER="${PACT_BROKER_USERNAME:-pact}"
BROKER_PASS="${PACT_BROKER_PASSWORD:-mysecret}"
CLI_IMAGE="pactfoundation/pact-cli:latest"
# The CLI runs inside a container; this is how it reaches the host broker.
CLI_BROKER_URL="http://host.docker.internal:9292"

VERSION="${VERSION:-1.0.0}"
BRANCH="${BRANCH:-master}"
ENVIRONMENT="${ENVIRONMENT:-production}"

# Dedicated stub ports so this demo does not clash with the real services (or
# any other process) already bound to 8082/8083.
STUB_PRODUCT_PORT="${STUB_PRODUCT_PORT:-18082}"
STUB_INVENTORY_PORT="${STUB_INVENTORY_PORT:-18083}"

STUB_PRODUCT="pact-demo-stub-product"
STUB_INVENTORY="pact-demo-stub-inventory"

# Prefer the v2 plugin, fall back to the standalone v1 binary.
if docker compose version >/dev/null 2>&1; then
  COMPOSE=(docker compose)
else
  COMPOSE=(docker-compose)
fi

# Retry a command until it succeeds, up to `attempts` times.
retry() {
  local attempts="${1:-30}"
  local delay="${2:-2}"
  shift 2
  local n=0
  until "$@"; do
    n=$((n + 1))
    if [ "$n" -ge "$attempts" ]; then
      echo "ERROR: command failed after ${n} attempts: $*" >&2
      return 1
    fi
    echo "    retrying (${n}/${attempts}) after ${delay}s..." >&2
    sleep "$delay"
  done
}

# Run a one-shot pact-broker CLI command inside the pact-cli container.
pact_broker_cli() {
  docker run --rm \
    -v "${REPO_ROOT}:/workspace" \
    -w /workspace \
    "${CLI_IMAGE}" \
    pact-broker "$@"
}

wait_for_broker() {
  echo "==> Waiting for Pact Broker at ${BROKER_URL}"
  retry 60 2 curl -fsS -u "${BROKER_USER}:${BROKER_PASS}" \
    "${BROKER_URL}/diagnostic/status/heartbeat" >/dev/null
}

start_broker() {
  echo "==> Starting Pact Broker"
  "${COMPOSE[@]}" up -d pact-broker
  wait_for_broker
}

publish_pacts() {
  echo "==> Publishing consumer contracts (version=${VERSION}, branch=${BRANCH})"
  pact_broker_cli publish fe/pacts \
    --consumer-app-version "${VERSION}" \
    --branch "${BRANCH}" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"

  pact_broker_cli publish gateway/pacts \
    --consumer-app-version "${VERSION}" \
    --branch "${BRANCH}" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"
}

start_stubs() {
  echo "==> Starting product/inventory stubs on ports ${STUB_PRODUCT_PORT}/${STUB_INVENTORY_PORT}"
  docker rm -f "${STUB_PRODUCT}" "${STUB_INVENTORY}" >/dev/null 2>&1 || true

  docker run -d --rm --name "${STUB_PRODUCT}" \
    -v "${REPO_ROOT}:/workspace" \
    -p "${STUB_PRODUCT_PORT}:8082" \
    "${CLI_IMAGE}" \
    pact-stub-service --host 0.0.0.0 --port 8082 \
      /workspace/gateway/pacts/gateway_service-product_service.json >/dev/null

  docker run -d --rm --name "${STUB_INVENTORY}" \
    -v "${REPO_ROOT}:/workspace" \
    -p "${STUB_INVENTORY_PORT}:8083" \
    "${CLI_IMAGE}" \
    pact-stub-service --host 0.0.0.0 --port 8083 \
      /workspace/gateway/pacts/gateway_service-inventory_service.json >/dev/null

  # Wait until both ports accept connections.
  retry 30 1 sh -c "curl -s -o /dev/null http://localhost:${STUB_PRODUCT_PORT}/"
  retry 30 1 sh -c "curl -s -o /dev/null http://localhost:${STUB_INVENTORY_PORT}/"
}

verify_providers() {
  export PACT_BROKER_URL="${BROKER_URL}"
  export PACT_BROKER_USERNAME="${BROKER_USER}"
  export PACT_BROKER_PASSWORD="${BROKER_PASS}"
  export PACT_PROVIDER_VERSION="${VERSION}"
  export BRANCH_NAME="${BRANCH}"
  # The gateway provider points at the stubs, not the real services.
  export PRODUCT_SERVICE_URL="http://localhost:${STUB_PRODUCT_PORT}"
  export INVENTORY_SERVICE_URL="http://localhost:${STUB_INVENTORY_PORT}"

  echo "==> Verifying product_service (from broker)"
  go test -run '^TestPactProvider$' -count 1 ./product

  echo "==> Verifying inventory_service (from broker)"
  go test -run '^TestPactProvider$' -count 1 ./inventory

  echo "==> Verifying gateway_service (from broker, against stubs)"
  go test -run '^TestPactProvider$' -count 1 ./gateway
}

record_deployments() {
  echo "==> Recording deployments to '${ENVIRONMENT}'"
  for p in product_service inventory_service gateway_service; do
    pact_broker_cli record-deployment \
      --pacticipant "${p}" \
      --version "${VERSION}" \
      --environment "${ENVIRONMENT}" \
      --broker-base-url "${CLI_BROKER_URL}" \
      --broker-username "${BROKER_USER}" \
      --broker-password "${BROKER_PASS}"
  done
}

can_i_deploy() {
  echo "==> can-i-deploy fe_service ${VERSION} -> ${ENVIRONMENT}"
  pact_broker_cli can-i-deploy \
    --pacticipant fe_service \
    --version "${VERSION}" \
    --to-environment "${ENVIRONMENT}" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"
}

stop_stubs() {
  echo "==> Stopping stubs"
  docker rm -f "${STUB_PRODUCT}" "${STUB_INVENTORY}" >/dev/null 2>&1 || true
}

main() {
  start_broker
  publish_pacts
  start_stubs
  verify_providers
  record_deployments
  can_i_deploy
  stop_stubs
  echo
  echo "Done. Broker still running at ${BROKER_URL} (credentials ${BROKER_USER}/${BROKER_PASS})."
  echo "Stop it with: ./scripts/teardown.sh"
}

main "$@"
