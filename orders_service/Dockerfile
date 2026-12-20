ARG GO_VERSION=1.27.1
FROM golang:${GO_VERSION}-alpine AS builder

WORKDIR /src/orders_service

ENV CGO_ENABLED=0
ENV GOWORK=off

COPY messaging/ ../messaging/
COPY orders_service/go.mod orders_service/go.sum ./
RUN go mod download

COPY orders_service/ ./

RUN go build -trimpath -ldflags="-s -w" -o /out/service ./cmd

FROM alpine:3.23

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app \
    && mkdir -p /app/data \
    && chown -R app:app /app

COPY --from=builder /out/service /app/service

USER app

ENV PORT=8081
ENV DATA_DIR=/app/data

EXPOSE 8081

ENTRYPOINT ["/app/service"]
