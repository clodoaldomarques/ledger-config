# Especificações do Ledger Config

Specs `001`-`004` geradas por **engenharia reversa** do código em `main` (commit `60095c7`, 2026-11-21), com caminhos atualizados após a spec `005`. A spec `005` foi **prescritiva** e agora descreve a arquitetura hexagonal já implementada neste repo.

## Estrutura

| Arquivo | Conteúdo |
|---|---|
| `constitution.md` | Princípios e restrições extraídos da forma como o projeto é implementado |
| `platform.md` | Contexto técnico: stack, configuração, DynamoDB, infra local, deploy e testes |
| `001-config-lifecycle/` | Criação, consulta, listagem, atualização e desativação de configurações |
| `002-tenant-activation/` | Cópia das configurações `LEDGER` para um novo tenant |
| `003-config-events/` | Publicação e contrato dos eventos SNS |
| `004-observability-health/` | Liveness, readiness, tracing, métricas e logs |
| `005-hexagonal-adapters/` | **Prescritiva → implementada**: portas, adapters e composition root neste repo |
| [`api/openapi.yaml`](../../api/openapi.yaml) | Contrato HTTP legível por máquina das rotas `/v1/ledger/**` e health |

As specs `001`-`004` descrevem o comportamento funcional (com caminhos de código atualizados); a `005` registrou o estado alvo e foi concluída aqui. Cada repo da família mantém seu próprio bundle `005-hexagonal-adapters/{spec.md,plan.md,tasks.md}`, com os mesmos IDs `US1`-`US5`, `FR-001`..`FR-014` e `SC-001`..`SC-007`, sem depender de links externos.

Cada funcionalidade segue o formato Spec Kit:

- `spec.md` — cenários de usuário, requisitos funcionais (FR), entidades e critérios de sucesso (SC).
- `plan.md` — decisões técnicas, estrutura de arquivos e complexidade conhecida.
- `tasks.md` — sequência de implementação/reconstrução; em `005`, `[x]` indica tarefa concluída no código.

## Convenção das tarefas

- `[x]` = comportamento **implementado** (no commit de referência para `001`-`004`; na migração para `005`).
- `[ ]` = lacuna ou melhoria identificada (bug conhecido, teste ausente, trabalho diferido).

Os identificadores `US`, `FR`, `SC` e `T` seguem a nomenclatura do Spec Kit para permitir rastreabilidade entre spec, plano e tarefas.

## Uso para estudo

1. Leia `constitution.md` e `platform.md`.
2. Escolha uma funcionalidade e leia `spec.md` antes de olhar o código.
3. Compare `plan.md` com os arquivos citados.
4. Use `tasks.md` para identificar o que foi implementado e o que ficou como exercício.

As specs devem acompanhar o código: se um caminho, porta ou comportamento mudar, atualize também estes arquivos e a constituição.
