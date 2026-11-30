# Contrato de persistência — Etapa 1
**Natureza:** projeto técnico derivado do PDF (páginas 1–3), ainda não implementado. SQL abaixo é especificação, não migration executada.

## Modelo relacional proposto
| Tabela | Colunas | Restrições |
|---|---|---|
| garages | code varchar(6), name text | code PK, não vazios |
| drivers | registration varchar(8), name text, garage_code varchar(6) | registration PK; regex `^[0-9]{1,8}$`; FK garage |
| vehicles | prefix varchar(6), garage_code varchar(6) | prefix PK; 1–6 caracteres; FK garage |
| terminals | code char(3), city text, timezone text | code PK; código `^[A-Z]{3}$`; timezone IANA validado pela aplicação |
| trips | id bigint identity, external_id varchar(12), garage_code varchar(6), line_code varchar(6), origin_code char(3), destination_code char(3), departure_at timestamptz, arrival_at timestamptz, status varchar(10), source_updated_at timestamptz, source_payload_hash text, driver_registration varchar(8) nullable, vehicle_prefix varchar(6) nullable | id PK, external_id UNIQUE, FKs, CHECK arrival_at > departure_at, status IN (scheduled,cancelled), alocação ambos nulos ou ambos preenchidos, cancelada sem alocação |

**Origem dos tamanhos:** matrícula (8), prefixo (6), terminal (3) vêm do modelo mínimo; external_id (12), line_code (6), garage_code (6) são limites escolhidos para compatibilidade com o layout fixo da página 4. Não truncar identificadores; rejeitar excedentes na sincronização.

**Separação de estado:** `source_payload_hash` representa exclusivamente o último payload canônico aceito do legado, sem status operacional alterado por cancelamento local; calcular após normalizar datas e campos. Assim, reenvio da mesma versão não reativa cancelamento local nem produz conflito falso. **Chaves:** `id` interno identifica `/trips/{id}`; `external_id` é a identidade do legado. Matrículas/prefixos são texto, para preservar zeros. Não usar float para datas. `source_updated_at` é a versão recebida, não a hora do servidor.

**Garagem dos recursos:** decisão de projeto: motorista e veículo precisam pertencer à garagem da viagem. Validar no serviço e no teste. Se requisitos futuros permitirem empréstimo entre garagens, alterar ADR e testes antes do código.

**Histórico:** o PDF exige que a viagem cancelada continue existindo; não exige auditoria de cada alocação anterior. Na primeira versão, o registro da viagem persiste e os vínculos atuais são anulados no cancelamento. Histórico detalhado de trocas fica fora do escopo, documentado.

## Terminais seed obrigatórios
| Código | Cidade | Timezone |
|---|---|---|
| BSB | Brasília | America/Sao_Paulo |
| GYN | Goiânia | America/Sao_Paulo |
| FOR | Fortaleza | America/Fortaleza |
| CBA | Cuiabá | America/Cuiaba |
| PVH | Porto Velho | America/Porto_Velho |
| MAO | Manaus | America/Manaus |

Usar INSERT ... ON CONFLICT para seed idempotente; incluir GAR01, motorista 12345 e veículo 40512 como exemplos coerentes. Não sobrescrever registros reais inadvertidamente.

## Índices e concorrência
- UNIQUE(trips.external_id), índices em (garage_code, departure_at), (driver_registration, departure_at) e (vehicle_prefix, departure_at).
- Toda alteração de alocação, cancelamento ou horário de viagem já alocada usa a mesma disciplina de bloqueios transacionais, inclusive em sincronização.
- Para alocar, bloquear a viagem e os recursos por PK em ordem determinística; bloquear também recursos antigos em substituição. Conferir conflitos contra viagens `scheduled` de todas as garagens.
- Como o descanso é uma restrição entre viagens e não um CHECK simples, validá-lo sob bloqueio da linha do motorista.
- Não confiar apenas em consultas de disponibilidade sem bloqueio.
- Falha, timeout ou deadlock: rollback; mapear conflito para erro de domínio; testar concorrência com conexões distintas.

## Operação
Migrations numeradas e forward-only na execução comum, reversão apenas em ambiente isolado e autorizada. PostgreSQL 15+; Go 1.22+; pgxpool; configuração via variáveis de ambiente com `.env.example` sem segredos. Testes de integração usam banco separado.
