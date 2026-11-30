# Plano de implementação

**Início informado:** 30/11/2026, 13:45 (America/Sao_Paulo).  
**Prazo previsto:** 4 horas; término de referência 17:45.  
**Status:** planejamento; execução ainda não verificada.

| Etapa | Objetivo | Validação | Estado |
|---|---|---|---|
| 1 | Estrutura Go, Compose, migrations e seed | Banco inicia e tabelas/terminais existem | Pendente |
| 2 | Sincronização e fusos | Idempotência, versões e lote parcial | Pendente |
| 3 | Alocação e cancelamento | Concorrência, descanso e histórico | Pendente |
| 4 | Escala e exportação | Data local e 80 caracteres por linha | Pendente |
| 5 | Testes, documentação e entrega | Comandos reproduzíveis e limitações documentadas | Pendente |

**Prioridade:** integridade das regras de negócio, concorrência e fusos antes de melhorias secundárias. Registrar tempos reais e desvios no diário.
