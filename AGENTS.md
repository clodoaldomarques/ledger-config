# AGENTS.md

## Run and verify

- `go test ./...` is the full suite: unit tests only (gomock + fakes), no Docker/AWS/LocalStack needed; `TestMain` installs a noop tracer. Verified passing offline.
- `make test` writes `cover.out` then runs `go tool cover -html=cover.out` (opens a browser / blocks). For non-interactive checks use `go test ./...` or `go test ./... -coverprofile=cover.out`.
- Focused test: `go test ./internal/core/ledger/application -run TestService_CreateConfig -count=1`.
- Mocks: `go generate ./internal/core/ledger/ports` (needs `mockgen` from `go.uber.org/mock`). `internal/core/ledger/ports/mock.go` is generated from `outbound.go` — edit the ports and regenerate, do not hand-edit.
- Benchmarks live in `internal/core/ledger/application/bench_test.go`; real names are `BenchmarkCreateConfig_Success`, `BenchmarkUpdateConfig_Success`, `BenchmarkFindConfigByLevel_ProgramHit`, `BenchmarkFindAllConfigs`, `BenchmarkCreateConfig_Parallel`. Makefile examples/profile targets still say `BenchmarkCreateEvent_*` and are stale. Use `make bench-one name=BenchmarkCreateConfig_Success` (Makefile correctly adds `-run=^$`).
- CI workflow exists in `.github/workflows/ci.yml`: build, vet, tests and `arch-check`, then builds the image and publishes `clodoaldomarques/ledger-config` to Docker Hub (`latest` on `main`, exact version on `v*` tags; requires `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` secrets). No linter or formatter config exists; use `go build ./...` / `go vet ./...` as additional checks.
- `make run` exports `.env` then runs `go run cmd/main.go`. Plain `go run ./cmd/...` (as in README) does **not** load `.env`, so AWS/OTEL settings fall back to empty defaults.

## Wiring and gotchas

- Flow: `cmd/main.go` (composition root) builds `config.New()`, `caws.NewCustomConfig`, the DynamoDB client, `sns.NewPublisher`, the adapters, `application.Service`, the HTTP `Handler` and `server.New()`. The service receives `ports.ConfigRepository` + `ports.ConfigEventPublisher`; handlers receive `ports.ConfigUseCase`; `/health/ready` receives `ports.HealthChecker` implementations. Adapters are created once per process and closed on graceful shutdown.
- `internal/core/ledger/**` must not import adapters, AWS SDK, Echo or `config`. `make arch-check` (`scripts/check-architecture.sh`) enforces this. Spans/logging from `core-sdk` still live inside the core: this is a documented deviation from spec 005.
- `config.New()` is a `sync.Once` singleton: env values are captured on first call, while `WithX` options mutate that same instance on later calls. `APP_PORT` defaults to 5000.
- `x-cid` and `x-tenant` headers supply the correlation id and org id; `x-cid` is auto-generated when absent. The extraction and span helper live in `internal/adapters/inbound/http/shared`; domain-error-to-HTTP mapping lives in `internal/adapters/inbound/http/errors.go`. `core-sdk/pkg/auth` provides the tenant-header middleware (`auth.InterceptorWithConfig`) applied in `server.go`; it does not validate JWTs — Kong is the authenticator.
- Route `DELETE /v1/ledger/config/:config_id/disable` declares `:config_id`, but `DisableConfig` reads `c.Param("script_id")` — that value is empty today. Keep parameter names aligned when touching this endpoint.
- `internal/adapters/outbound/sns` uses the core-sdk publisher's stored context for `Health()`; the HTTP readiness timeout bounds the server context, not the SDK call.

## Local infra and deploy

- Docker standalone: `make up` / `make docker-up` = `docker compose up -d --build`, which starts the infra **and** the `ledger-config` service (image `clodoaldomarques/ledger-config:local`). `make down` / `make docker-down` = `docker compose down -v` (deletes LocalStack data). `docker-logs service=<name>` follows one service.
- Compose provides LocalStack 4566 (SQS/SNS/DynamoDB), mockserver 1080, OTEL collector 4317/4318, Redis, stackport 8080, Zipkin and Prometheus. `.env` is loaded via `env_file`; service-to-service overrides point the app at `localstack:4566` and `otel-collector:4317`.
- `scripts/docker/localstack/init.sh` runs from LocalStack's `ready.d` hook and idempotently provisions `ConfigTable` (with `GSI-Index`, the legacy `ledger-101` seed and test seeds `ledger-201..203` for `Amounts.available`/`savings`/`blocked`), `config-sns-topic`, `script-sqs-queue` and the SNS→SQS subscription. Docker mode therefore does not need Terraform.
- Kubernetes: `make apply` only runs `kubectl apply -f scripts/k8s/`. The lab resources (`ConfigTable`, topics and queues) are provisioned by `infra-local` (`make provision`/`make up`). `scripts/terraform/` is reference-only for real AWS and is hardcoded to `192.168.67.2:30002`; it is not part of the lab lifecycle.
- `scripts/k8s/configmap.yaml` now holds the non-secret env (`ledger-config-env`, mirroring `.env`); the deployment consumes it with `envFrom` and still requires the `aws-credentials` secret. `scripts/k8s/deployment.yaml` uses image `clodoaldomarques/ledger-config:latest`, built and published by GitHub Actions. The Docker image builds `./cmd` with Go 1.27.1 while `go.mod` says 1.26.1.

## Repo quirks

- `.gitignore` ignores `.env` (but allows `.env.example`), `.vscode/`, `docker-compose*.yml`, Terraform state/lock files and `cover.out`. Markdown files are tracked normally.
- Spec `005-hexagonal-adapters` is implemented in this branch; `docs/specs/005-hexagonal-adapters/tasks.md` tracks what is done and what was deferred (Fase 5 and the Postman run against LocalStack).
