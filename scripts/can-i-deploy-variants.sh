#!/usr/bin/env bash
#
# Demonstrate the can-i-deploy CLI variants, against a running Pact Broker
# that has been populated by ./scripts/broker-demo.sh.
#
# Covers:
#   --main-branch          (the OSS "can I merge" approximation)
#   --latest / --latest TAG
#   --dry-run              (always exit 0)
#   --retry-while-unknown  (poll for in-flight verification results)
#   --ignore               (skip a pacticipant)
#   -o json                (machine-readable output)
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

BROKER_USER="${PACT_BROKER_USERNAME:-pact}"
BROKER_PASS="${PACT_BROKER_PASSWORD:-mysecret}"
CLI_IMAGE="pactfoundation/pact-cli:latest"
CLI_BROKER_URL="http://host.docker.internal:9292"

VERSION="${VERSION:-1.0.0}"
ENVIRONMENT="${ENVIRONMENT:-production}"

cid() {
  docker run --rm "${CLI_IMAGE}" pact-broker can-i-deploy \
    --broker-base-url "${CLI_BROKER_URL}" \
    --broker-username "${BROKER_USER}" \
    --broker-password "${BROKER_PASS}" \
    "$@"
}

echo "==> 1. --main-branch (is fe_service's latest main-branch version compatible with gateway_service's main branch?)"
cid --pacticipant fe_service --main-branch \
    --pacticipant gateway_service --main-branch

echo
echo "==> 2. --latest (check the latest fe_service version against the production environment)"
cid --pacticipant fe_service --latest --to-environment "${ENVIRONMENT}"

echo
echo "==> 3. --dry-run (always exits 0, even if it would otherwise refuse)"
cid --pacticipant fe_service --version "does-not-exist" --to-environment "${ENVIRONMENT}" --dry-run
echo "(exit code above is 0 regardless of the answer)"

echo
echo "==> 4. --retry-while-unknown (poll up to 2 times for verification results)"
cid --pacticipant fe_service --version "${VERSION}" --to-environment "${ENVIRONMENT}" --retry-while-unknown 2 --retry-interval 1

echo
echo "==> 5. --ignore (ignore a pacticipant, e.g. gateway_service)"
cid --pacticipant fe_service --version "${VERSION}" --to-environment "${ENVIRONMENT}" --ignore gateway_service

echo
echo "==> 6. -o json (machine-readable output)"
cid --pacticipant fe_service --version "${VERSION}" --to-environment "${ENVIRONMENT}" -o json | python3 -m json.tool

echo
echo "Done."
