# Contrato de exportação — Etapa 5
**Fonte normativa:** página 4 do PDF, com regra geral na página 3. Layout posicional inclusivo, índice começa em 1. Uma linha de detalhe por viagem, ordenada pela partida; canceladas incluídas.

## Cabeçalho: registro 1
| Posições | Largura | Tipo | Valor |
|---|---:|---|---|
| 1 | 1 | N | literal 1 |
| 2–7 | 6 | A | garagem |
| 8–15 | 8 | N | data AAAAMMDD |
| 16–29 | 14 | N | geração UTC AAAAMMDDhhmmss |
| 30–80 | 51 | A | espaços |

## Detalhe: registro 2
| Posições | Largura | Tipo | Valor |
|---|---:|---|---|
| 1 | 1 | N | literal 2 |
| 2–7 | 6 | N | sequência iniciada em 1 |
| 8–19 | 12 | A | external_id |
| 20–25 | 6 | A | line_code |
| 26–28 | 3 | A | origem |
| 29–31 | 3 | A | destino |
| 32–43 | 12 | N | partida local origem AAAAMMDDhhmm |
| 44–55 | 12 | N | chegada local destino AAAAMMDDhhmm |
| 56–63 | 8 | N | matrícula ou 00000000 |
| 64–69 | 6 | A | prefixo ou seis espaços |
| 70 | 1 | A | A alocada, P pendente, C cancelada |
| 71–80 | 10 | A | espaços |

## Rodapé: registro 9
| Posições | Largura | Tipo | Valor |
|---|---:|---|---|
| 1 | 1 | N | literal 9 |
| 2–7 | 6 | N | quantidade de detalhes |
| 8–13 | 6 | N | quantidade cancelada |
| 14–19 | 6 | N | quantidade pendente |
| 20–80 | 61 | A | espaços |

## Algoritmo [DEC]
1. Reutilizar exatamente o mesmo conjunto da escala diária, incluindo canceladas, e ordenar por `departure_at ASC, external_id ASC` (desempate decidido).
2. Capturar um instante UTC de geração por arquivo, montar cabeçalho.
3. Para cada viagem, atribuir sequência 1..N; derivar situação: cancelada => C; scheduled com motorista+veículo => A; scheduled sem alocação => P.
4. Formatador numérico: somente dígitos ASCII, `padStart(width,'0')`; alfanumérico: somente ASCII imprimível, `padEnd(width,' ')`. Validar tamanho antes de preencher; não truncar. No Go implementar sem dependência JavaScript.
5. Concatenar campos conforme a tabela, assertar `len(line)==80` em bytes e caracteres ASCII; terminar cada registro com LF (`\n`), sem CRLF.
6. Rodapé: detalhes=N, canceladas=count(C), pendentes=count(P); mesmo para zero viagens, produzir cabeçalho e rodapé.
7. Content-Type `text/plain; charset=us-ascii` e Content-Disposition attachment com nome determinístico (decisão de interface). Se algum campo não couber, falhar explicitamente antes de enviar resposta parcial.

## Cenários de aceite
- Uma viagem => três linhas, detalhe com sequência 000001.
- Duas viagens em ordem inversa de inserção => ordem cronológica; empate por external_id.
- Sem viagens => duas linhas, totais zerados.
- Cancelada sem vínculos => situação C, matrícula zerada, veículo em branco, contador canceladas +1.
- Pendente => P, contagem pendentes +1.
- Todos os registros com 80 bytes antes de LF, sem CR; último registro também termina com LF.
- Testar cada fatia posicional e os 80 caracteres, inclusive espaços finais invisíveis em Markdown.
- Campo acima da largura, não ASCII ou número inválido => erro claro, jamais truncamento silencioso.
