# Especificação do desafio técnico — API de escala de viagens

> Transcrição estruturada e fiel dos requisitos do documento fornecido (5 páginas). Este arquivo registra o enunciado, não o estado da implementação.

## Contexto e restrições (página 1)
Empresa de transporte rodoviário precisa alocar motoristas e veículos a viagens recebidas de sistema operacional legado por API de sincronização.

- Go 1.22 ou superior; PostgreSQL 15 ou superior; bibliotecas livres.
- Prazo: 4 horas. Priorizar e registrar no README funcionalidades não concluídas.

### Modelo mínimo
- Garagem: código e nome.
- Motorista: matrícula (até 8 dígitos), nome, garagem.
- Veículo: prefixo (até 6 caracteres), garagem.
- Terminal: código de 3 letras, cidade, fuso horário.
- Viagem: identificador externo, garagem, código da linha, origem, destino, partida, chegada prevista, situação.

Cadastros de apoio podem ser fornecidos por seed ou migration, sem endpoints específicos.

### Terminais mínimos (página 2)
| Código | Cidade | Fuso IANA |
|---|---|---|
| BSB | Brasília | America/Sao_Paulo |
| GYN | Goiânia | America/Sao_Paulo |
| FOR | Fortaleza | America/Fortaleza |
| CBA | Cuiabá | America/Cuiaba |
| PVH | Porto Velho | America/Porto_Velho |
| MAO | Manaus | America/Manaus |

## 1. Sincronização — POST /sync/trips (página 2)
Exemplo de requisição:

```json
{
  "trips": [
    {
      "external_id": "V20261201001",
      "garage_code": "GAR01",
      "line_code": "L1020",
      "origin": "CBA",
      "destination": "GYN",
      "departure": "2026-12-01T20:00:00",
      "arrival": "2026-12-02T11:00:00",
      "status": "scheduled",
      "updated_at": "2026-11-30T14:05:00Z"
    }
  ]
}
```

- `departure`: horário local do terminal de origem; `arrival`: horário local do terminal de destino.
- `status`: `scheduled` ou `cancelled`.
- Reenvio de lotes não duplica viagens.
- Atualização antiga (`updated_at` menor) não substitui versão nova.
- Itens inválidos não impedem os demais; resposta identifica falhas e motivos.

## 2. Alocação — POST /trips/{id}/allocate (página 3)
```json
{
  "driver_registration": "12345",
  "vehicle_prefix": "40512"
}
```

- Motorista e veículo não podem ser alocados em viagens com horários sobrepostos.
- Descanso mínimo entre chegada de uma viagem e partida da próxima: configurável, padrão de 8 horas.
- Regras devem valer com alocações simultâneas por despachantes diferentes.
- Nova alocação substitui a anterior, se existir.
- Viagem cancelada não pode receber alocação.

## 3. Cancelamento — POST /trips/{id}/cancel (página 3)
- Cancela viagem, libera motorista e veículo, preserva a viagem no histórico.

## 4. Escala diária — GET /garages/{code}/daily-schedule?date=AAAA-MM-DD (página 3)
- Viagens da garagem cuja partida ocorre na data informada, segundo fuso do terminal de origem.
- Viagens que atravessam a meia-noite pertencem ao dia de partida.
- Mostrar partida no horário local da origem, chegada no horário local do destino, situação e alocação, quando houver.

## 5. Exportação — GET /garages/{code}/export?date=AAAA-MM-DD (páginas 3–4)
- Arquivo texto das mesmas viagens da escala diária, incluindo canceladas.
- Cada linha possui exatamente 80 caracteres; separador `\n`.
- Campos numéricos: alinhamento à direita, zeros à esquerda.
- Campos alfanuméricos: alinhamento à esquerda, espaços à direita.
- Linhas de detalhe ordenadas pela partida.

### Cabeçalho (registro tipo 1)
| Posições (inclusive) | Tamanho | Tipo | Conteúdo |
|---|---:|---|---|
| 1 | 1 | Numérico | Tipo 1 |
| 2–7 | 6 | Alfanumérico | Código da garagem |
| 8–15 | 8 | Numérico | Data da escala AAAAMMDD |
| 16–29 | 14 | Numérico | Geração em UTC AAAAMMDDhhmmss |
| 30–80 | 51 | Alfanumérico | Brancos |

### Detalhe (registro tipo 2)
| Posições | Tamanho | Tipo | Conteúdo |
|---|---:|---|---|
| 1 | 1 | Numérico | Tipo 2 |
| 2–7 | 6 | Numérico | Sequência iniciada em 1 |
| 8–19 | 12 | Alfanumérico | Identificador externo |
| 20–25 | 6 | Alfanumérico | Código da linha |
| 26–28 | 3 | Alfanumérico | Origem |
| 29–31 | 3 | Alfanumérico | Destino |
| 32–43 | 12 | Numérico | Partida local AAAAMMDDhhmm |
| 44–55 | 12 | Numérico | Chegada local AAAAMMDDhhmm |
| 56–63 | 8 | Numérico | Matrícula ou zeros |
| 64–69 | 6 | Alfanumérico | Prefixo do veículo ou brancos |
| 70 | 1 | Alfanumérico | A (alocada), P (pendente), C (cancelada) |
| 71–80 | 10 | Alfanumérico | Brancos |

### Rodapé (registro tipo 9)
| Posições | Tamanho | Tipo | Conteúdo |
|---|---:|---|---|
| 1 | 1 | Numérico | Tipo 9 |
| 2–7 | 6 | Numérico | Quantidade de detalhes |
| 8–13 | 6 | Numérico | Quantidade de canceladas |
| 14–19 | 6 | Numérico | Quantidade de pendentes |
| 20–80 | 61 | Alfanumérico | Brancos |

Exemplo de detalhe apresentado no enunciado (espaços finais podem não ficar visíveis no Markdown):
```text
2000001V20261201001L1020 CBAGYN2026120120002026120211000001234540512 A
```

## Entregáveis e avaliação (página 5)
1. Link de repositório Git com código.
2. Migrations e seed com exemplos.
3. Testes automatizados.
4. README contendo execução (preferencialmente `docker compose up`), testes, decisões e justificativas, escopo não concluído e plano de implementação, tempo gasto.

Avaliação: regras de negócio e bordas, consistência sob concorrência, datas e fusos, qualidade/cobertura de testes, clareza do código e README. Na etapa seguinte, o candidato deverá explicar as decisões e discutir mudanças. Ambiguidades devem ser decididas e registradas no README.

**Referência:** documento original `desafio-tecnico-pleno-escala-de-viagens.pdf`, páginas 1–5.
