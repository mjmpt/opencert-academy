---
id: dva3-l-1.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: pt-br
title: Índices do DynamoDB, Query versus Scan e consistência de leitura
summary: Índices secundários globais e locais, projeções, comportamento de Query e Scan, paginação e filtros, e leituras fortemente versus eventualmente consistentes.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GSI.html
  title: Global secondary indexes
  checked: 2026-12-13
  expect:
  - global secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/LSI.html
  title: Local secondary indexes
  checked: 2026-12-13
  expect:
  - local secondary index
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Query.html
  title: Querying tables in DynamoDB
  checked: 2026-12-13
  expect:
  - query
  - key condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Scan.html
  title: Scanning tables in DynamoDB
  checked: 2026-12-13
  expect:
  - scan
  - filter
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.ReadConsistency.html
  title: DynamoDB read consistency
  checked: 2026-12-13
  expect:
  - strongly consistent
  - eventually consistent
---

:::brief Uma consulta administrativa lenta depende de um Scan custoso
A tabela de pedidos da lição anterior tem como chave `customerId` e `orderKey`. Agora o armazém quer "todos os pedidos com status `OPEN`, do mais antigo para o mais novo", e o atendimento ao cliente quer "os pedidos deste cliente ordenados pelo total". Um desenvolvedor propõe um `Scan` noturno com um filtro. A tabela tem 80 milhões de itens, então esse scan lê tudo, custa uma fortuna e é lento. Você vai usar índices secundários e `Query`, e explicar por que um filtro não torna um scan barato. Você também vai resolver um relatório de bug em que um usuário atualiza o endereço e, por um momento, vê o antigo.
:::

## Comparar LSI, GSI, Query versus Scan e consistência de leitura

### Query e Scan

- **`Query`** encontra itens usando o **valor da chave de partição** (é obrigatória uma condição de igualdade) e, opcionalmente, uma condição sobre a chave de classificação (`=`, `<`, `>`, `between`, `begins_with`). Ele lê somente a faixa correspondente daquela partição, então o custo acompanha a quantidade de dados devolvidos. Os resultados são ordenados pela chave de classificação, em ordem crescente por padrão, e decrescente com `ScanIndexForward=false`.
- **`Scan`** lê **cada item** da tabela ou do índice e depois filtra, se houver filtro. É a forma mais cara de ler. É aceitável para tabelas pequenas, jobs pontuais ou exportações. Um **scan paralelo** (`Segment` e `TotalSegments`) divide o trabalho entre workers.

Uma **expressão de filtro** (em `Query` ou `Scan`) é aplicada **depois** que os itens são lidos. Você continua consumindo a capacidade de leitura de tudo o que foi lido. O filtro só reduz o que volta. Filtrar não substitui uma boa chave.

As duas operações devolvem no máximo **1 MB** de dados por chamada. Quando o limite é atingido, a resposta contém `LastEvaluatedKey`. Você o passa como `ExclusiveStartKey` na chamada seguinte para continuar. Um loop que ignora esse campo devolve dados incompletos. `Limit` limita o número de itens avaliados por página, não o total. Uma `ProjectionExpression` devolve apenas os atributos pedidos, o que economiza banda, mas não capacidade de leitura.

### Índice secundário global (GSI)

Um **GSI** é um índice com uma **chave de partição diferente e uma chave de classificação opcional** em relação à tabela base. Ele permite consultar por outros atributos. Fatos para lembrar:

- Um GSI tem o seu próprio esquema de chaves, a **sua própria vazão provisionada** (no modo provisionado) e pode ser adicionado ou excluído a qualquer momento.
- Uma tabela pode ter até **20** GSIs por padrão.
- Leituras de GSI são **somente eventualmente consistentes**. Você não pode pedir consistência forte em um GSI.
- As gravações na tabela base são copiadas de forma assíncrona para o GSI. Se o GSI não conseguir acompanhar (capacidade de gravação insuficiente), ele **limita a taxa das gravações da tabela base**. Dimensione a capacidade de gravação do GSI com cuidado.
- As chaves de um GSI não precisam ser únicas.
- Um **índice esparso** (sparse index): só os itens que têm os atributos da chave do índice aparecem nele. Colocar o atributo apenas nos pedidos "abertos" e removê-lo quando o pedido fecha gera um índice pequeno de pedidos abertos. Essa é a resposta para a pergunta do armazém.

### Índice secundário local (LSI)

Um **LSI** tem a **mesma chave de partição da tabela, mas uma chave de classificação diferente**. Fatos:

- Precisa ser criado **quando a tabela é criada**. Você não pode adicionar um depois.
- Uma tabela pode ter até **5** LSIs.
- Compartilha a vazão com a tabela base.
- Suporta leituras **fortemente consistentes**.
- Limita o tamanho de uma coleção de itens (todos os itens com um mesmo valor de chave de partição) a 10 GB.

Use um LSI quando precisar de outra ordem de classificação dentro de uma mesma chave de partição e de consistência forte, e você souber disso no momento do projeto. Caso contrário, um GSI é mais flexível.

### Projeções

Para cada índice você escolhe quais atributos são copiados para ele:

| Projeção | Copia | Compromisso |
|---|---|---|
| `KEYS_ONLY` | Chaves do índice e da tabela | Menor e mais barata, mas é preciso um segundo `GetItem` para os outros atributos |
| `INCLUDE` | Chaves mais os atributos nomeados | Meio-termo |
| `ALL` | Todos os atributos | Maior, leituras mais rápidas, custa mais armazenamento e capacidade de gravação |

Se uma consulta pede atributos que não estão projetados, um LSI busca esses atributos na tabela (com custo extra), enquanto um GSI não consegue fazer isso, então devolve apenas os atributos projetados.

### Consistência de leitura

O DynamoDB guarda os dados em várias zonas de disponibilidade. Depois de uma gravação, uma leitura pode ser:

- **Eventualmente consistente** (padrão): pode devolver dados um pouco desatualizados logo após uma gravação, usa metade da capacidade de leitura e tem a melhor disponibilidade.
- **Fortemente consistente** (`ConsistentRead=true`): devolve a última gravação confirmada, usa o dobro da capacidade de uma leitura eventualmente consistente, pode ter latência maior e não está disponível em GSIs nem em tabelas globais para leituras entre regiões.
- **Leituras transacionais** usam `TransactGetItems` e custam duas vezes uma leitura fortemente consistente.

No relatório de bug: o usuário atualizou o endereço, a leitura seguinte foi eventualmente consistente e caiu em uma réplica que ainda não tinha se atualizado. Torne essa leitura única fortemente consistente, ou leia o valor da resposta da gravação (`ReturnValues`).

**Usar um `Scan` no caminho da requisição.** Ele não escala. Adicione um índice.

## Escolher leituras fortemente consistentes ou eventualmente consistentes

Adicione um GSI esparso para os pedidos em aberto. Somente os pedidos em aberto têm `openSince`:

```bash
aws dynamodb update-table --table-name Orders \
  --attribute-definitions AttributeName=warehouseId,AttributeType=S \
                          AttributeName=openSince,AttributeType=S \
  --global-secondary-index-updates '[{
    "Create": {
      "IndexName": "open-by-warehouse",
      "KeySchema": [
        {"AttributeName":"warehouseId","KeyType":"HASH"},
        {"AttributeName":"openSince","KeyType":"RANGE"}],
      "Projection": {"ProjectionType":"INCLUDE","NonKeyAttributes":["total","customerId"]}
    }
  }]'
```

(Em uma tabela no modo de capacidade provisionada, você também passa `ProvisionedThroughput` para o novo índice.) Consulte-o, do mais antigo para o mais novo, percorrendo todas as páginas:

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")
items, start = [], None
while True:
    kwargs = dict(
        IndexName="open-by-warehouse",
        KeyConditionExpression=Key("warehouseId").eq("W7"),
        ScanIndexForward=True,                 # ascending by openSince
    )
    if start:
        kwargs["ExclusiveStartKey"] = start
    resp = t.query(**kwargs)
    items += resp["Items"]
    start = resp.get("LastEvaluatedKey")
    if not start:
        break
```

Quando o pedido é enviado, remova `openSince` do item com `REMOVE openSince`. Ele some do índice. O índice continua pequeno, as consultas são baratas e nenhum scan é necessário.

Uma leitura fortemente consistente de um item na tabela base:

```python
t.get_item(Key={"customerId": "42", "orderKey": "2026-11-23#9017"}, ConsistentRead=True)
```

Chamar o mesmo com `IndexName` definido e `ConsistentRead=True` em um GSI falha com erro de validação.

Para comparar custos, um exemplo de filtro em scan:

```python
t.scan(FilterExpression="#s = :o",
       ExpressionAttributeNames={"#s": "status"},
       ExpressionAttributeValues={":o": "OPEN"})
```

Isso lê a tabela inteira (até 1 MB por página, muitas páginas) e cobra capacidade por cada item lido, mesmo que só os pedidos abertos voltem.

:::predict Você pode solicitar leituras fortemente consistentes ao consultar um Global Secondary Index (GSI) do DynamoDB?
Não. GSIs suportam apenas leituras eventualmente consistentes porque as atualizações são replicadas de forma assíncrona.
:::

:::warning Evitar colocar Scan em caminhos sensíveis à latência
- **Filtrar em vez de modelar a chave.** Uma expressão de filtro não reduz a capacidade consumida.
- **Ignorar `LastEvaluatedKey`.** Você recebe o primeiro 1 MB e acha que é tudo.
- **Esperar consistência forte de um GSI.** Ela não está disponível. Leia a tabela base, ou aceite dados desatualizados.
- **GSI com capacidade insuficiente.** A limitação dele desacelera as gravações da tabela base. Use o modo sob demanda ou provisione corretamente.
- **Planejar adicionar um LSI depois.** Ele precisa existir na criação da tabela.
- **Projetar `ALL` em todos os lugares.** Isso multiplica o custo de armazenamento e de gravação. Projete apenas o que a consulta precisa.
:::

:::exam-lens Identificar quando um GSI exige consistência eventual
- Escolha um GSI ou um LSI a partir do requisito (nova chave de partição, mesma chave de partição, consistência forte, criação posterior).
- Diferencie `Query` e `Scan`, explique o que um filtro realmente economiza e pagine com `LastEvaluatedKey`.
- Escolha o tipo de projeção que atende a uma consulta com o menor custo.
- Escolha leituras eventualmente ou fortemente consistentes e diga a consequência na capacidade.
- Reconheça índices esparsos e a contrapressão que um GSI causa nas gravações.

Pontos principais:

- `Query` usa a chave de partição. `Scan` lê tudo. Filtros são aplicados depois da leitura.
- As chamadas devolvem no máximo 1 MB por página. Use `LastEvaluatedKey` para continuar.
- GSIs: chaves diferentes, a qualquer momento, até 20, somente eventualmente consistentes, capacidade própria.
- LSIs: mesma chave de partição, chave de classificação diferente, apenas na criação, até 5, permitem leituras fortes.
- Leituras eventualmente consistentes custam metade das fortemente consistentes.
:::
