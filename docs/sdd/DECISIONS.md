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

## Questões em aberto
- Versões de mesmo timestamp.
- Alteração de horário em viagem alocada.
- Reativação após cancelamento.
- Horários locais inexistentes/ambíguos.
- Política de rejeição de campos excedentes na exportação.

Para cada decisão confirmada, registrar data, motivação, alternativas e testes correspondentes.
