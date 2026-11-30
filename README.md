# API de Escala de Viagens — Mplan

Desafio técnico: serviço de sincronização de viagens e alocação de motoristas e veículos.

> **Estado:** implementação concluída (Etapas 1 a 6). Testes unitários, `go vet` e `go build` aprovados; execução de `docker compose up --build` e do teste de integração PostgreSQL (`TEST_DATABASE_URL`) pendente de ambiente com Docker/PostgreSQL 15+.

## Documentação e rastreabilidade

- [Enunciado completo e layout de exportação](docs/REQUISITOS.md)
- [Fluxo Spec-Driven Development](docs/sdd/README.md)
- [Especificação e critérios de aceite](docs/sdd/SPEC.md)
- [Plano de implementação e cronograma](docs/sdd/PLAN.md)
- [Registro de decisões técnicas](docs/sdd/DECISIONS.md)
- [Diário de desenvolvimento e interações](docs/sdd/DEVLOG.md)
- [Etapas de implementação e critérios de aceite](docs/sdd/IMPLEMENTATION_STAGES.md)
- [Modelo relacional e integridade](docs/sdd/DATA_MODEL.md)
- [Contratos HTTP, concorrência e fusos](docs/sdd/API_CONTRACTS.md)
- [Concorrência, máquina de estados e testes de borda](docs/sdd/CONSISTENCY_CONTRACT.md)
- [Layout completo da exportação](docs/sdd/EXPORT_CONTRACT.md)

**Início informado do desafio:** 30/11/2026 às 13:45 (America/Sao_Paulo). **Prazo de 4 horas:** referência de término às 17:45. O tempo efetivamente gasto será registrado ao final.

### Por que Spec-Driven Development (SDD)?

O **Spec-Driven Development (SDD)** orienta a implementação por especificações claras, critérios de aceite e decisões técnicas registradas antes da escrita do código. Neste projeto, a abordagem permite ao desenvolvedor **manter controle sobre todo o ciclo de desenvolvimento assistido por IA**, rastrear cada requisito até sua implementação e **conferir objetivamente o que a IA produziu**, por meio de revisões e testes. O objetivo é acelerar a entrega sem abrir mão de cautela, clareza e responsabilidade técnica.

## Requisitos
- Go 1.22 ou superior; PostgreSQL 15 ou superior.
- Execução preferencial via Docker Compose.
- Migrations, seeds, testes automatizados e documentação das decisões.

## Funcionalidades previstas
| Método | Rota | Objetivo |
| --- | --- | --- |
| POST | `/sync/trips` | Sincronizar lote de viagens sem duplicar, ignorando versões antigas e isolando erros por item |
| POST | `/trips/{id}/allocate` | Alocar ou substituir motorista e veículo, respeitando conflitos e descanso |
| POST | `/trips/{id}/cancel` | Cancelar viagem, liberar recursos e preservar histórico |
| GET | `/garages/{code}/daily-schedule?date=AAAA-MM-DD` | Listar viagens pela data local da partida |
| GET | `/garages/{code}/export?date=AAAA-MM-DD` | Exportar cabeçalho, detalhes e rodapé com 80 caracteres por linha |

## Modelo de dados mínimo
- **Garagem:** código, nome.
- **Motorista:** matrícula numérica de até 8 dígitos, nome, garagem.
- **Veículo:** prefixo de até 6 caracteres, garagem.
- **Terminal:** código de 3 letras, cidade, fuso IANA.
- **Viagem:** identificador externo, garagem, linha, origem, destino, partida, chegada prevista, situação e versão do legado.
- **Alocação:** vínculo entre viagem, motorista e veículo (modelagem a definir).

Terminais obrigatórios: BSB (America/Sao_Paulo), GYN (America/Sao_Paulo), FOR (America/Fortaleza), CBA (America/Cuiaba), PVH (America/Porto_Velho), MAO (America/Manaus).

## Regras críticas
1. Sincronização idempotente: `external_id` identifica uma viagem; `updated_at` mais antigo não sobrescreve versão recente. Erros por item não interrompem o lote.
2. `departure` é horário local da origem; `arrival` é horário local do destino. Comparações de instantes devem usar UTC.
3. Motorista e veículo não podem ter viagens sobrepostas; descanso configurável do motorista (padrão: 8 horas).
4. Alocação simultânea deve preservar consistência. Substituição deve ser atômica; viagem cancelada não pode ser alocada.
5. Cancelamento libera motorista e veículo sem excluir a viagem.
6. Escala diária considera a data de partida no fuso da origem, inclusive viagens que cruzam a meia-noite.
7. Exportação inclui viagens canceladas, ordena detalhes pela partida e usa `\n` com 80 caracteres exatos por linha; campos numéricos têm zeros à esquerda e alfanuméricos espaços à direita.

## Decisões técnicas propostas (a validar na implementação)
- Go com `net/http` e `pgx`; PostgreSQL com migrations SQL.
- `INSERT ... ON CONFLICT DO UPDATE ... WHERE` para controle atômico de versões.
- Transações e bloqueios em ordem consistente para alocação, substituição e cancelamento.
- Horários armazenados como instantes UTC, preservando referência aos terminais para exibição local.
- Validar limites de largura dos campos exportados; não truncar silenciosamente.

## Casos de teste prioritários
- Reenvio do mesmo lote e chegada de atualização mais antiga.
- Lote misto com itens válidos e inválidos.
- Partida/chegada em fusos diferentes e escala que cruza meia-noite.
- Alocação concorrente do mesmo motorista ou veículo.
- Descanso menor que 8h; substituição de alocação; cancelamento.
- Exportação: 80 caracteres em cada linha, sequência, ordenação e totais do rodapé.

## Execução e testes
Subir banco PostgreSQL 16 + API (migrations e seeds executam automaticamente de forma idempotente na inicialização):
```bash
docker compose up --build
```

Executar validações e testes unitários:
```bash
go vet ./...
go test -count=1 ./...
```

Executar o teste de integração contra PostgreSQL isolado (incluindo concorrência real com duas goroutines):
```bash
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/escala_viagens_test?sslmode=disable" go test -v ./internal/repositories
```

### Limitações e pendências registradas
- Neste host de desenvolvimento não havia Docker nem PostgreSQL instalados localmente; portanto, `TestPostgresIntegration_SyncConcurrentAllocationAndSchedule` foi ignorado via `t.Skip` quando `TEST_DATABASE_URL` não está definido, e `docker compose up --build` não foi executado aqui.
- Lock consultivo global (`pg_advisory_xact_lock(724206, 1)`) prioriza simplicidade e consistência estrita sobre throughput paralelo máximo, conforme `docs/sdd/CONSISTENCY_CONTRACT.md`.

## Decisões para ambiguidades
- Versão com `updated_at` igual: não sobrescrever; payload divergente sinaliza conflito.
- Mudança de horário de viagem alocada: revalidar recursos atomicamente ou rejeitar o item.
- Reativação por versão posterior do legado: permitida apenas quando `updated_at` for estritamente maior; não restaurar alocação automaticamente.
- Horário local inexistente/ambíguo: rejeitar com motivo específico.
- Campos maiores que os limites da exportação: rejeitar na entrada, nunca truncar.

Essas são **decisões complementares**, não regras literais do PDF. Consulte os contratos SDD para detalhes. Registrar ao final o que não foi implementado.

## Tempo gasto
Início em `30/11/2026 13:45` e conclusão da implementação em `30/11/2026 14:21` (aproximadamente 36 minutos, dentro do prazo de 4 horas).

**Fonte:** `desafio-tecnico-pleno-escala-de-viagens.pdf`, 5 páginas. Este README é um plano inicial, não comprovação de funcionalidades entregues.
