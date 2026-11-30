
# Etapas de implementação orientadas por SDD

Status: planejamento aprovado para execução incremental; nenhuma etapa é considerada concluída sem evidência.

**Contrato obrigatório para todas as etapas:** [CONSISTENCY_CONTRACT.md](CONSISTENCY_CONTRACT.md). O lock consultivo global transacional substitui a estratégia genérica de bloqueio por recurso descrita em documentos anteriores.

## Protocolo de execução para Mayar
- Implementar somente a etapa solicitada, consultando SPEC.md, DECISIONS.md e os requisitos originais.
- Antes de alterar: identificar arquivos afetados e critérios de aceite. Preservar alterações existentes.
- Após alterar: executar testes pertinentes, registrar comandos e resultados no DEVLOG.md, atualizar o estado no PLAN.md e relatar limitações.
- Não avançar automaticamente para a próxima etapa; aguardar revisão e autorização.
- Não usar git reset/clean/checkout/rebase/stash, não executar migrations destrutivas, nem push/deploy sem autorização.
- Conventional Commits em português, pequenos e por responsabilidade, somente após validação.
- Arquivos Go/SQL preferencialmente curtos: planejar divisão após 600 linhas; limite de 750. Não criar camadas/interfaces desnecessárias.
- Critério de pronto: código revisável, teste reproduzível, regra de negócio verificada; build verde isolado não comprova concorrência real.

## Etapa 1 — Infraestrutura e persistência (RF-01, RNF-01)
**Especificação obrigatória:** [DATA_MODEL.md](DATA_MODEL.md). Não improvisar nomes, chaves ou limites sem atualizar a decisão correspondente.
**Escopo:** módulo Go, cmd/api, configuração, pgxpool, Compose PostgreSQL 15+, migrations reversíveis, seed dos seis terminais, garagens, motoristas e veículos; tabelas e constraints.
**Aceite:** subida documentada, migrations em banco isolado, seed idempotente, PK/FK/UNIQUE e CHECKs aplicados; nenhum dado real alterado.
**Não fazer:** endpoints de cadastro, ORM ou abstrações genéricas.

## Etapa 2 — Sincronização e datas (RF-01)
**Especificação obrigatória:** [API_CONTRACTS.md](API_CONTRACTS.md), seção sincronização; cobrir respostas por item, timestamps e atualização de viagem alocada.
**Escopo:** POST /sync/trips, parsing local por timezone IANA de cada terminal, UTC para persistência, external_id único, updated_at como controle de versão, processamento individual do lote.
**Aceite:** reenvio sem duplicação; versão antiga ignorada; versão igual não sobrescreve; erro de item não impede os demais; chegada posterior à partida em UTC; testes entre fusos.
**Cuidado:** atualizações de viagem alocada exigem revalidação atômica da alocação ou rejeição documentada, sem deixar conflitos.

## Etapa 3 — Alocação e cancelamento (RF-02, RF-03)
**Especificação obrigatória:** [API_CONTRACTS.md](API_CONTRACTS.md), alocação/cancelamento; teste com duas conexões PostgreSQL distintas.
**Escopo:** POST /trips/{id}/allocate e /cancel; transações pgx, bloqueios em ordem determinística dos recursos envolvidos, verificação de sobreposição e descanso configurável (8h padrão); substituição atômica; liberação ao cancelar.
**Aceite:** duas requisições concorrentes conflitantes não conseguem ambas alocar; troca inválida preserva alocação anterior; cancelada não aceita alocação; cancelamento mantém histórico.
**Cuidado:** testes reais contra PostgreSQL, não apenas mocks.

## Etapa 4 — Escala diária (RF-04)
**Especificação obrigatória:** [API_CONTRACTS.md](API_CONTRACTS.md), escala diária; validar data local de origem, não data UTC.
**Escopo:** GET /garages/{code}/daily-schedule?date=AAAA-MM-DD; filtrar pela data local da partida no terminal de origem; apresentar chegada no fuso do destino.
**Aceite:** viagem que cruza meia-noite consta apenas no dia local da partida; incluir canceladas, situação e alocação; ordem determinística.

## Etapa 5 — Exportação fixa (RF-05)
**Especificação obrigatória:** [EXPORT_CONTRACT.md](EXPORT_CONTRACT.md), posições inclusivas, preenchimentos e contagens.
**Escopo:** GET /garages/{code}/export?date=AAAA-MM-DD; cabeçalho 1, detalhes 2 ordenados por partida, rodapé 9, conforme posições da página 4 do PDF.
**Aceite:** cada linha tem 80 caracteres ASCII, termina em LF; zeros à esquerda em numéricos, espaços à direita em alfanuméricos; canceladas e pendentes contadas corretamente; excedentes rejeitados sem truncamento silencioso.

## Etapa 6 — Validação e entrega (RNF-02)
**Escopo:** testes unitários e de integração, concorrência real, go test ./..., go vet ./..., instruções de execução, README com decisões, limitações e tempo efetivo.
**Aceite:** registrar resultados efetivamente executados, falhas e pendências sem alegar cobertura não medida; revisar git diff --check e segredos; não publicar sem autorização.

## Ordem de prioridade sob prazo
1. Persistência, sincronização correta e alocação concorrente.
2. Cancelamento, fusos e escala.
3. Exportação fixa e testes de regressão.
4. Polimento documental.
Nenhum requisito omitido deve ser apresentado como implementado; registrar pendências explicitamente.
