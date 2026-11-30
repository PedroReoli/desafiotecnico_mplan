# Registro de decisões técnicas (ADR)

As decisões abaixo são propostas iniciais, sujeitas a revisão durante implementação.

## ADR-001 — Persistência e consistência
**Status:** Proposta.  
**Contexto:** alocações simultâneas não podem produzir conflito.  
**Direção proposta:** transações PostgreSQL, bloqueios consistentes por recurso e validações dentro da mesma transação.  
**Alternativa:** somente validação prévia sem bloqueios, rejeitada por permitir condições de corrida.  
**Validação necessária:** teste concorrente com duas requisições conflitantes.

## ADR-002 — Datas e fusos
**Status:** Proposta.  
**Contexto:** origem e destino podem usar fusos distintos.  
**Direção proposta:** interpretar horários locais nos fusos IANA dos terminais, comparar instantes em UTC e formatar nos fusos exigidos na resposta.  
**Validação necessária:** teste de diferença de fusos e passagem da meia-noite.

## ADR-003 — Sincronização idempotente
**Status:** Proposta.  
**Direção proposta:** chave única em `external_id` e UPSERT condicional a `updated_at` mais recente, com isolamento dos erros por item.  
**Validação necessária:** reenvio, versão antiga e lote parcialmente inválido.

## ADR-004 — Escopo e simplicidade
**Status:** Proposta.  
**Direção proposta:** Go padrão + pgx + SQL migrations + Docker Compose; priorizar legibilidade e requisitos antes de abstrações.  
**Validação necessária:** execução reproduzível e testes automatizados.

## ADR-005 — Organização arquitetural
**Status:** Aceita em 30/11/2026 (decisão confirmada pelo responsável).  
**Contexto:** API Go com prazo de quatro horas, avaliada por legibilidade, regras de negócio e testes.  
**Decisão:** arquitetura em camadas simplificada, com `cmd/api` para inicialização e `internal/domain`, `internal/handlers`, `internal/services`, `internal/repositories` e `internal/config` para responsabilidades separadas; migrations, seeds e documentação em diretórios próprios. Fluxo principal: Handler → Service → Repository → PostgreSQL.  
**Justificativa:** permitir que avaliadores acompanhem facilmente entrada HTTP, regras, transações e persistência sem abstrações desnecessárias.  
**Alternativas consideradas:** organização por funcionalidades e Clean Architecture completa. A primeira é válida, mas não foi escolhida; a segunda adicionaria complexidade incompatível com o prazo.  
**Critérios de verificação:** handlers sem SQL ou regras de alocação; serviços independentes do transporte HTTP; repositórios responsáveis pelo acesso ao banco; testes próximos aos pacotes correspondentes.  
**Padrões associados (a confirmar individualmente):** arquivos pequenos, responsabilidade única, Conventional Commits e evidências de testes.  

## ADR-006 — Acesso ao PostgreSQL
**Status:** Aceita em 30/11/2026 (decisão confirmada pelo responsável).  
**Decisão:** utilizar `pgx` com SQL explícito, sem ORM.  
**Motivação:** manter consultas, transações e bloqueios visíveis e auditáveis, especialmente nas alocações concorrentes.  
**Responsabilidades:** repositórios encapsulam SQL; serviços coordenam casos de uso; handlers não acessam o banco diretamente.  
**Critérios de verificação:** queries parametrizadas, transações com commit/rollback corretos, testes de concorrência em PostgreSQL isolado e revisão dos planos de bloqueio.  
**Observação:** a estratégia específica de bloqueios e migrations será decidida nas próximas etapas do SDD.  

## Ambiguidades resolvidas para a especificação
- Mesmo `updated_at`: não sobrescrever; divergência gera conflito de versão.
- Alteração de horário com alocação: revalidar atomicamente, ou rejeitar atualização.
- Reativação após cancelamento: somente versão posterior do legado pode mudar para `scheduled`, sem restaurar alocação anterior.
- Horários locais ambíguos ou inexistentes: rejeitar com erro por item.
- Valores não representáveis no arquivo de 80 colunas: rejeitar sem truncar.

**Detalhamento normativo:** [modelo](DATA_MODEL.md), [contratos HTTP](API_CONTRACTS.md), [exportação](EXPORT_CONTRACT.md). Essas regras complementam o PDF e dependem de validação na implementação.

## ADR-007 — Modelo relacional e integridade
**Status:** Diretriz adotada para o planejamento em 30/11/2026; implementação pendente.
**Decisão:** PostgreSQL 15+, migrations SQL explícitas, chaves e FKs para garagens, motoristas, veículos, terminais e viagens; external_id UNIQUE; matrículas e prefixos como texto para preservar zeros à esquerda; CHECKs de status, tamanho e intervalo temporal; alocação atual ligada à viagem, com motorista e veículo opcionais em conjunto.
**Justificativa:** impedir inconsistências e manter rastreabilidade. Sem endpoints de cadastro, usar seed idempotente.

## ADR-008 — Concorrência e substituição
**Revisão posterior:** para o prazo do desafio, adotada serialização de todas as mutações via `pg_advisory_xact_lock(724206,1)` obtido no início de cada transação; consultar [CONSISTENCY_CONTRACT.md](CONSISTENCY_CONTRACT.md). A proposta inicial de locks por recurso permanece apenas como alternativa considerada, não como implementação a seguir.
**Status:** Diretriz adotada para o planejamento; validação pendente.
**Decisão vigente:** serializar todas as mutações de viagem com lock consultivo transacional global obtido antes de ler estado mutável; validar conflitos na transação, gravar atomicamente e fazer rollback em erro. Intervalos semiabertos e descanso de 8h padrão em ambos os sentidos. **Alternativa não adotada nesta entrega:** bloqueios ordenados por recurso, por complexidade adicional e maior risco de erro sob prazo.
**Alternativa rejeitada:** SELECT de disponibilidade sem bloqueio. **Teste obrigatório:** duas conexões PostgreSQL concorrentes tentando o mesmo motorista ou veículo.

## ADR-009 — Sincronização e atualização de viagens
**Status:** Diretriz adotada para o planejamento; validação pendente.
**Decisão:** UNIQUE external_id; UPSERT condicionado a updated_at estritamente maior; timestamp igual mantém a versão existente (inclusive se payload divergir, com registro de conflito de versão); cada item do lote em transação isolada; retorno por item com resultado/erro. Cancelamento por sync remove a alocação na mesma transação. Mudança de horário em viagem alocada exige revalidar recursos sob bloqueio; se inválida, rejeitar a atualização do item sem alterar o estado.
**Justificativa:** idempotência, monotonicidade de versões e consistência.

## ADR-010 — Datas, horário local e escala
**Status:** Diretriz adotada para o planejamento; validação pendente.
**Decisão:** interpretar departure no fuso IANA da origem e arrival no do destino, armazenar instantes UTC; updated_at exige timestamp com offset explícito; rejeitar horários locais inexistentes ou ambíguos, evitando conversões silenciosas; chegada deve ser posterior à partida. Escala diária filtra pela data civil da partida no fuso da origem, não pela data UTC.
**Teste obrigatório:** CBA/GYN, cruzamento da meia-noite e casos de horário ambíguo/inexistente.

## ADR-011 — Exportação determinística
**Status:** Diretriz adotada para o planejamento; validação pendente.
**Decisão:** gerar cabeçalho/detalhes/rodapé com offsets e tamanhos exatos da página 4 do PDF; somente caracteres ASCII para assegurar 80 bytes = 80 caracteres; recusar valores maiores que o campo; ordenar por instante de partida e external_id como desempate; incluir canceladas. Contagens do rodapé derivam dos detalhes efetivamente exportados.
**Teste obrigatório:** largura 80 por linha, LF, preenchimentos, limites, estados e arquivo sem viagens.

## ADR-012 — Qualidade, escopo e entrega
**Status:** Diretriz adotada para o planejamento; validação pendente.
**Decisão:** etapas pequenas com critérios de aceite e testes antes de avançar; pgx e SQL parametrizado, handlers sem SQL, services com regras, repositories com persistência; banco de teste isolado, Compose e README reproduzíveis; Conventional Commits em português. Nenhum push ou deploy automático. Registrar evidências reais e pendências.
**Plano:** [etapas de implementação](IMPLEMENTATION_STAGES.md).
