# API de Escala de Viagens — Mplan

Desafio técnico: serviço de sincronização de viagens e alocação de motoristas e veículos.

> **Estado:** implementação das seis etapas concluída. Validação externa reportada em 30/11/2026: compilação, `go vet`, suíte Go com PostgreSQL 16 real, build da imagem Docker e testes HTTP ponta a ponta aprovados. O fluxo de validação automatizada com Docker Compose também foi aprovado na VPS: 17 testes PASS, 0 FAIL e 0 SKIP. Os cenários avaliados estão detalhados abaixo.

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
- **Alocação:** vínculo entre viagem, motorista e veículo, conforme modelo implementado e descrito em `docs/sdd/DATA_MODEL.md`.

Terminais obrigatórios: BSB (America/Sao_Paulo), GYN (America/Sao_Paulo), FOR (America/Fortaleza), CBA (America/Cuiaba), PVH (America/Porto_Velho), MAO (America/Manaus).

## Regras críticas
1. Sincronização idempotente: `external_id` identifica uma viagem; `updated_at` mais antigo não sobrescreve versão recente. Erros por item não interrompem o lote.
2. `departure` é horário local da origem; `arrival` é horário local do destino. Comparações de instantes devem usar UTC.
3. Motorista e veículo não podem ter viagens sobrepostas; descanso configurável do motorista (padrão: 8 horas).
4. Alocação simultânea deve preservar consistência. Substituição deve ser atômica; viagem cancelada não pode ser alocada.
5. Cancelamento libera motorista e veículo sem excluir a viagem.
6. Escala diária considera a data de partida no fuso da origem, inclusive viagens que cruzam a meia-noite.
7. Exportação inclui viagens canceladas, ordena detalhes pela partida e usa `\n` com 80 caracteres exatos por linha; campos numéricos têm zeros à esquerda e alfanuméricos espaços à direita.

## Decisões técnicas de implementação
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

### Validação completa com um único comando

**Pré-requisito: Docker com Docker Compose.** Não é necessário instalar Go, Node.js ou PostgreSQL no computador do avaliador.

```bash
docker compose -f compose.test.yaml up --abort-on-container-exit --exit-code-from tests
```

Esse comando inicia PostgreSQL 16 em ambiente de teste isolado, espera o banco ficar pronto e executa `go mod download`, `go build ./...`, `go vet ./...` e `go test -count=1 -v ./...` (incluindo integração real). O código de saída reflete o resultado do serviço de testes. O banco usa armazenamento temporário em memória; o arquivo de testes não publica portas no host. A primeira execução requer internet para baixar imagens e dependências.

**Limpeza dos recursos de teste (após executar):**

```bash
docker compose -f compose.test.yaml down --remove-orphans
```

**Comando validado na VPS em 30/11/2026:** execução ponta a ponta aprovada no commit `87af005`, com código de saída `0`, 17 testes aprovados, nenhuma falha e nenhum teste ignorado. O ambiente de teste foi removido ao final, conforme relatório do executor.

### Experimento de implantação em VPS própria

Para verificar também a **facilidade de implantação e reprodução do repositório fora do computador de desenvolvimento**, o projeto foi clonado e validado em uma VPS própria, em ambiente Docker temporário e isolado. A execução utilizou PostgreSQL 16 real e a imagem Go oficial, verificando compilação, análise estática, testes unitários e de integração, inicialização da API, migrations, seeds e endpoints HTTP. Conforme relatório do executor, não houve alterações nos serviços de produção, e os recursos temporários foram removidos. Na validação final, o executor também verificou a remoção dos containers, da rede e do diretório temporário do projeto de testes. O experimento confirmou a execução em ambiente externo, inclusive pelo comando único documentado acima.

### Inicialização da aplicação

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

### Evidências de validação na VPS (30/11/2026)

Os resultados abaixo foram **informados pelo executor remoto**, a partir de ambiente temporário com `golang:1.26-alpine` e `postgres:16-alpine`, usando `TEST_DATABASE_URL` para banco isolado. Não são medições reproduzidas no computador Windows.

| Verificação | Resultado informado | Evidência resumida |
| --- | --- | --- |
| `go build ./...` | PASS | `BUILD_EXIT=0` |
| `go vet ./...` | PASS | `VET_EXIT=0` |
| `go test -v -count=1 ./...` | PASS | `TEST_EXIT=0`; 17 testes reportados (16 unitários + 1 integração), nenhum `SKIP` |
| Integração PostgreSQL | PASS | `TestPostgresIntegration_SyncConcurrentAllocationAndSchedule` em 0,21 s; duas goroutines: um sucesso e um conflito |
| Build da imagem Docker | PASS | Build multi-stage concluído |
| Inicialização da API | PASS | `/healthz` HTTP 200; migrations e seeds aplicados |
| Sincronização e idempotência E2E | PASS | Primeiro lote: 2 criadas; reenvio: 2 inalteradas |
| Alocação e descanso E2E | PASS | Alocação HTTP 200; descanso inferior a 8 h HTTP 409 |
| Escala diária e fusos | PASS | Consulta por data local retornou HTTP 200 |
| Exportação | PASS | Três registros ASCII, 80 bytes por linha |
| Cancelamento e liberação | PASS | Cancelamento HTTP 200; recurso liberado e realocado |

**Escopo e limites:** os testes E2E cobrem os exemplos executados, não todas as combinações possíveis. Conforme relatório remoto, os recursos temporários foram removidos após a execução inicial; a validação final do Compose também confirmou a remoção de seus containers, rede e diretório temporário. O `docker compose up --build` padrão não foi executado no host Windows; na VPS foi testado o build da imagem oficial e o startup da API em contêiner isolado. O Compose padrão publica as portas 5432 e 8080: use-o apenas em ambiente local ou confiável, sem expô-las na internet.

### Decisões de arquitetura e evolução
- **Consistência em operações concorrentes:** o PostgreSQL utiliza `pg_advisory_xact_lock(724206, 1)` para serializar alterações críticas e evitar conflitos entre operações simultâneas. É uma escolha consciente para priorizar integridade transacional e simplicidade dentro do escopo do desafio; em cargas elevadas, uma evolução possível seria adotar bloqueios mais granulares. Detalhes em `docs/sdd/CONSISTENCY_CONTRACT.md`.
- **Qualidade e cobertura:** a validação final executou 17 testes automatizados com PostgreSQL real (17 PASS, 0 FAIL, 0 SKIP), além de verificações HTTP ponta a ponta anteriores. A suíte cobre sincronização, concorrência, descanso, cancelamento, fusos e exportação. Como evolução natural, podem ser adicionados cenários mais combinatórios e de carga; isso não representa falha identificada na execução atual.

## Decisões para ambiguidades
- Versão com `updated_at` igual: não sobrescrever; payload divergente sinaliza conflito.
- Mudança de horário de viagem alocada: revalidar recursos atomicamente ou rejeitar o item.
- Reativação por versão posterior do legado: permitida apenas quando `updated_at` for estritamente maior; não restaurar alocação automaticamente.
- Horário local inexistente/ambíguo: rejeitar com motivo específico.
- Campos maiores que os limites da exportação: rejeitar na entrada, nunca truncar.

Essas são **decisões complementares**, não regras literais do PDF. Consulte os contratos SDD para detalhes. Registrar ao final o que não foi implementado.

## Tempo gasto e linha do tempo

**Período de desenvolvimento:** 30/11/2026, das **13:45 às 14:21** (aproximadamente **36 minutos**), dentro do limite de quatro horas. Os horários intermediários são marcos aproximados, baseados no histórico de commits Git; não representam medição individual de cada atividade.

| Horário (BRT) | Fase | Atividades e entregas |
| --- | --- | --- |
| **13:45–13:56** | Análise e organização inicial | Leitura e organização dos requisitos do desafio, estruturação do repositório, orientações para o agente e documentação inicial. Os primeiros registros ocorreram entre 13:44 e 13:55. |
| **13:56–14:10** | Especificação orientada por documentos (SDD) | Definição de requisitos e critérios de aceite, contratos HTTP, regras de consistência e concorrência, modelo de dados, layout da exportação, decisões técnicas e plano de implementação. Marco: commit `c94dc35` às 14:10. |
| **14:10–14:16** | Infraestrutura e persistência | Estrutura Go, Docker Compose, migrations e seeds iniciais. Marco: commit `6f5d31c` às 14:15. |
| **14:16–14:19** | Regras de negócio e sincronização | Sincronização idempotente, validação de fusos IANA, alocação atômica, restrições de descanso, cancelamento e consulta de escala diária. Marcos: commits `15c00fd`, `7b73bbb` e `005bdf0`. |
| **14:19–14:20** | Exportação | Implementação da saída posicional, com linhas de 80 caracteres, ordenação e totalização. Marco: commit `4021408` às 14:20. |
| **14:20–14:21** | Testes e documentação de validação | Inclusão de testes HTTP e de integração PostgreSQL, além da atualização da documentação. Marco: commit `0095898` às 14:21. |

### Validação e conferência

- **Durante a implementação:** foram reportados resultados aprovados para `go vet ./...`, `go build ./cmd/api` e testes unitários (`go test -count=1 -v ./...`). Esses resultados são registros da execução informada, não evidência de testes PostgreSQL concluídos.
- **Integração PostgreSQL:** inicialmente `SKIP` no Windows por ausência de `TEST_DATABASE_URL`; posteriormente reportada como **PASS** na VPS com PostgreSQL 16 isolado, sem testes ignorados.
- **Conferência posterior:** o histórico Git permite identificar os marcos de implementação, mas não fornece um horário confiável de início e fim para uma sessão adicional de auditoria ou testes em VPS. Esse período deve ser acrescentado quando houver execução e evidências efetivas, sem misturá-lo aos 36 minutos de implementação.

**Situação:** implementação versionada até 14:21; validações externas posteriores aprovaram os testes com PostgreSQL real e o fluxo de comando único Docker Compose (17 PASS, 0 FAIL, 0 SKIP). O período de validação não integra os 36 minutos de implementação.

**Fonte dos requisitos:** `desafio-tecnico-pleno-escala-de-viagens.pdf`, 5 páginas. **Fonte das evidências de execução:** relatório de validação externa da VPS de 30/11/2026.
