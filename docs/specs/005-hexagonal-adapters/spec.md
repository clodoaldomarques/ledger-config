# Especificação da Funcionalidade: Adoção da Arquitetura Hexagonal — `ledger-config`

**Branch da funcionalidade**: `005-hexagonal-adapters`

**Criado**: 2026-11-22

**Repo**: `github.com/clodoaldomarques/ledger-config` (repo de referência da família ledger/balances)

**Status**: Implementada neste repo (spec **prescritiva** convertida em código; Fase 5 e a collection Postman contra LocalStack permanecem como verificação opcional/diferida)

**Entrada**: `docs/specs/constitution.md`, `docs/specs/platform.md`, specs `001`-`004`, `AGENTS.md` e engenharia reversa deste repo.

> **Escopo**: esta é a spec 005 aplicada a `ledger-config`. Os IDs `US1`-`US5`, `FR-001`..`FR-014` e `SC-001`..`SC-007` são mantidos idênticos nos repos da família para rastreabilidade; o conteúdo abaixo descreve **somente este repo**. Nenhuma mudança de comportamento externo está autorizada.

> **Diferença em relação às specs 001-004**: aquelas são espelhos descritivos do código em `main`. Esta foi a primeira spec **prescritiva**: descreveu o estado alvo e foi considerada concluída quando o código e os documentos de apoio foram ajustados aqui.

## Contexto e Motivação

Antes da migração, `ledger-config` já respeitava a direção `domain ← application ← infra`, mas as portas viviam em `internal/application/ledger/interfaces.go` com nomes genéricos (`Repository`, `Topic`, `ProgramAPI`), os seis handlers de `internal/infra/rest/ledger` criavam repositório e publicador a cada requisição, e a composição estava espalhada entre handlers, `server.New()` e `cmd/main.go`. Além disso, `internal/infra/gringotts`, `internal/domain/program` e `GriphookIAUrl` nunca entravam no fluxo de request.

Isso dificulta: (a) reusar os casos de uso em um segundo adaptador de entrada; (b) trocar DynamoDB/SNS sem tocar nas regras; (c) manter a mesma convenção dos demais repos ledger/balances; (d) verificar a regra de dependência automaticamente.

A migração é estrutural: mover pacotes para `internal/core/ledger/{domain,application,ports}` e `internal/adapters/{inbound,outbound}`, nomear portas por intenção, concentrar a composição em `cmd/main.go` e remover o código morto. Regras de negócio, rotas, contrato SNS e modelo DynamoDB permanecem intactos.

## Cenários de Usuário e Testes *(obrigatório)*

### US1 — Trocar adaptador de saída sem alterar casos de uso (Prioridade: P1)

Como mantenedor de `ledger-config`, quero substituir DynamoDB, SNS ou o cliente de IA por outro adaptador (ou por um fake) sem modificar `service.go`.

**Por que esta prioridade**: é a garantia central da arquitetura hexagonal e o que torna a suíte determinística sem LocalStack.

**Teste independente**: executar a mesma suíte de `service_test.go` com um fake in-memory de `ConfigRepository`/`ConfigEventPublisher` e com os adapters reais; ambos devem satisfazer os mesmos contratos.

**Cenários de aceitação**:

1. **Dado** `internal/core/ledger/**`, **Quando** inspecionar seus imports, **Então** não há import de `internal/adapters`, AWS SDK, Echo nem `config`.
2. **Dado** um fake que implementa `ConfigRepository`, **Quando** injetado no `Service`, **Então** `CreateConfig`, `UpdateConfig`, `DisableConfig`, `EnableConfig`, `ActivateTenant`, `FindConfigByLevel` e `FindAllConfigs` se comportam como hoje.
3. **Dado** o adapter DynamoDB real, **Quando** compilado, **Então** satisfaz integralmente `ConfigRepository`.
4. **Dado** um método novo na porta, **Quando** algum adapter não o implementar, **Então** o compilador falha — sem fallback dinâmico.

---

### US2 — Adicionar adaptador de entrada sem duplicar regra (Prioridade: P1)

Como mantenedor, quero que os handlers HTTP e um futuro consumer/CLI chamem o mesmo caso de uso pela porta de entrada `ConfigUseCase`.

**Por que esta prioridade**: hoje os handlers dependem de `*ledger.Service` e constroem seus próprios adapters; um segundo adaptador precisaria conhecer a implementação concreta e poderia replicar validação.

**Teste independente**: um adaptador de entrada alternativo invoca `ConfigUseCase` e verifica que a entidade foi gravada e o evento publicado, usando o mesmo `Service` do HTTP.

**Cenários de aceitação**:

1. **Dado** o handler HTTP e um segundo adaptador, **Quando** ambos chamam o caso de uso, **Então** utilizam a mesma implementação e as mesmas regras.
2. **Dado** um DTO de qualquer adaptador de entrada, **Quando** convertido para entidade, **Então** a validação continua em `Config.Validate()` e `Script.Validate()`.
3. **Dado** um teste de handler, **Quando** ele injeta um fake de `ConfigUseCase`, **Então** não são necessários DynamoDB, SNS ou LocalStack.

---

### US3 — Compor dependências uma única vez na raiz (Prioridade: P1)

Como operador/mantenedor, quero que os adapters sejam construídos no bootstrap e injetados, não recriados a cada requisição.

**Por que esta prioridade**: os seis handlers chamam `dynamodb.NewRepository()` e `message.New(ctx)` por request; isso espalha composição e dificulta controlar ciclo de vida e shutdown.

**Teste independente**: subir o servidor com adapters fake e verificar, por contador, uma instância de cada porta por processo e fechamento explícito no graceful shutdown.

**Cenários de aceitação**:

1. **Dado** `cmd/main.go`, **Quando** a aplicação inicia, **Então** cria `config.New()`, `caws.NewCustomConfig`, cliente DynamoDB, `sns.NewPublisher`, adapters, `Service`, handlers e servidor, injetando as dependências.
2. **Dado** qualquer handler, **Quando** uma requisição chega, **Então** ele não chama `NewRepository()` nem `message.New()`.
3. **Dado** `/health/ready`, **Quando** chamado, **Então** consulta uma porta `HealthChecker` injetada em vez de instanciar adapters.
4. **Dado** o sinal de shutdown, **Quando** o graceful shutdown termina, **Então** os adapters com `Close()` são fechados pela raiz, preservando o comportamento atual (`Repository.Close()` vazio e `Topic.Close()` que apenas loga).

---

### US4 — Preservar contrato externo e levantar guarda arquitetural (Prioridade: P2)

Como revisor, quero garantir que a migração não altere API, eventos ou modelo de dados, e que a regra de dependência continue válida.

**Por que esta prioridade**: a mudança é estrutural; qualquer diferença observável seria um incidente disfarçado de refatoração.

**Teste independente**: `go test ./...`, `go build ./...`, `go vet ./...`, `make arch-check` e a collection `docs/collections/Accounting-Scripts.postman_collection.json` contra LocalStack.

**Cenários de aceitação**:

1. **Dadas** as rotas atuais, **Quando** a migração termina, **Então** paths, status codes e corpo `{"message": "..."}` permanecem idênticos.
2. **Dado** o contrato SNS, **Quando** comparado ao estado atual, **Então** campos e comportamentos conhecidos — inclusive `:script_id` no disable, tag `event_id`, `make`+`append` em `ToScriptMessage` e o PATCH emitindo DTO — ficam congelados.
3. **Dado** um import de `core` para `adapters`, **Quando** `make arch-check` roda, **Então** o comando falha com arquivo e linha infratores.
4. **Dado** o `git diff`, **Quando** revisado, **Então** `internal/core/ledger/domain` contém apenas movimento de pacote/imports, sem mudança de regra.

---

### US5 — Remover código morto (Prioridade: P2)

Como mantenedor, quero eliminar o adapter de IA e a porta de programa nunca ligados ao fluxo de request, reduzindo superfície de compilação e documentação.

**Por que esta prioridade**: `gringotts`/`ProgramAPI` nunca foram chamados; `GriphookIAUrl` não tem loader de ambiente e `github.com/ollama/ollama` só existe por causa desse adapter.

**Teste independente**: `go mod tidy` e busca por `gringotts`, `Griphook`, `ProgramAPI` e `ollama` neste repo não retornam ocorrências.

**Cenários de aceitação**:

1. **Dado** `internal/infra/gringotts/{griphook,request,response}.go`, **Quando** a tarefa é executada, **Então** os arquivos são removidos junto de `ProgramAPI` e de `internal/domain/program`.
2. **Dado** `config/config.go`, **Quando** a limpeza termina, **Então** `GriphookIAUrl` não existe mais.
3. **Dado** `go.mod`, **Quando** `go mod tidy` roda, **Então** `github.com/ollama/ollama` e transitivas não usadas desaparecem.
4. **Dada** alguma funcionalidade do fluxo de request, **Quando** comparada ao estado anterior, **Então** não houve alteração — o código removido estava inalcançável.

---

### Casos Limite

- Adapters passam a ser compartilhados por todas as requisições: confirmar que `sns.Publisher` e `dynamodb.Client` são seguros para uso concorrente antes da Fase 3.
- `config.New()` continua `sync.Once`; mudar esse comportamento está fora do escopo. `APP_PORT` continua com default 5000.
- `x-cid`/`x-tenant` e a geração automática de correlation id permanecem em `adapters/inbound/http/shared`.
- `tracer`/`logger` hoje são chamados dentro dos casos de uso e do repositório. Nesta spec **permanecem**; movê-los para decorators é fase opcional futura.
- Os `Close()` atuais (`Repository.Close()` vazio, `Topic.Close()` que loga) devem ser preservados ou removidos explicitamente na Fase 4, sem alterar respostas.
- Os bugs já documentados nas specs 001/003 citados na US4 **não** são corrigidos aqui.
- `make test` abre o relatório HTML e não deve ser usado em checagens não interativas; usar `go test ./...`.

## Requisitos *(obrigatório)*

### Requisitos Funcionais

- **FR-001**: O core (`internal/core/ledger/**`) NÃO DEVE importar `internal/adapters`, AWS SDK, Echo, `config` nem outros pacotes de infraestrutura.
- **FR-002**: As portas DEVEM ser declaradas em `internal/core/ledger/ports` e implementadas pelos adapters; a dependência aponta sempre do adapter para o core.
- **FR-003**: O caso de uso DEVE ser exposto por `ConfigUseCase` no core, consumido pelos adaptadores de entrada.
- **FR-004**: A raiz de composição (`cmd/main.go`) DEVE instanciar cada adapter uma única vez e injetá-lo no `Service` e nos handlers.
- **FR-005**: Os handlers NÃO DEVEM construir adapters nem casos de uso; recebem as portas por construtor.
- **FR-006**: Health checks DEVEM ser expostos como porta `HealthChecker` injetada e consumida pelo adaptador HTTP em `/health/ready`.
- **FR-007**: O mapeamento de erros de domínio para status HTTP (`400`/`404`) DEVE ficar em `adapters/inbound/http/errors.go`.
- **FR-008**: As portas DEVEM ter nomes que expressem intenção: `ConfigRepository`, `ConfigEventPublisher`, `HealthChecker` — em vez de `Repository`/`Topic`/`ProgramAPI`.
- **FR-009**: `ProgramAPI` DEVE ser removida; `internal/domain/program` DEVE ser removido por ficar sem uso neste repo.
- **FR-010**: O comportamento observável NÃO PODE mudar: rotas, status, JSON, validações, chaves do DynamoDB, tópico SNS e contrato de evento.
- **FR-011**: DEVE existir `make arch-check` neste repo, executado antes do merge.
- **FR-012**: A constituição, `platform.md`, `docs/specs/README.md` e os planos das specs `001`-`004` afetados DEVEM ser atualizados na mesma mudança de código.
- **FR-013**: A remoção de `gringotts`/`ProgramAPI` NÃO DEVE alterar funcionalidade observável; nenhum deles faz parte do fluxo de request.
- **FR-014**: Este repo DEVE manter um único `spec.md`, `plan.md` e `tasks.md` coerentes com o layout alvo, mesmo que a implementação ocorra em PRs separados.

### Entidades Principais

- **Porta de entrada (driving port)**: `ConfigUseCase` no core, com os sete métodos públicos do `Service` atual.
- **Porta de saída (driven port)**: `ConfigRepository`, `ConfigEventPublisher`, `HealthChecker` no core.
- **Adapter de entrada**: handlers HTTP + `server.New()` + `shared` (DTOs, `x-cid`, mapeador de erros).
- **Adapter de saída**: `adapters/outbound/dynamodb` e `adapters/outbound/sns`.
- **Composition root**: `cmd/main.go`; único lugar autorizado a conhecer adapters concretos e configuração de ambiente.
- **Guarda de arquitetura**: `scripts/check-architecture.sh`, exposta por `make arch-check`.

## Critérios de Sucesso *(obrigatório)*

### Resultados Mensuráveis

- **SC-001**: `go test ./...`, `go build ./...` e `go vet ./...` passam neste repo antes e depois da migração.
- **SC-002**: Zero imports de `internal/adapters` a partir de `internal/core` neste repo.
- **SC-003**: Zero chamadas a `NewRepository`, `message.New` ou outros construtores de adapter fora de `cmd/**` e dos próprios adapters.
- **SC-004**: Diff de `internal/core/ledger/domain` restrito a movimento de pacote/imports — nenhuma regra alterada.
- **SC-005**: Nenhuma diferença nas respostas de `docs/collections/Accounting-Scripts.postman_collection.json` executada contra LocalStack.
- **SC-006**: `go mod tidy` sem `github.com/ollama/ollama` e sem ocorrências de `gringotts`/`ProgramAPI`/`Griphook` neste repo.
- **SC-007**: `make arch-check` falha quando um import proibido é introduzido artificialmente e passa no estado final.

## Suposições

- Os clientes AWS do `core-sdk` e da AWS SDK v2 são seguros para reutilização concorrente; confirmar na Fase 3 antes de compartilhar instâncias.
- O contrato externo atual é o correto, inclusive os desvios registrados nas specs 001/003; correções viram specs separadas.
- Este repo é um módulo Go independente (`go.mod` próprio).
- Toda a documentação necessária para este repo está neste diretório; não há dependência de links externos.
- Não há CI; a guarda arquitetural é executada por comando local (`make arch-check`) e pelo revisor.
