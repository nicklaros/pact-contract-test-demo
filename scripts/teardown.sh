#!/usr/bin/env bash
#
# Tear down the Pact Broker and any leftover stubs.
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

docker rm -f pact-demo-stub-product pact-demo-stub-inventory >/dev/null 2>&1 || true

if docker compose version >/dev/null 2>&1; then
  docker compose down -v
else
  docker-compose down -v
fi
echo "Pact Broker stopped and data volume removed."
