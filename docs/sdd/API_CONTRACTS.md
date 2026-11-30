# Contratos HTTP e regras de domínio — Etapas 2 a 4

**Regra de precedência:** para concorrência, cancelamento local e versões, seguir [CONSISTENCY_CONTRACT.md](CONSISTENCY_CONTRACT.md); ele substitui instruções genéricas de lock abaixo.
**Legenda:** [PDF] exigência explícita das páginas 2–3; [DEC] decisão complementar documentada para remover ambiguidades. Contratos de resposta abaixo são propostas, não respostas prescritas pelo enunciado.

## Convenções [DEC]
JSON UTF-8, Content-Type application/json; `id` na URL é ID interno numérico. Erros estruturados `{"error":{"code":"...","message":"...","details":{}}}`; sem vazar SQL ou segredos. 400 JSON inválido, 404 recurso inexistente, 409 conflito de negócio, 422 campo inválido, 500 erro inesperado. `context.Context` e timeout para operações DB. Respostas e logs não contêm dados sensíveis.

## POST /sync/trips — RF-01 [PDF]
Request: objeto `trips` array; cada item contém `external_id`, `garage_code`, `line_code`, `origin`, `destination`, `departure`, `arrival`, `status` e `updated_at`, conforme exemplo literal em `docs/REQUISITOS.md`. `departure` é relógio local do terminal de origem, `arrival` do destino, sem offset; `updated_at` é instante com offset explícito.

[DEC] Rejeitar campos obrigatórios ausentes, referências inexistentes, formato inválido, datas inexistentes/ambíguas, chegada não posterior em UTC, tamanho além do layout exportável, `status` fora de scheduled/cancelled. O lote JSON malformado falha integralmente; itens semanticamente inválidos falham individualmente. Cada item é transação isolada, processada em ordem do array.

[PDF] Reenvio não duplica; `updated_at` menor não sobrescreve mais recente; item inválido não bloqueia os demais. [DEC] `updated_at` igual e payload igual => unchanged; igual e payload divergente => conflito de versão sem sobrescrita; menor => ignored_stale. Versão mais nova atualiza os campos autorizados. Cancelamento recebido do legado libera alocação. Atualização de horários de viagem alocada exige bloquear e revalidar recursos; se conflito, rejeitar somente aquele item.

[DEC] Resposta HTTP 200 para lote válido estruturalmente, mesmo com erros individuais:
```json
{"results":[{"index":0,"external_id":"V20261201001","outcome":"created","trip_id":1}],"summary":{"created":1,"updated":0,"unchanged":0,"ignored_stale":0,"failed":0}}
```
`outcome`: created, updated, unchanged, ignored_stale ou failed; falha inclui `error.code` e `error.message`. Um mesmo `external_id` repetido no lote segue ordem de processamento e versão.

## POST /trips/{id}/allocate — RF-02 [PDF]
Request `{"driver_registration":"12345","vehicle_prefix":"40512"}`. [PDF] impedir motorista ou veículo em viagens sobrepostas, descanso configurável (8h padrão) para motorista, concorrência simultânea, substituição da alocação anterior, recusar canceladas.

[DEC] Exigir ambos os campos e recursos da mesma garagem; 404 para viagem ou recurso ausente; 409 para cancelada/conflito. Intervalos `[departure_at, arrival_at)` em UTC. Veículo só exige ausência de sobreposição, sem descanso. Para motorista, impedir outra viagem que comece antes de `arrival_at + rest` ou termine depois de `departure_at - rest`; conferir os dois lados. A igualdade exata com o descanso mínimo é permitida.

**Transação [DEC]:** BEGIN; bloquear viagem alvo; bloquear linhas de motorista e veículo envolvidos (novos e antigos) em ordem global estável; ler alocações ativas de viagens distintas; validar conflito/descanso; atualizar os dois vínculos juntos; COMMIT. Para evitar deadlocks, definir e respeitar ordem global de bloqueios entre operações, inclusive sincronização e cancelamento. Em erro, rollback e manter alocação anterior. Testar corrida com duas conexões reais.

[DEC] Resposta 200 com `trip_id`, `driver_registration`, `vehicle_prefix`, `status:"allocated"`; repetição idêntica é idempotente.

## POST /trips/{id}/cancel — RF-03 [PDF]
[PDF] marcar cancelada, liberar recursos, preservar viagem. [DEC] Transação com bloqueios consistentes, status `cancelled`, vínculos NULL; repetir cancelamento é idempotente e retorna 200; não apagar registro. O endpoint local não altera `source_updated_at`, reservado ao controle de versão do legado; a política de reativação por sincronização posterior está em ADR.

## GET /garages/{code}/daily-schedule?date=AAAA-MM-DD — RF-04 [PDF]
[PDF] filtrar viagens da garagem cuja partida cai na data civil local do terminal de origem; viagem atravessando meia-noite pertence ao dia da partida; apresentar partida local da origem, chegada local do destino, situação e alocação se existir.

[DEC] Validar data estrita AAAA-MM-DD, garagem existente, ordenar por instante UTC de partida e external_id; incluir canceladas. Para cada viagem retornar ID interno, external_id, line_code, origin, destination, departure, arrival (formato local sem offset, como legado), status, driver_registration/vehicle_prefix nullable e timezone de cada terminal, para remover ambiguidade. Consulta deve usar conversão do instante UTC para timezone IANA da origem antes de comparar data, nunca filtrar apenas por data UTC.

## Invariantes compartilhadas
- Viagem cancelada não recebe alocação.
- Sincronização, alocação e cancelamento respeitam uma mesma política de bloqueios.
- Atualização inválida não altera versão nem vínculos persistidos.
- Todas as validações são reexecutadas dentro da transação antes de gravar.
