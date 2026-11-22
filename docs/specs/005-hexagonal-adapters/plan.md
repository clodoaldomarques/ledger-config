# Plano de Implementação: Adoção da Arquitetura Hexagonal — `ledger-config`

**Branch**: `005-hexagonal-adapters` | **Data**: 2026-11-22 | **Repo**: `github.com/clodoaldomarques/ledger-config`

**Entrada**: [spec.md](spec.md), `docs/specs/constitution.md`, `docs/specs/platform.md`, specs `001`-`004` e a estrutura atual deste repo.

**Nota**: este plano descreveu o trabalho executado neste repo; as fases 0-4 e 6 estão concluídas, e a Fase 5 permanece diferida. `[x]` em `tasks.md` só foi usado após a implementação real, nunca por ter escrito a spec. Todo o conteúdo necessário está aqui e nos arquivos vizinhos deste diretório.

## Resumo

Reorganizar o módulo Go de `ledger-config` para uma topologia hexagonal explícita: `internal/core/ledger` (domínio + aplicação + portas), `internal/adapters` (entrada HTTP e saída DynamoDB/SNS) e `cmd/main.go` como composition root. Os seis handlers deixam de construir adapters por requisição. `gringotts`, `ProgramAPI`, `internal/domain/program`, `GriphookIAUrl` e a dependência `ollama` são removidos. Regras, contrato HTTP, contrato SNS e modelo DynamoDB ficam congelados.

## Contexto Técnico

**Linguagem/Versão**: Go 1.26.1 (`go.mod`); imagem Docker usa Go 1.27.1

**Dependências principais**: Echo v4, AWS SDK v2 (DynamoDB/SNS/SQS), `core-sdk` v0.8.x (tracer/logger/métricas/SNS), `go-playground/validator`, `shopspring/decimal`, `uuid`, `testify`, `go.uber.org/mock` (mockgen), OpenTelemetry

**Armazenamento**: DynamoDB `ConfigTable` (tabela, GSI e `buildFilters` inalterados); nenhuma alteração de schema

**Testes unitários**: `go test ./...` (somente mocks/gomock, sem Docker/AWS/LocalStack); `TestMain` instala tracer noop. `make test` escreve `cover.out` e abre o HTML — não usar em checagens não interativas.

**Benchmarks**: `internal/core/ledger/application/bench_test.go` — `BenchmarkCreateConfig_Success`, `BenchmarkUpdateConfig_Success`, `BenchmarkFindConfigByLevel_ProgramHit`, `BenchmarkFindAllConfigs`, `BenchmarkCreateConfig_Parallel`. Continuam compilando após o movimento.

**Mocks**: `go generate ./internal/core/ledger/ports`; `mock.go` é gerado a partir de `outbound.go` — editar a porta e regenerar, nunca editar o arquivo gerado.

**Plataforma alvo**: serviço HTTP em container (porta default 5000 via `APP_PORT`)

**Restrições**: sem CI, sem autenticação, `config.New()` é singleton `sync.Once`, tracing dentro do core permanece nesta fase, header `x-cid` é auto-gerado quando ausente.

**Escopo neste repo**: 1 movimento de pacotes, 3 portas de saída + 1 de entrada, 6 handlers convertidos, 1 guarda de arquitetura, 1 remoção de código morto.

## Verificação da Constituição

*GATE: aplicado antes da Fase 0 e reavaliado ao fim da Fase 6.*

| Princípio | Situação planejada | Evidência alvo neste repo |
|---|---|---|
| I. Separação em camadas | **Reescrito** para "regra de dependência via portas" | `internal/core/ledger/**` sem imports de adapters/AWS/Echo/config; `cmd/main.go` como composition root |
| II. O domínio valida, a interface transporta | Passa | DTOs permanecem em `adapters/inbound/http`; validação em `Config.Validate()`/`Script.Validate()` |
| III. Configuração por ambiente, com singleton explícito | Passa (inalterado) | `config.New()` continua `sync.Once`; adapters recebem config na construção |
| IV. Observabilidade é parte do request | Passa (com desvio documentado) | Spans permanecem em casos de uso/repositório; `x-cid`/`x-tenant` continuam no adaptador HTTP |
| V. Consultas são desenhadas no modelo de dados | Passa | `buildFilters`/GSI e chaves do DynamoDB intactos |
| VI. Testes unitários determinísticos | Passa | Mocks gerados ao lado das portas; fake de `ConfigRepository`; `TestMain` com tracer noop |
| VII. Infraestrutura como código | Passa | Compose/Terraform/k8s/Dockerfile sem mudança; `make arch-check` adicionado |

**Ação obrigatória na Fase 6**: reescrever o Princípio I de `docs/specs/constitution.md` e atualizar sua data/versão.

## Estrutura do Projeto

### Documentação (esta funcionalidade, neste repo)

```text
docs/specs/005-hexagonal-adapters/
├── spec.md      # US1-US5, FR-001..FR-014, SC-001..SC-007 aplicados a ledger-config
├── plan.md      # este documento: layout, mapeamento, riscos, verificação
└── tasks.md     # fases 0-6 com IDs T001-T031 e LC-001-LC-028
```

### Código-fonte alvo

```text
cmd/main.go                              # composition root
config/config.go                         # mantido; GriphookIAUrl removido
internal/
├── core/ledger/
│   ├── domain/                          # account.go, config.go, script.go, errors.go
│   ├── application/                     # service.go, errors.go, service_test.go, bench_test.go
│   └── ports/
│       ├── inbound.go                   # ConfigUseCase
│       ├── outbound.go                  # ConfigRepository, ConfigEventPublisher, HealthChecker (+ go:generate)
│       └── mock.go                      # gerado
└── adapters/
    ├── inbound/http/
    │   ├── ledger/                      # handlers + DTOs
    │   ├── server/                      # Echo, rotas, /health/ready
    │   ├── shared/                      # x-cid/x-tenant, NewSpanFromContext
    │   └── errors.go                    # mapeador 400/404
    └── outbound/
        ├── dynamodb/                    # ConfigRepository + HealthChecker
        └── sns/                         # ConfigEventPublisher + HealthChecker
scripts/check-architecture.sh            # guarda de imports
```

**Decisão de estrutura**: topologia horizontal (`core`/`adapters`) em vez de vertical por contexto, para tornar a regra de dependência visível no caminho do arquivo e manter o mesmo padrão dos demais repos da família.

## Mapeamento de Pastas

| Origem | Destino | Observações |
|---|---|---|
| `internal/domain/ledger` | `internal/core/ledger/domain` | Somente `git mv` + imports; nenhuma regra muda |
| `internal/application/ledger/service.go` | `internal/core/ledger/application/service.go` | `errors.go`, `service_test.go`, `bench_test.go` junto |
| `internal/application/ledger/interfaces.go` | `internal/core/ledger/ports/outbound.go` | Diretiva `go:generate` vai junto; criar `inbound.go` |
| `internal/application/ledger/mock.go` | `internal/core/ledger/ports/mock.go` | Regenerar, nunca editar à mão |
| `internal/infra/rest/ledger` | `internal/adapters/inbound/http/ledger` | Handlers viram structs com `ConfigUseCase` na Fase 3 |
| `internal/infra/rest/server` | `internal/adapters/inbound/http/server` | `server.New()` passa a receber handlers e `HealthChecker` |
| `internal/infra/rest/shared` | `internal/adapters/inbound/http/shared` | Mantém `x-cid`/`x-tenant` e `NewSpanFromContext` |
| `internal/infra/db/dynamodb` | `internal/adapters/outbound/dynamodb` | `configure()` sobe para a raiz; cliente injetado |
| `internal/infra/message` | `internal/adapters/outbound/sns` | `message.New(ctx)` vira `sns.New(publisher)` |
| `internal/infra/gringotts` | — | Removido na Fase 4 |
| `internal/domain/program` | — | Removido na Fase 4 |

## Riscos e Decisões

| Risco / desvio | Por que existe | Decisão |
|---|---|---|
| `tracer`/`logger` dentro do core | Já presentes; mover para decorators exigiria reescrever spans e testes | Manter e registrar como desvio; decorators em spec separada |
| `config.New()` singleton | Comportamento atual documentado | Manter; apenas parar de chamá-lo dentro dos adapters |
| Adapters de "por request" para "por processo" | Exige composição única na raiz | **Confirmado na Fase 0**: clientes AWS SDK v2 (`dynamodb.Client`, `sns.Client`) são seguros para uso concorrente; `core-sdk/sns.Publisher` guarda apenas `ctx`, cliente e ARN imutáveis e monta um `PublishInput` por chamada. `Repository`/`Topic` também não têm estado mutável. Compartilhar instâncias na raiz, sem factory |
| Mover diretórios quebra todos os imports de uma vez | Mudança física | Fase 1 exclusivamente `git mv` + imports, com build verde antes de seguir |
| Portas genéricas (`Repository`, `Topic`, `ProgramAPI`) | Nomes históricos | Renomear na Fase 2; aceitar quebra de imports internos |
| Bugs catalogados nas specs 001/003 | Registrados como comportamento atual | Congelar; cada correção com sua própria spec |
| Rota `:config_id` vs `c.Param("script_id")` no disable | Bug conhecido, documentado em `AGENTS.md` | Não corrigir aqui; alinhar nomes apenas em spec própria |
| `make test` abre navegador | `go tool cover -html` | Usar `go test ./...` / `-coverprofile` em verificações |

## Estratégia de Migração

1. **Fase 0 — Baseline e guarda**: suíte verde e `make arch-check` passando já no estado atual.
2. **Fase 1 — Movimento físico**: `git mv` + ajuste de imports e `go:generate`; reagenerar mocks. Nenhuma mudança de comportamento.
3. **Fase 2 — Portas**: renomear e posicionar portas; criar `ConfigUseCase`; construtores recebem cliente/config.
4. **Fase 3 — Composition root**: `cmd/main.go` compõe tudo; handlers viram structs; `/health/ready` e erros passam por portas/mapper.
5. **Fase 4 — Limpeza**: remover `gringotts`/`ProgramAPI`/`domain/program`/`GriphookIAUrl`/`ollama`; `go mod tidy`.
6. **Fase 5 — Opcional (fora do SC)**: decorators de tracing, divisão de portas por capacidade, correções de bugs conhecidos.
7. **Fase 6 — Fechamento**: constituição, `platform.md`, índice de specs e planos `001`-`004`; verificações finais.

Cada fase DEVE terminar com build e testes verdes. Rollback é feito por commit de fase; nunca misturar fases diferentes no mesmo commit.

## Verificação

```bash
# executar na raiz do repo

go test ./...
go build ./...
go vet ./...
make arch-check

# após o ajuste de imports nos testes
go test ./internal/core/ledger/application -run TestService_CreateScript -count=1
go test ./internal/core/ledger/application -run TestConfigUseCaseWithInMemoryPorts -count=1
go generate ./internal/core/ledger/...
go mod tidy

# rastreabilidade do código morto
grep -R -E 'gringotts|griphook|Griphook|ProgramAPI|ollama' --include='*.go' --include='go.mod' . || true

# contrato externo (requer LocalStack)
# executar docs/collections/Accounting-Scripts.postman_collection.json
```

## Dependências e Ordem de Execução

- A spec deve ser aprovada antes da Fase 0.
- Este repo é executado primeiro; os demais repos da família replicam o padrão depois.
- Fase 0 bloqueia todas as demais; Fase 1 deve estar verde antes da Fase 2.
- Fase 2 bloqueia Fase 3; Fase 4 pode ser paralela à Fase 3.
- Fase 5 depende de decisão explícita e não é necessária para fechar a spec.
- A Fase 6 pode ocorrer antes da Fase 3 de outro repo, desde que a constituição aqui reflita o estado real.
