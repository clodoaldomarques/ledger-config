# Tarefas: `ledger-config` — Adoção da Arquitetura Hexagonal

**Repo**: `github.com/clodoaldomarques/ledger-config` | **Ordem**: 1 de 4 (repo de referência)

**Branch**: `005-hexagonal-adapters`

**Entrada**: [spec.md](spec.md) e [plan.md](plan.md) deste diretório; `docs/specs/constitution.md`, `docs/specs/platform.md` e specs `001`-`004` deste repo.

**Convenção**: `[ ]` = a fazer; `[x]` = concluído **no código** (não marcar apenas por ter escrito a spec). Cada checkpoint exige `go test ./...`, `go build ./...` e `go vet ./...` verdes.

**IDs**: `T001`-`T031` são os marcos comuns da família, adaptados ao escopo deste repo; `LC-001`-`LC-028` são os passos concretos que os implementam aqui. Os IDs são preservados para rastreabilidade, ainda que um marco e seus passos apareçam juntos.

## Fase 0: Baseline e guarda

- [x] T001 Rodar `go test ./...`, `go build ./...` e `go vet ./...` neste repo e registrar o resultado antes de qualquer mudança (verde em `9219f46`)
- [x] T002 [P] Criar `scripts/check-architecture.sh`: falha se `internal/core/**` importar `internal/adapters`, SDK de cloud, Echo ou `config`
- [x] T003 [P] Adicionar alvo `arch-check` ao `Makefile` e documentá-lo em `docs/specs/platform.md` e no README
- [x] T004 Confirmar thread safety de `sns.Publisher` e `dynamodb.Client` para uso compartilhado entre requests (registrado em `plan.md`)

**Checkpoint**: suíte verde e guarda arquitetural passando no estado atual.

---

## Fase 1: Movimento físico

- [x] T005 [P] Executar o mapeamento de pastas de [plan.md](plan.md) neste repo, sem alterar regras de negócio
- [x] T006 [P] Ajustar todos os imports e a diretiva `go:generate` (que vai com `interfaces.go` para `ports/`)
- [x] T007 Rodar `go generate ./...`, `go test ./...` e `go build ./...` após o movimento
- [x] LC-001 `git mv internal/domain/ledger → internal/core/ledger/domain`
- [x] LC-002 `git mv internal/application/ledger/service.go → internal/core/ledger/application/service.go`; mover `errors.go` junto
- [x] LC-003 `git mv internal/application/ledger/interfaces.go → internal/core/ledger/ports/outbound.go` (com a diretiva `go:generate`); criar `inbound.go` com `ConfigUseCase`
- [x] LC-004 `git mv internal/infra/rest/ledger → internal/adapters/inbound/http`; mover `server` e `shared` para o mesmo pacote adaptador (`internal/adapters/inbound/http/server`, `.../shared`)
- [x] LC-005 `git mv internal/infra/db/dynamodb → internal/adapters/outbound/dynamodb`
- [x] LC-006 `git mv internal/infra/message → internal/adapters/outbound/sns`
- [x] LC-007 Ajustar imports em `service_test.go` e `bench_test.go`; mover mocks regenerados para `internal/core/ledger/ports/mock.go`
- [x] LC-008 Rodar `go generate ./internal/core/ledger/...` e a suíte completa

**Não aplicável aqui**: T008 (reparo do build de `balances-worker`) — este repo já compila.

**Checkpoint**: árvore alvo em disco, suíte verde, nenhuma regra alterada.

---

## Fase 2: Portas explícitas

- [x] T009 [P] Renomear portas de saída para nomes intencionais (`ConfigRepository`, `ConfigEventPublisher`, `HealthChecker`)
- [x] T010 [P] Declarar a porta de entrada `ConfigUseCase` no core
- [ ] T011 [P] Mudar construtores dos adapters para receber cliente/config em vez de chamar `config.New()` internamente (concluído na Fase 3)
- [x] T012 [P] Regenerar mocks ao lado das portas e ajustar `service_test.go`/`bench_test.go`
- [x] T013 [US1] Criar teste de contrato da porta com fake in-memory executando a mesma suíte do caso de uso
- [x] LC-009 Renomear `Repository` → `ConfigRepository`, `Topic` → `ConfigEventPublisher` (portas)
- [x] LC-010 Declarar `ConfigUseCase` com os 7 métodos públicos hoje em `Service` (`CreateConfig`, `UpdateConfig`, `DisableConfig`, `EnableConfig`, `ActivateTenant`, `FindConfigByLevel`, `FindAllConfigs`)
- [ ] LC-011 Trocar `dynamodb.NewRepository()` por `dynamodb.New(client)`; mover `configure()` de `adapters/outbound/dynamodb/config.go` para a raiz de composição (concluído na Fase 3)
- [ ] LC-012 Trocar `message.New(ctx)` por `sns.New(publisher)`; expor `Health()` via `HealthChecker` no core (concluído na Fase 3)
- [x] LC-013 Definir `HealthChecker` no core e implementá-lo nos dois adapters
- [x] LC-014 Criar teste de contrato das portas com fake in-memory (mesmos casos de `service_test.go`)

**Checkpoint**: US1 e US2 verificáveis; core sem import de adapter.

---

## Fase 3: Composition root e adaptadores de entrada

- [ ] T014 [P] Mover a construção de adapters para `cmd/main.go` neste repo
- [ ] T015 [US2][P] Transformar handlers em structs que recebem a porta de entrada; remover `NewRepository()`/`message.New()` dos handlers
- [ ] T016 [US3][P] Injetar `HealthChecker` em `/health/ready`
- [ ] T017 [US3] Centralizar o mapeador de erros de domínio para status HTTP no adaptador de entrada
- [ ] T018 [US3] Garantir que `Close()` dos adapters seja chamado no graceful shutdown
- [ ] T019 [US2] Adicionar teste de handler com fake da porta de entrada
- [ ] LC-015 Em `cmd/main.go`: construir `config.New()`, `caws.NewCustomConfig`, cliente DynamoDB, `sns.NewPublisher`, adapters, `Service` e handlers
- [ ] LC-016 Transformar os 6 handlers de funções soltas em métodos de `Handler{uc ConfigUseCase}`; remover as 12 chamadas a `NewRepository`/`New`
- [ ] LC-017 Alterar `server.New()` para receber os handlers e o `HealthChecker`; remover imports de `dynamodb`/`message` do servidor
- [ ] LC-018 Mover `NewSpanFromContext` de `handler.go` para `adapters/inbound/http/shared` (mantendo `x-cid`/`x-tenant`)
- [ ] LC-019 Criar `adapters/inbound/http/errors.go` com o mapeador `400`/`404` usado hoje nos handlers
- [ ] LC-020 Fechar adapters no graceful shutdown; preservar o comportamento dos `Close()` atuais
- [ ] LC-021 Adicionar teste de handler com fake de `ConfigUseCase` (sem AWS)

**Checkpoint**: SC-003 e SC-005; collection Postman inalterada.

---

## Fase 4: Remoção de código morto

- [ ] T020 [US5] Remover `internal/infra/gringotts` e `ProgramAPI` neste repo
- [ ] T021 [US5] Remover `internal/domain/program` por ficar sem uso
- [ ] T022 [US5] Remover `GriphookIAUrl` de `config/config.go` e executar `go mod tidy`
- [ ] T023 [US5] Buscar `gringotts`, `Griphook`, `ProgramAPI`, `ollama` neste repo e atualizar `AGENTS.md`, `docs/specs/platform.md` e documentação
- [ ] LC-022 Excluir `internal/infra/gringotts/{griphook,request,response}.go`
- [ ] LC-023 Excluir `ProgramAPI` de `outbound.go` e o pacote `internal/domain/program`
- [ ] LC-024 Remover `GriphookIAUrl` de `config/config.go`; rodar `go mod tidy` (remover `github.com/ollama/ollama`)
- [ ] LC-025 Atualizar `AGENTS.md`, `docs/specs/platform.md` (linhas que citam Ollama e adapter não ligado) e planos `001`-`004` com os novos caminhos

**Checkpoint**: SC-006 satisfeito.

---

## Fase 5: Opcional / diferido (fora dos critérios de sucesso)

- [ ] T024 [P] Avaliar decorators para mover `tracer`/`logger` do core para as bordas
- [ ] T025 [P] Avaliar divisão de portas grossas por capacidade (ex.: `ConfigReader`/`ConfigWriter`)
- [ ] T026 Corrigir bugs conhecidos das specs 001/003 em specs próprias, com coordenação de contrato

---

## Fase 6: Documentação e fechamento

- [ ] T027 [P] Reescrever o Princípio I da constituição deste repo ("regra de dependência via portas") e atualizar versão/data
- [ ] T028 [P] Atualizar `docs/specs/README.md`, `platform.md` e os planos `001`-`004` com os novos caminhos
- [ ] T029 [P] Registrar a convenção arquitetural neste repo
- [ ] T030 Rodar `go test ./...`, `go build ./...`, `go vet ./...`, `make arch-check`
- [ ] T031 Validar a collection `docs/collections/Accounting-Scripts.postman_collection.json` contra LocalStack e conferir SC-001 a SC-007
- [ ] LC-026 Reescrever Princípio I em `docs/specs/constitution.md`: "regra de dependência via portas"; atualizar versão e data
- [ ] LC-027 Atualizar `docs/specs/README.md` com o novo caminho dos planos e o caráter prescritivo da spec 005
- [ ] LC-028 Rodar verificação final: `go test ./...`, `go build ./...`, `go vet ./...`, `make arch-check`

## Dependências e Ordem de Execução

- Fase 0 bloqueia todas as demais.
- Fase 1 deve estar verde antes da Fase 2.
- Fase 2 bloqueia Fase 3; Fase 4 pode ser paralela à Fase 3 neste repo.
- Este repo é executado primeiro; os demais replicam o padrão nessa ordem.
- Fase 5 depende de decisão explícita e não é necessária para fechar a spec.
