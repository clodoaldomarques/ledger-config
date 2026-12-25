# Constituição — Ledger Config

> Derivada da implementação em `60095c7` e revisada pela spec `005-hexagonal-adapters` (2026-11-22). Registra o estado atual do projeto após a adoção da arquitetura hexagonal.

## Princípios Fundamentais

### I. Regra de dependência via portas (NÃO NEGOCIÁVEL)

O fluxo é `cmd/main.go` (composition root) → `internal/adapters/inbound/http/server` (Echo + middleware) → `internal/adapters/inbound/http/ledger` (handlers) → `internal/core/ledger/application` (casos de uso) → `internal/core/ledger/domain` (regras). As portas ficam em `internal/core/ledger/ports`; os adaptadores de saída em `internal/adapters/outbound/{dynamodb,sns}`. O core nunca importa adapters, AWS SDK, Echo ou `config` — a guarda `make arch-check` verifica isso. Handlers recebem `ConfigUseCase` por construtor e não constroem adaptadores.

### II. O domínio valida, a interface transporta

`Config.Validate()` e `Script.Validate()` são a fonte das regras (`processing_code`, níveis `tenant`/`program`, duplicidade por `flow#script_id`). DTOs de request (`internal/adapters/inbound/http/ledger/request.go`) apenas convertem JSON para entidades; a validação de formato (`validate` tag) é complementar, não substituta.

### III. Configuração por ambiente, com singleton explícito

`config.New()` usa `sync.Once`: variáveis de ambiente são capturadas uma vez e opções `WithX` alteram a mesma instância. O binário não lê `.env`; `make run` e o `launch.json` do VS Code fazem isso. A raiz de composição lê a configuração e injeta o que cada adapter precisa; nenhum segredo é versionado.

### IV. Observabilidade é parte do request

Todo request passa pelos interceptadores de tracer, logger e métricas do `core-sdk`. `x-cid` identifica a correlação (gerado quando ausente) e `x-tenant` identifica a organização; a extração vive em `internal/adapters/inbound/http/shared`. Spans continuam em handler, service e repositório (desvio registrado na spec 005); erros são registrados com `span.SetError`.

### V. Consultas são desenhadas no modelo de dados

A tabela `ConfigTable` usa `org_id` como hash key, `config_id` como range key e a GSI `GSI-Index` com `filters`. O campo `filters` (`TENANT#...#PROGRAMID#...#EVENTTYPEID#...`) é construído no adaptador DynamoDB e é a base da precedência program → tenant e dos filtros de listagem.

### VI. Testes unitários determinísticos

A suíte usa `go test ./...`, `testify` e mocks `gomock` gerados por `mockgen` a partir de `internal/core/ledger/ports/outbound.go`. Há também um teste de contrato com fakes in-memory das portas e um teste de handler com fake de `ConfigUseCase`. `TestMain` instala um tracer noop, eliminando dependência de coletor OTEL. Não há testes de integração na suíte padrão.

### VII. Infraestrutura como código, com ambientes locais explícitos

`docker-compose.yaml`, `scripts/terraform/`, `scripts/k8s/` e `scripts/docker/` descrevem o ambiente. O Compose sobe a infraestrutura e o `ledger-config` (`make up`); o Docker mode provisiona `ConfigTable`, tópico, fila, subscription e seeds via `scripts/docker/localstack/init.sh`, sem Terraform. No lab, `make apply` apenas aplica `scripts/k8s/` e os recursos AWS vêm do `infra-local` (`make provision`/`make up`). `scripts/terraform/` é referência para AWS real, fixada em `192.168.67.2:30002`, fora do fluxo do lab. `make arch-check` protege a regra de dependência.

## Restrições e Convenções

- Go conforme `go.mod`; a imagem de deploy usa `golang:1.27.1-alpine` e binário estático (`CGO_ENABLED=0`).
- Adapters são construídos uma única vez em `cmd/main.go` e fechados no graceful shutdown; handlers não recriam repositório/publicador.
- Portas têm nomes de intenção: `ConfigUseCase`, `ConfigRepository`, `ConfigEventPublisher`, `HealthChecker`.
- Erros de caso de uso são convertidos em `400` (ou `404` em consultas por nível) pelo mapeador em `internal/adapters/inbound/http/errors.go`; o corpo de erro é `{"message": "..."}`.
- `Level` aceito na API é `tenant` ou `program`; `platform` só pode ser criado pela equipe.
- Nomes de benchmark e perfis devem ser verificados em `internal/core/ledger/application/bench_test.go` antes de usar o Makefile.

## Fluxo de Desenvolvimento

1. Especificar a mudança em `docs/specs/`.
2. Ajustar entidades e validação em `internal/core/ledger/domain/` quando a regra mudar.
3. Atualizar `ports/outbound.go` e rodar `go generate ./internal/core/ledger/ports` se uma porta mudar.
4. Implementar caso de uso em `application/`, adaptadores em `adapters/` e DTOs no adaptador HTTP.
5. Rodar `go test ./...`, `go build ./...`, `go vet ./...` e `make arch-check`; `make test` apenas quando desejar abrir o relatório HTML.

## Governança

Esta constituição registra o estado atual. Alterações de arquitetura ou de regras de domínio devem atualizar este arquivo, a spec afetada e o `plan.md` correspondente na mesma mudança. Complexidade adicional (por exemplo, novo adapter ou novo nível de configuração) precisa ser justificada na seção *Complexity Tracking* do plano.

**Versão**: 2.0 | **Ratificada**: 2026-11-21 | **Última alteração**: 2026-11-22 (spec 005)
