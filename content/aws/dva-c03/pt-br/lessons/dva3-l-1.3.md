---
id: dva3-l-1.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-1.1
lang: pt-br
title: 'Modelagem de dados no Amazon DynamoDB: chaves, partições e operações sobre itens'
summary: Tabelas, itens e atributos, chaves de partição e de classificação, modelagem de chaves de alta cardinalidade, as principais operações sobre itens, gravações condicionais e limites de lote.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html
  title: DynamoDB core components
  checked: 2026-12-13
  expect:
  - partition key
  - sort key
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html
  title: Best practices for designing and using partition keys effectively
  checked: 2026-12-13
  expect:
  - partition key
  - uniform
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/WorkingWithItems.html
  title: Working with items and attributes
  checked: 2026-12-13
  expect:
  - getitem
  - putitem
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html
  title: Condition expressions
  checked: 2026-12-13
  expect:
  - condition
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - batchgetitem
  - batchwriteitem
---

:::brief Uma chave de partição ruim concentra leituras em um único grupo
Uma equipe de e-commerce migra os seus pedidos de um banco relacional para o Amazon DynamoDB. O primeiro projeto usava `status` como chave de partição, porque "a gente sempre lista os pedidos em aberto". Os testes de carga mostram limitação de tráfego com uma fração do volume esperado, mesmo a tabela tendo muita capacidade. A causa é um problema de modelagem, não de capacidade: todos os pedidos em aberto ficam sob um mesmo valor de chave. Você vai aprender como o DynamoDB guarda os dados e como escolher chaves para que o tráfego se espalhe.
:::

## Modelar chaves de partição, chaves de ordenação e operações de itens

### Tabelas, itens e atributos

O DynamoDB é um banco de dados NoSQL de chave-valor e de documentos totalmente gerenciado. Uma **tabela** guarda **itens** (linhas), e um item é um conjunto de **atributos** (campos). Além da chave, o esquema é flexível: cada item pode ter atributos diferentes. Os valores dos atributos podem ser escalares (string, número, binário, booleano, nulo), documentos (mapa, lista) ou conjuntos. Um item, incluindo nomes e valores dos atributos, pode ter até 400 KB.

### Chave primária

Toda tabela precisa de uma **chave primária** que identifique cada item de forma única. Existem dois tipos:

- **Chave primária simples**: somente uma **chave de partição**. O DynamoDB aplica um hash ao valor dela para escolher a partição física onde o item fica.
- **Chave primária composta**: uma **chave de partição mais uma chave de classificação** (sort key). Itens com a mesma chave de partição são guardados juntos, ordenados pela chave de classificação. O par precisa ser único.

Os atributos de chave precisam ser escalares do tipo string, número ou binário.

### Por que a modelagem da chave de partição importa

O DynamoDB espalha os dados e o tráfego entre partições pelo hash da chave de partição. A vazão não é dividida de forma uniforme por mágica: ela só fica equilibrada se as requisições se espalharem por muitos valores distintos de chave de partição. Uma chave de partição de **alta cardinalidade** (muitos valores distintos, usados com frequência parecida) dá acesso equilibrado. Uma chave de **baixa cardinalidade**, ou poucos valores "quentes", concentra leituras e gravações em uma única partição, que então sofre limitação enquanto as outras ficam ociosas. A documentação recomenda escolher uma chave de partição com grande número de valores distintos e fazer requisições de forma uniforme entre as chaves.

Boas chaves de partição: `customerId`, `orderId`, `deviceId`, `userId`. Ruins: `status`, `date` (quando todo mundo grava hoje), `country` (se um país domina), uma constante.

Se você precisar de uma chave quente (por exemplo a data de hoje), use **sharding de gravação** (write sharding): acrescente um sufixo aleatório ou calculado (`2026-11-23#7`) para espalhar as gravações por N chaves lógicas, e leia todas as N chaves e una os resultados na saída.

### Modelar a partir dos padrões de acesso

Ao contrário de um banco relacional, você projeta a tabela **a partir das perguntas que vai fazer**. Liste primeiro os padrões de acesso ("buscar um pedido pelo id", "listar os pedidos de um cliente do mais novo para o mais antigo", "buscar os itens de um pedido"), e depois escolha chaves e índices que respondam cada um com um `GetItem` ou um `Query`, sem varreduras. Uma abordagem comum é uma chave composta com `PK` e `SK` genéricas:

| PK | SK | Atributos |
|---|---|---|
| `CUSTOMER#42` | `PROFILE` | nome, e-mail |
| `CUSTOMER#42` | `ORDER#2026-11-20#9001` | total, status |
| `CUSTOMER#42` | `ORDER#2026-11-23#9017` | total, status |
| `ORDER#9017` | `ITEM#1` | sku, qtd |

Um único `Query` em `PK = CUSTOMER#42` com `begins_with(SK, "ORDER#")` devolve os pedidos desse cliente ordenados por data. Vários tipos de entidade podem morar na mesma tabela (o estilo de tabela única), ou você pode usar uma tabela por entidade quando os padrões de acesso são simples. A prova pede que você raciocine a partir dos padrões até as chaves, e não que memorize um estilo.

### Operações principais sobre itens

| Operação | O que faz | Observação de capacidade |
|---|---|---|
| `PutItem` | Cria ou substitui totalmente um item | Arredondada para gravações de 1 KB |
| `GetItem` | Lê um item pela chave primária completa | Arredondada para leituras de 4 KB |
| `UpdateItem` | Altera alguns atributos, ou cria o item se ele não existir | Usa o maior tamanho entre antes e depois |
| `DeleteItem` | Remove um item | Baseada no tamanho do item excluído |
| `BatchGetItem` | Até 100 itens de uma ou mais tabelas | Cada item é contado individualmente |
| `BatchWriteItem` | Até 25 itens `PutRequest` ou `DeleteRequest` (sem atualizações) | Não é atômica, pode devolver `UnprocessedItems` |
| `Query` | Itens com uma chave de partição, com condição opcional sobre a chave de classificação | Lê somente a partição correspondente |
| `Scan` | Lê a tabela inteira | Cara, evite em tabelas grandes |

O `UpdateItem` aceita **expressões de atualização**, incluindo contadores atômicos (`SET views = views + :one`) e acréscimos em listas, então você pode mudar um valor sem lê-lo antes.

### Gravações condicionais e bloqueio otimista

Uma **expressão de condição** faz uma gravação ter sucesso somente se uma condição for verdadeira. Se ela falhar, o DynamoDB devolve `ConditionalCheckFailedException` e ainda consome capacidade de gravação. Usos típicos: `attribute_not_exists(PK)` para inserir somente se o item for novo (isso também dá idempotência), e um **atributo de versão** para o **bloqueio otimista** (optimistic locking): `SET version = :new` com `ConditionExpression: version = :expected`. Se outro escritor chegou primeiro, a condição falha, você relê e tenta de novo. Duas pessoas editando o mesmo registro não conseguem sobrescrever uma à outra em silêncio.

### Serialização

Na API de baixo nível, os valores carregam descritores de tipo (`{"N": "5"}`, `{"S": "abc"}`). As interfaces de documento e de recurso do SDK (o `resource` do boto3, o `DynamoDBDocumentClient` do JavaScript, o cliente aprimorado do Java) convertem os tipos nativos para você. Os números são enviados como strings para manter a precisão, e o boto3 do Python devolve `Decimal`, por isso `json.dumps` em um resultado falha até que você converta. Para guardar objetos, você os serializa como mapas, ou como uma string JSON ou um blob binário comprimido em um único atributo, quando nunca vai consultar o conteúdo dele.

**Ignorar o tamanho do item.** Itens acima de 400 KB são rejeitados. Guarde blobs grandes no S3 e mantenha o ponteiro no DynamoDB.

## Projetar chaves guiadas pelos padrões de acesso para boa distribuição

Corrija a tabela de pedidos. Os padrões são "buscar um pedido", "listar os pedidos de um cliente do mais novo para o mais antigo" e "listar os pedidos em aberto do armazém".

```bash
aws dynamodb create-table \
  --table-name Orders \
  --attribute-definitions AttributeName=customerId,AttributeType=S \
                          AttributeName=orderKey,AttributeType=S \
  --key-schema AttributeName=customerId,KeyType=HASH \
               AttributeName=orderKey,KeyType=RANGE \
  --billing-mode PAY_PER_REQUEST
```

Gravando e lendo com o SDK:

```python
import boto3
from boto3.dynamodb.conditions import Key

t = boto3.resource("dynamodb").Table("Orders")

# insert only if it does not exist yet (idempotent create)
t.put_item(
    Item={"customerId": "42", "orderKey": "2026-11-23#9017",
          "total": 1999, "status": "OPEN", "version": 1},
    ConditionExpression="attribute_not_exists(customerId)",
)

# newest orders first for one customer
resp = t.query(
    KeyConditionExpression=Key("customerId").eq("42") & Key("orderKey").begins_with("2026-"),
    ScanIndexForward=False,
    Limit=20,
)

# optimistic locking: change status only if the version is still 1
t.update_item(
    Key={"customerId": "42", "orderKey": "2026-11-23#9017"},
    UpdateExpression="SET #s = :s, version = version + :one",
    ConditionExpression="version = :v",
    ExpressionAttributeNames={"#s": "status"},      # status is a reserved word
    ExpressionAttributeValues={":s": "SHIPPED", ":v": 1, ":one": 1},
)
```

Observe o `ExpressionAttributeNames`: o DynamoDB tem palavras reservadas (`status`, `name`, `size` e muitas outras) que precisam ser substituídas por um marcador que começa com `#`, ou a chamada falha com erro de validação.

Agora `customerId` é a chave de partição. Os pedidos de todos os clientes se espalham pelas partições. "Listar os pedidos em aberto do armazém" precisa de outra chave, que a próxima lição resolve com um **índice secundário global** em vez de colocar `status` na chave de partição da tabela base.

:::predict Por que derivar as chaves do DynamoDB dos padrões reais de consulta antes de criar a tabela?
O DynamoDB indexa apenas a chave primária e índices secundários, evitando Scans caros em toda a tabela.
:::

:::warning Evitar valores de baixa cardinalidade como status como chave de partição
- **Chave de partição de baixa cardinalidade** (`status`, `type`, uma data). Partição quente, limitação mesmo com pouca carga total.
- **Modelar como em SQL e depois varrer.** Se um padrão de acesso exige um `Scan`, mude as chaves ou adicione um índice.
- **Palavras reservadas em expressões.** Use `ExpressionAttributeNames`.
- **Esquecer que o `BatchWriteItem` não é atômico.** Tente de novo os `UnprocessedItems` com backoff.
- **Usar `PutItem` quando você queria atualizar.** Ele substitui o item inteiro e apaga os outros atributos.
- **Floats e `Decimal`.** Os números do DynamoDB são decimais. Converta para JSON, e evite floats binários para valores monetários (guarde centavos como inteiros).
:::

:::exam-lens Distinguir GetItem, PutItem, UpdateItem e ConditionExpression
- Escolha chaves de partição e de classificação a partir de uma lista de padrões de acesso, e identifique um projeto de chave quente.
- Conheça os tipos de chave primária e o limite de tamanho do item.
- Use gravações condicionais para idempotência e bloqueio otimista, e reconheça `ConditionalCheckFailedException`.
- Escolha a operação certa: `GetItem` para chave completa, `Query` para uma partição, `BatchGetItem` e `BatchWriteItem` para lotes.
- Entenda a serialização com a interface de documento do SDK e as palavras reservadas.

Pontos principais:

- Uma tabela do DynamoDB precisa de uma chave primária: somente chave de partição, ou chave de partição mais chave de classificação.
- A vazão só fica equilibrada quando as requisições se espalham por muitos valores de chave de partição. Escolha chaves de alta cardinalidade.
- Projete a partir dos padrões de acesso. Use `Query` em uma partição, não `Scan`.
- Expressões condicionais dão inserções idempotentes e bloqueio otimista.
- Chamadas em lote não são atômicas e podem devolver itens não processados.
:::
