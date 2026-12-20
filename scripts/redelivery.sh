#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

broker=$(docker run --rm -d -p 127.0.0.1::5672 \
  -e RABBITMQ_DEFAULT_USER=test -e RABBITMQ_DEFAULT_PASS=test \
  rabbitmq:4.1-alpine)
trap 'docker stop "$broker" >/dev/null' EXIT
address=$(docker port "$broker" 5672/tcp)
export TEST_AMQP_URL="amqp://test:test@$address/"
go test -race -count=1 -v -run TestBrokerRedeliveryAfterCommit ./payments_service/internal/infrastructure/repository
