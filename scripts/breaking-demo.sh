#!/usr/bin/env bash
#
# Demonstrates a "Computer says no" from can-i-deploy by breaking a contract.
#
# Run AFTER ./scripts/broker-demo.sh, while the broker is still running.
#
#   1. Publish a modified fe -> gateway contract under a new consumer version
#      (the expected stock changes 101 -> 999).
#   2. Verify gateway_service against the broker -> fails (latest main-branch
#      pact is now broken).
#   3. can-i-deploy fe_service (new version) -> refuses.
#
# This leaves the broker with a broken main-branch pact; reset everything with
# ./scripts/teardown.sh (which drops the volume).
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BROKER_USER="${PACT_BROKER_USERNAME:-pact}"
BROKER_PASS="${PACT_BROKER_PASSWORD:-mysecret}"
CLI_IMAGE="pactfoundation/pact-cli:latest"
CLI_BROKER_URL="http://host.docker.internal:9292"

GOOD_VERSION="${GOOD_VERSION:-1.0.0}"
BAD_VERSION="${BAD_VERSION:-2.0.0-breaking}"
ENVIRONMENT="${ENVIRONMENT:-production}"

STUB_PRODUCT_PORT="${STUB_PRODUCT_PORT:-18082}"
STUB_INVENTORY_PORT="${STUB_INVENTORY_PORT:-18083}"
STUB_PRODUCT="pact-demo-stub-product"
STUB_INVENTORY="pact-demo-stub-inventory"

# Keep the temp file inside the repo so Docker Desktop (macOS) can mount it.
TMP_DIR="${REPO_ROOT}/.tmp-broken"
mkdir -p "${TMP_DIR}"
trap 'rm -rf "${TMP_DIR}"' EXIT

echo "==> Creating a modified fe->gateway contract (stock 101 -> 999)"
python3 - "${TMP_DIR}/fe_service-gateway_service.json" <<'PY'
import json, sys
src = json.load(open("fe/pacts/fe_service-gateway_service.json"))
for i in src["interactions"]:
    if i["response"].get("status") == 200:
        i["response"]["body"]["product"]["stock"] = 999
json.dump(src, open(sys.argv[1], "w"))
PY

echo "==> Publishing the broken contract as consumer version ${BAD_VERSION} (branch master)"
docker run --rm \
  -v "${REPO_ROOT}:/workspace" \
  -w /workspace \
  "${CLI_IMAGE}" \
  pact-broker publish /workspace/.tmp-broken \
    --consumer-app-version "${BAD_VERSION}" \
    --branch master \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"

echo "==> Starting stubs for the gateway verification"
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
sleep 2

echo "==> Verifying gateway_service against the broker (expected to FAIL)"
set +e
PACT_BROKER_URL=http://localhost:9292 \
PACT_BROKER_USERNAME="${BROKER_USER}" \
PACT_BROKER_PASSWORD="${BROKER_PASS}" \
PACT_PROVIDER_VERSION="${GOOD_VERSION}" \
BRANCH_NAME=master \
PRODUCT_SERVICE_URL="http://localhost:${STUB_PRODUCT_PORT}" \
INVENTORY_SERVICE_URL="http://localhost:${STUB_INVENTORY_PORT}" \
  go test -run '^TestPactProvider$' -count 1 ./gateway
VERIFY_EXIT=$?
set -e

if [ "$VERIFY_EXIT" -eq 0 ]; then
  echo "WARNING: gateway verification unexpectedly passed against the broken contract." >&2
fi

echo
echo "==> can-i-deploy fe_service ${BAD_VERSION} -> ${ENVIRONMENT} (expected to refuse)"
set +e
docker run --rm \
  "${CLI_IMAGE}" \
  pact-broker can-i-deploy \
    --pacticipant fe_service \
    --version "${BAD_VERSION}" \
    --to-environment "${ENVIRONMENT}" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"
CAN_I_DEPLOY_EXIT=$?
set -e

echo
echo "==> Stopping stubs"
docker rm -f "${STUB_PRODUCT}" "${STUB_INVENTORY}" >/dev/null 2>&1 || true

echo
echo "Results: gateway verify exit=${VERIFY_EXIT}, can-i-deploy exit=${CAN_I_DEPLOY_EXIT}"
echo "(can-i-deploy exit 1 == Computer says no, as expected)"
echo "Reset the broker state with: ./scripts/teardown.sh"
