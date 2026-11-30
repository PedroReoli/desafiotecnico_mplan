# Contrato definitivo de consistência e casos de borda
Status: decisão de projeto para implementação, ainda não validada em execução. Complementa DATA_MODEL.md, API_CONTRACTS.md e ADR-007 a ADR-012. Em caso de conflito entre documentos internos, este contrato prevalece; o PDF prevalece sobre todos.

## 1. Estratégia transacional única (DEC)
Para o escopo e prazo de quatro horas, adotar **serialização global de todas as mutações de viagens** via lock consultivo transacional PostgreSQL. É uma escolha deliberada de simplicidade/correção, não de throughput máximo.

- Cada item de `POST /sync/trips`, cada `allocate` e cada `cancel` inicia transação no PostgreSQL e obtém, **antes de qualquer SELECT de estado mutável**, `SELECT pg_advisory_xact_lock(724206, 1)`.
- Todos os caminhos que modificam viagens ou seus vínculos devem usar o mesmo par de chaves, a mesma conexão/tx e o mesmo lock. Proibido fazer leitura de disponibilidade antes do lock e depois reutilizá-la.
- Após obter o lock, ler o estado atual e validar regras, então executar INSERT/UPDATE e COMMIT. Em falha: ROLLBACK. O lock é liberado automaticamente no fim da transação, inclusive em rollback e queda da conexão.
- `READ COMMITTED` é suficiente sob essa disciplina porque todas as mutações concorrentes relevantes obedecem ao lock único. Migrations e seeds não devem rodar concorrentemente com a API; documentar como pré-requisito operacional.
- Não misturar com uma segunda ordem de bloqueios de recursos: `FOR UPDATE` da viagem pode ser usado após o lock global, mas não é necessário para serializar mutações participantes.
- Estabelecer `lock_timeout` e `statement_timeout` por configuração; timeout => falha transitória sem gravação parcial, nunca tratar como sucesso.
- Escalabilidade: lock global limita throughput; documentar no README como trade-off. Evolução futura para locks por recurso ordenados exige novos testes e revisão de ADR, não alteração silenciosa.
- Consultas de escala/exportação são leituras sem lock global; cada uma usa uma única consulta consistente ou uma transação `REPEATABLE READ READ ONLY` para garantir que a seleção e os dados apresentados representem o mesmo snapshot.

## 2. Regras temporais e disponibilidade (PDF + DEC)
- Persistir instantes de partida e chegada em UTC; comparar apenas instantes, nunca strings locais.
- Intervalos semiabertos: `[partida, chegada)`. Conflito de veículo: `a.partida < b.chegada AND b.partida < a.chegada`.
- Para motorista com descanso `R` (padrão 8 horas, valor configurável >= 0), duas viagens distintas são compatíveis apenas se `a.chegada + R <= b.partida` OU `b.chegada + R <= a.partida`. Igualdade é permitida. A regra inclui sobreposição e ambos os sentidos.
- Excluir da busca a própria viagem sendo realocada; considerar apenas outras viagens `scheduled` e alocadas. Uma substituição só é gravada após todas as verificações. Em erro, manter vínculo anterior.
- Recursos não podem ser vinculados parcialmente: ambos presentes ou ambos ausentes. Viagem cancelada tem vínculos NULL.
- Horários locais: carregar timezone IANA da tabela de terminais; parse estrito `YYYY-MM-DDTHH:mm:ss` sem offset; converter local para UTC e verificar round-trip; rejeitar horários inexistentes. Para horário ambíguo, detectar mais de um instante correspondente e rejeitar (não escolher offset silenciosamente). Exigir `updated_at` RFC3339 com offset explícito. Chegada UTC deve ser estritamente posterior à partida UTC.
- Casos de teste: viagem Cuiabá → Goiânia, mudança de dia, fim=início, descanso 7h59 e 8h, recurso compartilhado, dois clientes concorrentes, horários DST históricos de timezone IANA.

## 3. Máquina de estados e sincronização (DEC)
A fonte de versões de viagem é `source_updated_at`. Cancelamento local é comando operacional e não altera essa versão.

| Estado atual | Evento | Resultado |
|---|---|---|
| inexistente | sync válido | criar com versão e status recebido; cancelled sem alocação |
| existente | sync com versão menor | ignored_stale, sem alteração |
| existente | sync com versão igual e conteúdo legado idêntico | unchanged, sem alteração |
| existente | sync com versão igual e conteúdo legado diferente | failed/version_conflict, sem alteração |
| existente | sync com versão maior e scheduled | atualizar campos do legado; permitir reativação, mas sem restaurar alocação liberada |
| existente | sync com versão maior e cancelled | cancelar e liberar alocação na mesma transação |
| scheduled | cancel local | cancelled, liberar alocação, preservar source_updated_at |
| cancelled | cancel local repetido | sucesso idempotente, sem alteração |
| cancelled | allocate | 409, sem alteração |
| scheduled | allocate com recursos válidos | substituir atomicamente os vínculos |
| qualquer | sync de versão maior que altera horários | se recursos atuais permanecem válidos, preservar alocação; se não, rejeitar o item inteiro, sem alterar horários ou versão |

**Conflito entre cancelamento local e sync antigo ou de mesma versão:** como `source_updated_at` não muda no cancelamento local, uma repetição com versão igual é `unchanged` e não reativa; sync com versão maior pode reativar. O status operacional local não participa da comparação de igualdade de payload legado: comparar somente os campos recebidos do legado, armazenando uma representação canônica ou hash do último payload aceito. Sem essa separação, uma repetição legítima poderia reativar a viagem ou acusar conflito falso.

**Lote:** JSON inválido => 400 e nenhuma viagem; array vazio => 200 e resumo zero; cada item em sua própria transação, na ordem de entrada; external_id repetido no mesmo lote segue as regras de versão acima. Item inválido => resultado `failed` com índice, identificador se disponível, código e mensagem; demais continuam. Se houver erro de banco, não marcar como sucesso; registrar falha daquele item e prosseguir quando a conexão permitir. Não retornar dados sensíveis.

## 4. Consulta diária e exportação (PDF + DEC)
- Escala inclui viagens scheduled e cancelled cuja **data civil da partida no fuso da origem** corresponde ao parâmetro; ordenar por instante UTC de partida ASC e external_id ASC.
- Exportação usa a **mesma função de seleção e ordenação** da escala; cabeçalho, uma linha por viagem, rodapé. Se nenhum detalhe: apenas cabeçalho e rodapé.
- Layout posicional inclusivo da página 4 do PDF é normativo; `EXPORT_CONTRACT.md` o reproduz. Numéricos: dígitos ASCII, zeros à esquerda; alfanuméricos: ASCII, espaços à direita. Nunca truncar.
- Gerar todo o arquivo em buffer antes de escrever a resposta HTTP, evitando arquivo parcial em erro; cada linha exatamente 80 bytes ASCII mais LF. Validar `len(line)==80`, e proibir CR e caracteres fora de ASCII.
- Situação C tem prioridade sobre alocação; A somente se scheduled e ambos recursos presentes; P se scheduled sem alocação. Rodapé conta detalhes, C e P; não conta A no rodapé.
- Se quantidade > 999999 ou campo não representável: erro explícito, sem arquivo parcial.
- Usar snapshot único para garantir que exportação não misture estados de momentos distintos. Chamadas separadas de escala e exportação podem naturalmente refletir snapshots diferentes caso ocorram mutações entre elas; não prometer igualdade temporal entre requisições independentes.

## 5. Matriz mínima de aceite antes de cada etapa
| ID | Cenário | Resultado esperado |
|---|---|---|
| S01 | sync repetido idêntico | 1 registro, unchanged |
| S02 | sync antigo depois de novo | versão e conteúdo novos preservados |
| S03 | 3 itens, 2º inválido | 1º e 3º processados, erro individual no 2º |
| S04 | mesmo external_id duas vezes | aplicação em ordem, sem duplicar |
| S05 | mesma versão com payload diferente | version_conflict, sem alteração |
| A01 | duas alocações simultâneas mesmo motorista | no máximo uma aceita |
| A02 | duas alocações simultâneas mesmo veículo | no máximo uma aceita |
| A03 | descanso 7h59 vs 8h | rejeita / aceita |
| A04 | substituição inválida | alocação anterior preservada |
| A05 | sync altera horário e cria conflito | atualização rejeitada atomicamente |
| C01 | cancelamento concorrente com allocate | estado final consistente, sem cancelada alocada |
| C02 | cancelamento local seguido de sync mesma versão | permanece cancelada |
| C03 | cancelamento local seguido de sync versão maior scheduled | reativa sem recursos |
| T01 | fusos diferentes e cruzamento da meia-noite | UTC e dia da origem corretos |
| T02 | hora local inexistente ou ambígua | erro explícito |
| E01 | zero viagens | 2 linhas de 80 caracteres |
| E02 | canceladas, pendentes e alocadas | contadores e situação corretos |
| E03 | linha fora de ordem de inserção | ordenação por partida |
| E04 | campos excedentes / não ASCII | erro sem truncamento ou resposta parcial |
| E05 | exportação durante mutação | snapshot consistente |

## 6. Instrução obrigatória para agente executor
Antes de implementar cada etapa, ler `docs/REQUISITOS.md`, `SPEC.md`, `DECISIONS.md`, este contrato, `API_CONTRACTS.md`, `EXPORT_CONTRACT.md` e `IMPLEMENTATION_STAGES.md`. Se encontrar divergência, **não inventar**: prevalece PDF, depois este contrato, e registrar a correção na ADR. Implementar só a etapa autorizada; testes com PostgreSQL real isolado, registrar evidências no DEVLOG e não avançar sem revisão. Não afirmar que documentação equivale a teste aprovado.
