# Ledger Config

> Backend service responsible for managing accounting configuration for the Ledger platform.

## Overview

Ledger Config is a Go HTTP service that centralizes the ledger rules (scripts) used by other Ledger services. Configurations are stored in DynamoDB and every mutation publishes an event to an SNS topic. The service is built with Echo and instrumented with OpenTelemetry (traces, metrics and logs).

## Architecture

```text
cmd/                                   composition root and graceful shutdown
config/                                env-backed configuration singleton
internal/
  core/ledger/domain/                  config/script entities and validation
  core/ledger/application/             business service
  core/ledger/ports/                   ConfigUseCase, ConfigRepository, ConfigEventPublisher, HealthChecker, mocks
  adapters/inbound/http/               error mapper, Echo router, handlers, DTOs, x-cid/x-tenant
  adapters/outbound/dynamodb/          ConfigTable repository and HealthChecker
  adapters/outbound/sns/               SNS publisher and HealthChecker
scripts/                               Dockerfile, Terraform reference, k8s manifests, arch-check
docs/                                  C4 diagrams and reverse-engineered specs
```

Request flow: `cmd/main.go` builds config, AWS clients, adapters, `application.Service` and the HTTP handler once; `internal/adapters/inbound/http/server` routes requests to `handler.CreateConfig` etc., which call the injected `ConfigUseCase` from `internal/core/ledger/ports`; the use case depends only on domain and ports. The DynamoDB and SNS adapters are created once at startup and closed on shutdown. `make arch-check` fails if `internal/core` imports adapters or infrastructure.

Configurations have three levels: `platform` (team-owned), `tenant` (requires `org_id`) and `program` (requires `org_id` and `program_id`). A `processing_code` and at least one script are always required; each script needs a `flow` (`regular`, `balances` or `migration`) and an `expression`. The `flow` matches the event `producer`, allowing the same `processing_code` to have different calculations per origin.

## HTTP API

The service listens on `APP_PORT` (default `5000`). `x-tenant` supplies the organization id and `x-cid` the correlation id (generated when missing); neither is sent in the request body.

| Method | Path | Description |
|---|---|---|
| `GET` | `/health/live` | Liveness probe |
| `GET` | `/health/ready` | Checks DynamoDB and SNS (500 ms timeout) |
| `POST` | `/v1/ledger/config` | Create a config → `201` |
| `PATCH` | `/v1/ledger/config/:config_id` | Update description/scripts → `200` |
| `DELETE` | `/v1/ledger/config/:config_id/disable` | Disable a config → `200` (see Known limitations) |
| `GET` | `/v1/ledger/config/:event_type_id/:program_id` | Find by processing code (program level first, then tenant) → `200`/`404` |
| `GET` | `/v1/ledger/configs?program_id=...` | List configs for the tenant → `200` |
| `POST` | `/v1/ledger/org/activate` | Copy `LEDGER` platform configs into a tenant (`{"org_id":"..."}`) → `200` |

Example create body:

```json
{
  "level": "program",
  "processing_code": "101",
  "program_id": 123,
  "description": "Compra a vista",
  "scripts": [
    {
      "script_id": 101,
      "flow": "regular",
      "description": "Compra a vista - Cartão",
      "expression": "Amounts.TRANSACTION_AMOUNT + Fees.IOF",
      "debit_account": { "number": "101", "description": "Conta de débito" },
      "credit_account": { "number": "201", "description": "Conta de crédito" }
    }
  ]
}
```

Postman collections are generated from `api/openapi.yaml` and published to the
workspace by `infra-local/scripts/postman/` — no collection JSON is committed.

## Configuration

The binary does not load `.env` by itself. Copy `.env.example` to `.env`; `make run` exports that file before starting the app and Docker Compose loads it via `env_file`. The VS Code launch config uses the same file as `envFile`.

| Variable | Default | Purpose |
|---|---|---|
| `APP_PORT` | `5000` | HTTP port |
| `AWS_ADDRESS` | `""` | AWS endpoint override (LocalStack in development) |
| `AWS_REGION` | `""` | AWS region |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | `""` | AWS credentials |
| `CONFIG_SNS_TOPIC` | `""` | Topic ARN for config events |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | — | OTLP collector endpoint |
| `OTEL_SERVICE_NAME` | — | Service name in traces/metrics |

`config.New()` is a `sync.Once` singleton: environment values are captured on the first call.

## Local development

Requirements: Go (see `go.mod`; the Docker image uses Go 1.27.1), Docker with Compose, Make. `kubectl` is needed for deploy; Terraform and `netcat` (`nc`) are only needed if you run the reference `make terraform` target.

```bash
go mod download
make up                          # docker compose up -d --build (infra + ledger-config)
make logs
make down                        # docker compose down -v (removes volumes)
```

`make up` starts the full Docker stack: LocalStack 4566 (SQS/SNS/DynamoDB), MockServer 1080, OTel Collector 4317/4318, Redis, StackPort 8080, Zipkin 9411, Prometheus 9090 and the `ledger-config` container on port 5000. `.env` is loaded via `env_file` and overridden with the Compose internal hostnames (`localstack:4566`, `otel-collector:4317`).

In Docker mode, `scripts/docker/localstack/init.sh` idempotently provisions the `ConfigTable` (`org_id` hash key, `config_id` range key, `GSI-Index` on `filters`), the `config-sns-topic`, the `script-sqs-queue`, the SNS→SQS subscription and the initial configurations: `ledger-101` (with `regular`, `migration` and `balances` flows for `Amounts.TRANSACTION_AMOUNT + Fees.IOF`) and `ledger-201..203` (`Amounts.available`, `Amounts.savings`, `Amounts.blocked`).

To run only the API on the host:

```bash
docker compose up -d localstack mockserver otel-collector redis stackport zipkin prometheus
make run                         # exports .env, then: go run cmd/main.go
```

Running `go run ./cmd/...` without `make run` does not load `.env`.

In the lab, the LocalStack resources (`ConfigTable`, topics and queues) are provisioned by `infra-local` (`make provision`, part of `make up`). `make apply` in this repo only applies `scripts/k8s/`; the Terraform under `scripts/terraform/` remains a reference for real AWS.

## Tests and benchmarks

```bash
go test ./...                                        # full suite; unit tests only, no external services needed
go test ./internal/core/ledger/application -run TestService_CreateScript -count=1
make test                                            # coverage in cover.out, then opens HTML in a browser
go generate ./internal/core/ledger/ports             # regenerates mock.go (requires mockgen from go.uber.org/mock)
make bench-one name=BenchmarkCreateConfig_Success
make arch-check                                     # falha se internal/core importar adapters/infra
```

Other Make targets: `bench`, `bench-count`, `bench-baseline`, `bench-compare` (needs `benchstat`), `bench-parallel`, `profile-cpu`, `profile-mem`, `profile-trace`, `profile-clean`. GitHub Actions (`.github/workflows/ci.yml`) runs build, vet, tests and `arch-check`, then builds the image and publishes it to Docker Hub (`latest` on `main`, exact version on `v*` tags). There is no lint or formatter configuration; use `go build ./...` / `go vet ./...` as additional checks.

## Deploy

```bash
make apply                       # kubectl apply -f scripts/k8s/
make destroy
```

The image is built and published to Docker Hub by GitHub Actions (`.github/workflows/ci.yml`). The manifests deploy image `clodoaldomarques/ledger-config:latest`, expose port `5000` as `ClusterIP` (reached through the Kong gateway in `infra-local` at `/ledger-config/v1/ledger/config` and `/ledger-config/v1/ledger/org`), read non-secret settings from ConfigMap `ledger-config-env` (`envFrom`), and require a Kubernetes secret named `aws-credentials`. `make restart` and `make reload` recreate only the Kubernetes resources.

## Versioning

This repository follows Semantic Versioning. The first public release was `v1.0.0`; `v1.1.0` added the `ledger-201..203` test seeds for balance-keyed processing (`Amounts.available`, `Amounts.savings`, `Amounts.blocked`) and aligned the LocalStack and Terraform definitions. The current release is `v1.2.0`, which adds the `balances` script flow to configuration validation, LocalStack seeds and Terraform definitions. Tag pushes build and publish `clodoaldomarques/ledger-config:<version>`, while `main` publishes `latest`. The OpenAPI contract in `api/openapi.yaml` uses the same version.

## Known limitations

- The reference Terraform is hardcoded to LocalStack at `192.168.67.2:30002` and is not part of the lab flow; use `infra-local`'s `make provision` instead. Adjust `scripts/terraform/provider.tf` only for real AWS.
- The disable route declares `:config_id`, but `DisableConfig` reads `c.Param("script_id")`, so the config id is currently empty.
- Makefile benchmark examples and profile targets still reference old `BenchmarkCreateEvent_*` names; see `internal/core/ledger/application/bench_test.go` for the current ones.
- `tracer`/`logger` still live inside the use cases and repository; moving them to decorators is deferred (spec 005, Fase 5).

## Author

**Clodoaldo Marques** — [GitHub](https://github.com/clodoaldomarques) · [LinkedIn](https://www.linkedin.com/in/clodoaldomarques/)
