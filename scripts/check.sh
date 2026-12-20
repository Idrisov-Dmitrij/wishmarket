#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

for module in messaging orders_service payments_service api_gateway; do
  (
    cd "$module"
    export GOWORK=off
    go build ./...
    go vet ./...
    go test -race ./...
  )
done
docker compose config --quiet
