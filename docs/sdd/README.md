# Spec-Driven Development (SDD)

A especificação é a fonte de verdade para implementação e validação. Registrar decisões antes de alterar comportamento; manter evidências dos testes e atualizar o estado após cada etapa.

## Artefatos
- [Requisitos originais](../REQUISITOS.md)
- [Especificação funcional](SPEC.md)
- [Plano de implementação](PLAN.md)
- [Modelo de dados e integridade](DATA_MODEL.md)
- [Contratos HTTP e regras de negócio](API_CONTRACTS.md)
- [Contrato de consistência e casos de borda](CONSISTENCY_CONTRACT.md)
- [Contrato posicional da exportação](EXPORT_CONTRACT.md)
- [Etapas detalhadas para execução incremental](IMPLEMENTATION_STAGES.md)
- [Registro de decisões](DECISIONS.md)
- [Diário de desenvolvimento e interações](DEVLOG.md)

## Fluxo
1. Selecionar requisito verificável.
2. Definir critérios de aceite e casos de borda.
3. Registrar decisões e alternativas relevantes.
4. Implementar a menor fatia funcional.
5. Executar testes e registrar resultados reais.
6. Atualizar plano e documentação, sem declarar concluído o que não foi validado.

A documentação não substitui os testes nem o código executável.
