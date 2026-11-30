# Diário de desenvolvimento e interações

Registro cronológico das decisões, solicitações, implementações e verificações. Este arquivo não é um changelog de releases: serve para rastrear o raciocínio e as evidências de desenvolvimento, inclusive interações com assistentes de IA quando utilizadas.

## 2026-11-30
**13:45 — Início do desafio (horário informado pelo responsável).**

- Repositório definido em `F:\Projetos\ProcessosSeletivos\desafiotecnico_mplan`.
- Requisitos do PDF organizados em `docs/REQUISITOS.md`.
- Criada estrutura SDD com especificação, plano, decisões e diário.
- Etapas de implementação e testes: ainda não verificadas.

### 2026-11-30 14:15 — Etapa 1: Infraestrutura e persistência
- **Objetivo:** criar estrutura Go (`cmd/api`, `internal/config`, `internal/database`, `internal/domain`), Docker Compose, Dockerfile, `.env.example`, migrations reversíveis e seed idempotente.
- **Contexto / solicitação:** execução orientada por SDD com micro commits por etapa.
- **Decisão e justificativa:** PostgreSQL 16-alpine no `compose.yaml`, `pgxpool` com `lock_timeout` e `statement_timeout`, lock consultivo global (`pg_advisory_xact_lock(724206, 1)`) conforme `CONSISTENCY_CONTRACT.md`, e `tzdata` incluído no `Dockerfile` para suportar fusos IANA.
- **Arquivos modificados:** `go.mod`, `go.sum`, `.env.example`, `compose.yaml`, `Dockerfile`, `migrations/0001_init.up.sql`, `migrations/0001_init.down.sql`, `seeds/0001_seed.sql`, `internal/config/config.go`, `internal/config/config_test.go`, `internal/database/postgres.go`, `internal/domain/models.go`, `internal/domain/errors.go`, `cmd/api/main.go`.
- **Comandos e testes executados:** `go mod tidy`, `go vet ./...`, `go test -v ./...`, `go build ./cmd/api`.
- **Resultado observado:** `TestLoadConfigDefaultsAndValidation` aprovado (`0.580s`); `go vet` e `go build` sem erros. Docker/PostgreSQL não disponíveis neste host Windows para subir o container nesta etapa.
- **Pendências / próximo passo:** validar `docker compose up --build` em ambiente com Docker e avançar para a Etapa 2 (Sincronização e datas).

### 2026-11-30 14:17 — Etapa 2: Sincronização e datas
- **Objetivo:** implementar `POST /sync/trips`, parsing estrito de horários locais nos fusos IANA, comparação em UTC, hash canônico do payload legado e isolamento transacional por item.
- **Decisão e justificativa:** separação entre status operacional local e `source_payload_hash` para evitar reativação indevida ou falso conflito após cancelamento local; revalidação atômica da alocação quando versão mais nova altera horários ou garagem.
- **Arquivos modificados:** `internal/domain/timezone.go`, `internal/domain/timezone_test.go`, `internal/domain/validation.go`, `internal/domain/schedule_rules.go`, `internal/domain/schedule_rules_test.go`, `internal/repositories/trip_repository.go`, `internal/services/sync_service.go`, `internal/services/sync_service_test.go`, `internal/handlers/http_helpers.go`, `internal/handlers/sync_handler.go`, `cmd/api/main.go`.
- **Comandos e testes executados:** `go vet ./...`, `go test -v ./...`.
- **Resultado observado:** todos os testes unitários em `internal/domain` (`0.538s`) e `internal/services` (`0.583s`) aprovados.
- **Pendências / próximo passo:** avançar para Etapa 3 (Alocação e cancelamento).

### 2026-11-30 14:18 — Etapa 3: Alocação e cancelamento
- **Objetivo:** implementar `POST /trips/{id}/allocate` e `POST /trips/{id}/cancel` com serialização transacional, validação de conflito de horário, descanso mínimo configurável (8h padrão), substituição atômica e preservação de histórico.
- **Decisão e justificativa:** validação de pertencimento de motorista e veículo à garagem da viagem; idempotência na alocação repetida com mesmos recursos e no cancelamento repetido; rollback automático em qualquer falha preserva alocação anterior.
- **Arquivos modificados:** `internal/repositories/trip_repository.go`, `internal/services/allocation_service.go`, `internal/services/allocation_service_test.go`, `internal/handlers/trip_handler.go`, `cmd/api/main.go`.
- **Comandos e testes executados:** `go vet ./...`, `go test -v ./...`.
- **Resultado observado:** `TestAllocationService_RestReplacementAndCancel` e `TestAllocationService_ConcurrentSameResource` aprovados (`0.714s`).
- **Pendências / próximo passo:** avançar para Etapa 4 (Escala diária).

### 2026-11-30 14:19 — Etapa 4: Escala diária
- **Objetivo:** implementar `GET /garages/{code}/daily-schedule?date=AAAA-MM-DD` filtrando pela data civil local da partida no fuso IANA da origem e exibindo horários locais nos fusos corretos.
- **Decisão e justificativa:** leitura em transação `REPEATABLE READ READ ONLY` compartilhada com a futura exportação, ordenação determinística por `departure_at ASC, external_id ASC`.
- **Arquivos modificados:** `internal/domain/models.go`, `internal/repositories/trip_repository.go`, `internal/services/schedule_service.go`, `internal/services/schedule_service_test.go`, `internal/handlers/garage_handler.go`, `cmd/api/main.go`.
- **Comandos e testes executados:** `go vet ./...`, `go test -v ./...`.
- **Resultado observado:** `TestGetDailySchedule_TimezonesAndValidation` aprovado (`0.606s`).
- **Pendências / próximo passo:** avançar para Etapa 5 (Exportação fixa).

### 2026-11-30 14:20 — Etapa 5: Exportação fixa
- **Objetivo:** implementar `GET /garages/{code}/export?date=AAAA-MM-DD` com cabeçalho tipo 1, detalhes tipo 2 ordenados por partida, rodapé tipo 9, 80 bytes ASCII por linha terminados em LF.
- **Decisão e justificativa:** geração integral em `bytes.Buffer` antes de escrever a resposta HTTP; validação estrita de largura e caracteres ASCII sem truncamento silencioso; reutilização da mesma consulta `REPEATABLE READ READ ONLY` da escala diária.
- **Arquivos modificados:** `internal/services/export_service.go`, `internal/services/export_service_test.go`, `internal/handlers/garage_handler.go`, `cmd/api/main.go`.
- **Comandos e testes executados:** `go vet ./...`, `go test -v ./...`.
- **Resultado observado:** `TestExportDailySchedule_LayoutCountsAndEmpty` e `TestExportDailySchedule_RejectsOverflowAndNonASCII` aprovados (`0.771s`).
- **Pendências / próximo passo:** avançar para Etapa 6 (Validação, testes de integração/HTTP e entrega).

### 2026-11-30 14:21 — Etapa 6: Validação e entrega
- **Objetivo:** adicionar testes HTTP de handlers, teste de integração PostgreSQL (condicional a `TEST_DATABASE_URL`), atualizar `README.md`, `SPEC.md` e `PLAN.md` com evidências reais e limitações.
- **Arquivos modificados:** `internal/handlers/handlers_test.go`, `internal/repositories/integration_test.go`, `README.md`, `docs/sdd/SPEC.md`, `docs/sdd/PLAN.md`, `docs/sdd/DEVLOG.md`.
- **Comandos e testes executados:** `go vet ./...`, `go test -count=1 -v ./...`, `go build ./cmd/api`.
- **Resultado observado:** 16 testes unitários aprovados (`config`, `domain`, `handlers`, `services`), `go vet` e `go build` sem erros; `TestPostgresIntegration_SyncConcurrentAllocationAndSchedule` ignorado (`SKIP`) por ausência de `TEST_DATABASE_URL`/PostgreSQL neste host.
- **Pendências:** executar `docker compose up --build` e `TEST_DATABASE_URL=... go test -v ./internal/repositories` em ambiente com Docker/PostgreSQL 15+.

## Modelo para novas entradas
### AAAA-MM-DD HH:MM — Etapa
- **Objetivo:**
- **Contexto / solicitação:**
- **Decisão e justificativa:**
- **Arquivos modificados:**
- **Comandos e testes executados:**
- **Resultado observado:**
- **Pendências / próximo passo:**

Não registrar testes como aprovados sem execução nem atribuir decisões inexistentes.
