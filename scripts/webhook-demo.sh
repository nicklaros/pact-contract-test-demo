#!/usr/bin/env bash
#
# Demonstrate Pact Broker webhooks: configure a webhook that fires when a pact
# is published, then trigger it and observe the delivery to a local receiver.
#
# Run AFTER ./scripts/broker-demo.sh, while the broker is still running (and
# the docker-compose broker has the webhook whitelist settings from
# docker-compose.yml).
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BROKER_USER="${PACT_BROKER_USERNAME:-pact}"
BROKER_PASS="${PACT_BROKER_PASSWORD:-mysecret}"
CLI_IMAGE="pactfoundation/pact-cli:latest"
CLI_BROKER_URL="http://host.docker.internal:9292"

RECEIVER_PORT="${WEBHOOK_RECEIVER_PORT:-4000}"
# The broker (inside its container) reaches the host receiver via this host.
RECEIVER_URL="http://host.docker.internal:${RECEIVER_PORT}"

VERSION="${VERSION:-1.0.0}"

# Start the local webhook receiver (in the background) and clean up on exit.
echo "==> Starting webhook receiver on :${RECEIVER_PORT}"
WEBHOOK_LOG="${REPO_ROOT}/logs/webhook.log"
mkdir -p "${REPO_ROOT}/logs"
export WEBHOOK_LOG

# Build once so `kill $!` targets the actual server, not a `go run` wrapper.
go build -o /tmp/pact-webhook-receiver ./webhook-receiver
/tmp/pact-webhook-receiver >/tmp/webhook-receiver.out 2>&1 &
RECEIVER_PID=$!
trap 'kill ${RECEIVER_PID} 2>/dev/null || true' EXIT

# Wait for the receiver to come up.
for i in $(seq 1 30); do
  if curl -fsS -o /dev/null "http://localhost:${RECEIVER_PORT}/"; then
    break
  fi
  sleep 1
done

echo "==> Creating a webhook (fire on contract_published for fe_service)"
WEBHOOK_UUID="11111111-2222-3333-4444-555555555555"
docker run --rm \
  "${CLI_IMAGE}" \
  pact-broker create-or-update-webhook "${RECEIVER_URL}" \
    --uuid "${WEBHOOK_UUID}" \
    --request POST \
    --consumer fe_service \
    --contract-published \
    --description "demo webhook: contract published" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"

echo "==> Testing the webhook (test-webhook)"
docker run --rm \
  "${CLI_IMAGE}" \
  pact-broker test-webhook --uuid "${WEBHOOK_UUID}" \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"

echo
echo "==> Triggering the webhook by publishing a pact for fe_service (version ${VERSION})"
docker run --rm \
  -v "${REPO_ROOT}:/workspace" \
  -w /workspace \
  "${CLI_IMAGE}" \
  pact-broker publish fe/pacts \
    --consumer-app-version "${VERSION}" \
    --branch master \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}"

sleep 2

echo
echo "==> Webhook deliveries received by the local receiver:"
cat "${REPO_ROOT}/logs/webhook.log" 2>/dev/null || echo "(no deliveries logged)"

echo
echo "Done. Receiver log: ${REPO_ROOT}/logs/webhook.log"
