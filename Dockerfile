# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN sed -i '/replace github.com\/stfprod17\/production-service-contracts/d' go.mod && go mod download
COPY . .
RUN sed -i '/replace github.com\/stfprod17\/production-service-contracts/d' go.mod \
    && go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/production-service ./cmd/app

FROM alpine:3.22
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /out/production-service ./production-service
COPY configs/config.docker.yaml ./configs/config.docker.yaml
COPY web ./web
COPY docs ./docs
USER appuser
EXPOSE 10000 50051
ENTRYPOINT ["/app/production-service", "-config", "configs/config.docker.yaml"]
