ARG GO_VERSION=1.27.1
FROM golang:${GO_VERSION}-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOWORK=off

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build -trimpath -ldflags="-s -w" -o /out/service ./cmd

FROM alpine:3.23

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /out/service /app/service

USER app

ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/app/service"]
