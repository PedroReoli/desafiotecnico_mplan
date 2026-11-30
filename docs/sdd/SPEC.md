# Especificação funcional — versão inicial

Fonte: [requisitos do desafio](../REQUISITOS.md). Especificações detalhadas: [modelo de dados](DATA_MODEL.md), [contratos HTTP](API_CONTRACTS.md), [exportação](EXPORT_CONTRACT.md), [etapas](IMPLEMENTATION_STAGES.md). **[PDF]** é exigência do enunciado; **[DEC]** é decisão de projeto. Todos os estados abaixo referem-se à implementação, ainda pendente.

| ID | Requisito | Critério de aceite | Estado |
|---|---|---|---|
| RF-01 | Sincronizar viagens | Reenvio não duplica, versão antiga não substitui nova e erro por item é reportado | Implementado (testes unitários aprovados; Postgres ao vivo pendente) |
| RF-02 | Alocar recursos | Impedir conflitos de motorista/veículo, exigir descanso e preservar atomicidade sob concorrência | Implementado (testes unitários aprovados; Postgres ao vivo pendente) |
| RF-03 | Cancelar viagem | Libera recursos e preserva histórico | Implementado (testes unitários aprovados; Postgres ao vivo pendente) |
| RF-04 | Consultar escala diária | Data local da origem e exibição dos horários nos fusos corretos | Implementado (testes unitários aprovados; Postgres ao vivo pendente) |
| RF-05 | Exportar largura fixa | Cabeçalho, detalhes e rodapé com exatamente 80 caracteres e campos conforme layout | Implementado (testes unitários aprovados) |
| RNF-01 | Banco e execução | Go 1.22+, PostgreSQL 15+, migrations e seeds | Implementado (`compose.yaml` e SQL prontos; subida pendente de Docker) |
| RNF-02 | Qualidade | Testes automatizados para cenários críticos | Implementado (`go vet`, `go build` e 16 testes unitários aprovados; integração Postgres pronta via `TEST_DATABASE_URL`) |

## Invariantes
- Uma viagem é identificada unicamente pelo identificador externo.
- Recursos não são compartilhados em intervalos conflitantes.
- Descanso mínimo padrão de motorista é 8 horas.
- Cancelamento impede novas alocações.
- Instantes devem ser comparados em base temporal uniforme.
- A exportação preserva exatamente os comprimentos e preenchimentos exigidos.

## Casos de borda
- Lote repetido, atualização fora de ordem e lote parcialmente inválido.
- Solicitações concorrentes para mesmo motorista ou veículo.
- Substituição de alocação que falha durante validação.
- Viagens com chegada no dia seguinte e terminais em fusos distintos.
- Campos de exportação sem alocação, cancelados e valores maiores que a largura disponível.

Critérios adicionais que não estejam no enunciado devem ser registrados como decisões de projeto.
