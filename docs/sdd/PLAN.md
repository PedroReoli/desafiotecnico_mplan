# Plano de implementação

**Início informado:** 30/11/2026, 13:45 (America/Sao_Paulo).  
**Prazo previsto:** 4 horas; término de referência 17:45.  
**Status:** implementação concluída (Etapas 1 a 6); integração PostgreSQL ao vivo pendente de ambiente com Docker/PostgreSQL.

| Etapa | Objetivo | Validação | Estado |
|---|---|---|---|
| 1 | Estrutura Go, Compose, migrations e seed | `go vet`, `go test`, `go build` aprovados (PostgreSQL ao vivo pendente por ausência de Docker/Postgres local) | Concluída (parcial: sem DB local) |
| 2 | Sincronização e fusos | `TestParseLocalDateTimeStrict_*`, `TestSyncTrips_*` e `go vet` aprovados | Concluída |
| 3 | Alocação e cancelamento | `TestAllocationService_*` e `go vet` aprovados (teste concorrente em Postgres ao vivo pendente de DB) | Concluída (parcial: sem DB local) |
| 4 | Escala diária | `TestGetDailySchedule_TimezonesAndValidation` e `go vet` aprovados | Concluída |
| 5 | Exportação fixa | `TestExportDailySchedule_*` e `go vet` aprovados | Concluída |
| 6 | Testes, documentação e entrega | `go vet ./...`, `go build ./cmd/api` e 16 testes unitários aprovados; teste Postgres pronto via `TEST_DATABASE_URL` | Concluída (parcial: sem DB local) |

**Instruções e critérios de aceite por etapa:** [IMPLEMENTATION_STAGES.md](IMPLEMENTATION_STAGES.md).

**Prioridade:** integridade das regras de negócio, concorrência e fusos antes de melhorias secundárias. Registrar tempos reais e desvios no diário.
