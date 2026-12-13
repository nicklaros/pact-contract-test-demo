#!/usr/bin/env bash
#
# Demonstrate the Pact Broker release lifecycle commands:
#   - record-release          (a released artifact; multiple versions coexist)
#   - record-support-ended    (a released version is no longer supported)
#   - record-undeployment     (an instance is permanently removed)
#
# Run AFTER ./scripts/broker-demo.sh, while the broker is still running.
# This uses a fictional `mobile_app` consumer to model a released client
# (releases coexist), and undeploys `inventory_service` to show how the
# `deployedOrReleased` view changes.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BROKER_USER="${PACT_BROKER_USERNAME:-pact}"
BROKER_PASS="${PACT_BROKER_PASSWORD:-mysecret}"
CLI_IMAGE="pactfoundation/pact-cli:latest"
CLI_BROKER_URL="http://host.docker.internal:9292"

ENVIRONMENT="${ENVIRONMENT:-production}"

cli() {
  docker run --rm "${CLI_IMAGE}" pact-broker "$@" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"
}

echo "==> 0. create mobile_app + inventory_service versions (a release/undeployment requires an existing version)"
cli create-or-update-version --pacticipant mobile_app --version 1.0.0
cli create-or-update-version --pacticipant mobile_app --version 1.1.0
# inventory_service must first be deployed; create the version then deploy it
# so record-undeployment below has a deployed instance to remove.
cli create-or-update-version --pacticipant inventory_service --version "${VERSION:-1.0.0}"
cli record-deployment --pacticipant inventory_service --version "${VERSION:-1.0.0}" --environment "${ENVIRONMENT}"

echo "==> 1. record-release: release two versions of a mobile client (they coexist)"
cli record-release --pacticipant mobile_app --version 1.0.0 --environment "${ENVIRONMENT}"
cli record-release --pacticipant mobile_app --version 1.1.0 --environment "${ENVIRONMENT}"

echo
echo "==> 2. can-i-deploy shows mobile_app as an integrated app (if it has a pact)"
# No pact exists for mobile_app yet, so this is informational; the broker
# still records the releases above.

echo
echo "==> 3. record-support-ended: end support for mobile_app 1.0.0"
cli record-support-ended --pacticipant mobile_app --version 1.0.0 --environment "${ENVIRONMENT}"

echo
echo "==> 4. record-undeployment: permanently remove inventory_service from ${ENVIRONMENT}"
cli record-undeployment --pacticipant inventory_service --environment "${ENVIRONMENT}"

echo
echo "==> 5. can-i-deploy reflects inventory_service's removal (requires broker-demo.sh first)"
# fe_service only exists if broker-demo.sh populated the broker. If it's
# absent, skip the matrix check rather than fail the whole demo.
if curl -fsS -u "${BROKER_USER}:${BROKER_PASS}" \
  "http://localhost:9292/pacticipants/fe_service" >/dev/null 2>&1; then
  set +e
  cli can-i-deploy \
    --pacticipant fe_service \
    --version "${VERSION:-1.0.0}" \
    --to-environment "${ENVIRONMENT}"
  CAN_I_DEPLOY_EXIT=$?
  set -e
else
  echo "(fe_service not present — run ./scripts/broker-demo.sh first to see can-i-deploy here)"
  CAN_I_DEPLOY_EXIT=0
fi

echo
echo "Done (can-i-deploy exit=${CAN_I_DEPLOY_EXIT})."
echo "The broker UI (http://localhost:9292) now shows the release lifecycle state."
