---
id: dva3-l-1.3c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: pt-br
title: Capacidade, TTL, streams e transações no DynamoDB
summary: Capacidade provisionada versus sob demanda, cálculo de unidades de leitura e gravação, limitação de taxa, time to live, DynamoDB Streams e transações.
sources:
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
  title: DynamoDB capacity modes
  checked: 2026-12-13
  expect:
  - on-demand
  - provisioned
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
  title: DynamoDB read and write operations
  checked: 2026-12-13
  expect:
  - strongly consistent read request of an item up to 4 kb
  - transactional
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
  title: Using time to live (TTL) in DynamoDB
  checked: 2026-12-13
  expect:
  - time to live
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Streams.html
  title: Change data capture with DynamoDB Streams
  checked: 2026-12-13
  expect:
  - stream
  - 24 hours
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/transaction-apis.html
  title: Working with transactions in DynamoDB
  checked: 2026-12-13
  expect:
  - transactwriteitems
---

:::brief Uma promoção relâmpago dispara ProvisionedThroughputExceededException
A equipe financeira vai lançar um site de venda relâmpago. A tabela do DynamoDB vai ter quase nenhum tráfego durante dias e depois 20.000 gravações por segundo durante dez minutos. As sessões precisam expirar sozinhas após 30 minutos, um serviço de auditoria precisa de cada mudança da tabela quase em tempo real, e uma transferência de dinheiro precisa ou debitar uma conta e creditar outra, ou não fazer nada. Você precisa escolher um modo de capacidade e usar TTL, streams e transações corretamente.
:::

## Gerenciar capacidade, TTL, streams e transações no DynamoDB

### Modos de capacidade

| | Sob demanda | Provisionado |
|---|---|---|
| Você especifica | Nada | Unidades de capacidade de leitura (RCU) e de gravação (WCU) por segundo |
| Escala | Acomoda o tráfego de imediato, até os limites da tabela | Manual ou pelo Application Auto Scaling |
| Cobrança | Por requisição (unidades de requisição de leitura e de gravação) | Por hora, pela capacidade que você definiu |
| Melhor para | Tráfego desconhecido ou com picos, tabelas novas | Tráfego constante e previsível, menor custo com capacidade reservada |

Você pode trocar uma tabela de modo (com um limite de frequência). A cota padrão de tabela é de 40.000 unidades de leitura e 40.000 de gravação por segundo, por tabela, e pode ser aumentada.

### Cálculo de unidades de capacidade (muito cobrado na prova)

Pela documentação de leitura e gravação:

- **1 RCU** = uma leitura fortemente consistente por segundo de um item **de até 4 KB**; ou duas leituras eventualmente consistentes por segundo de até 4 KB; ou **a metade** de uma leitura transacional (uma leitura transacional custa 2 RCU por 4 KB).
- **1 WCU** = uma gravação por segundo de um item **de até 1 KB**. Uma gravação transacional custa 2 WCU por 1 KB.
- Os tamanhos dos itens são **arredondados para cima**: leituras até o próximo múltiplo de 4 KB, gravações até o próximo múltiplo de 1 KB.

Exemplos resolvidos:

1. Ler 10 itens por segundo, cada um de 6 KB, **fortemente consistente**. Cada leitura arredonda para 8 KB, que são 2 RCU. Total 10 x 2 = **20 RCU**.
2. As mesmas leituras, **eventualmente consistentes**: metade disso, **10 RCU**.
3. Gravar 5 itens por segundo, cada um de 2,5 KB. Arredondado para 3 KB, são 3 WCU cada. Total 5 x 3 = **15 WCU**.
4. As mesmas gravações em **transações**: o dobro, **30 WCU**.
5. Uma `Query` que devolve 10 itens com 40,8 KB no total conta como uma única operação: o tamanho total arredonda para 44 KB, o que dá 11 unidades se fortemente consistente, ou 5,5 se eventualmente consistente.

O `UpdateItem` consome capacidade pelo maior tamanho entre o item antes e depois, mesmo que você altere um único atributo. Uma gravação condicional que falha ainda consome capacidade de gravação.

### Limitação de taxa e partições quentes

Quando as requisições excedem a capacidade (no modo provisionado) ou os limites por segundo da partição, o DynamoDB devolve `ProvisionedThroughputExceededException` (HTTP 400) ou, em tabelas sob demanda, erros de limitação quando os limites da tabela são excedidos. Os SDKs fazem novas tentativas com backoff exponencial automaticamente. Limitação persistente significa: adicionar capacidade, ativar o auto scaling, trocar para o modo sob demanda ou corrigir a chave quente. A capacidade de rajada (burst) absorve apenas picos curtos.

### Time to live (TTL)

O **TTL** apaga itens automaticamente sem consumir capacidade de gravação. Você escolhe um atributo que guarda um horário de expiração como um **timestamp Unix em segundos** (tipo número). Quando o horário passa, o DynamoDB apaga o item em segundo plano, normalmente em até alguns dias após a expiração. Isso **não** acontece no segundo exato, então itens expirados ainda podem aparecer em leituras até serem apagados. Filtre-os nas consultas (`expiresAt > :now`) se a precisão importar. As exclusões por TTL aparecem no DynamoDB Streams (marcadas como feitas pelo serviço), o que permite arquivá-las.

### DynamoDB Streams

Um **stream** é um log ordenado de mudanças no nível do item (inserção, alteração, remoção), mantido por **24 horas**. Você escolhe o que cada registro mostra: `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE` ou `NEW_AND_OLD_IMAGES`. Os registros são ordenados **por item**. Os consumidores incluem o Lambda (um mapeamento de origem de evento) e o Kinesis Client Library. Usos típicos: trilhas de auditoria, replicação para busca (OpenSearch), invalidação de cache, envio de um e-mail de boas-vindas na inserção e contadores agregados. As **tabelas globais** replicam entre regiões usando a mesma ideia. Para retenção maior ou mais consumidores, o DynamoDB também pode enviar as mudanças para o Kinesis Data Streams.

### Transações

O `TransactWriteItems` agrupa até **100** ações (`Put`, `Update`, `Delete`, `ConditionCheck`) entre itens e tabelas da mesma região e da mesma conta, e as aplica **tudo ou nada**. O `TransactGetItems` lê um instantâneo consistente. Elas custam o dobro (duas unidades de leitura ou de gravação por unidade), porque o DynamoDB executa uma fase de preparação e uma de confirmação. Se uma condição falhar, a transação inteira é cancelada com `TransactionCanceledException`, que lista um motivo por ação. Um `ClientRequestToken` torna a chamada **idempotente** por uma janela curta, então uma nova tentativa depois de um erro de rede não é aplicada duas vezes. Não use transações quando uma única gravação condicional basta.

**Ler itens expirados e confiar neles.** Verifique a expiração no código.

```oca-lab
{
  "id": "dva3-l-1-3c-dynamodb-throttle",
  "type": "branch",
  "title": "Diagnosticar throttling no DynamoDB durante uma promoção",
  "prompt": "Escritas de checkout sofrem ProvisionedThroughputExceededException mesmo com métricas totais moderadas. Escolha o caminho correto.",
  "trademark": "Simulação no navegador baseada na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "start": "check",
  "nodes": {
    "check": {
      "prompt": "Todas as escritas compartilham uma única chave de partição (productId=PROMO). O que explica o throttling?",
      "choices": [
        {
          "label": "Uma chave de partição quente concentra o tráfego além do limite de uma partição",
          "next": "fix",
          "verdict": "best",
          "outcome": "Você isola a inclinação de chave que causa throttling apesar da capacidade livre",
          "explain": "A distribuição desigual gera partições quentes mesmo com alta capacidade total."
        },
        {
          "label": "Desabilitar TTL para liberar capacidade de escrita imediatamente",
          "verdict": "avoid",
          "outcome": "Exclusões TTL ocorrem em segundo plano e não resolvem a inclinação",
          "explain": "TTL não consome unidades de capacidade de escrita aprovisionada."
        }
      ]
    },
    "fix": {
      "prompt": "Como a equipe pode distribuir as escritas uniformemente entre partições?",
      "choices": [
        {
          "label": "Adicionar uma chave de maior cardinalidade ou sufixo de sharding e consultar os shards",
          "verdict": "best",
          "outcome": "A carga de escrita se distribui e o throttling cai",
          "explain": "Distribuir as chaves remove o gargalo de uma única partição."
        },
        {
          "label": "Trocar chamadas Query por Scans paralelos durante o pico",
          "verdict": "avoid",
          "outcome": "Scans consomem muito mais capacidade de leitura e pioram a contenção",
          "explain": "Scans leem toda a tabela em vez de ir a itens específicos."
        }
      ]
    }
  }
}
```

## Diagnosticar partições quentes, consumo em rajada e atualizações atômicas

Escolha o modo **sob demanda** para a tabela da venda relâmpago e ative o TTL em `expiresAt`:

```bash
aws dynamodb create-table --table-name Sessions \
  --attribute-definitions AttributeName=sessionId,AttributeType=S \
  --key-schema AttributeName=sessionId,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES

aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification Enabled=true,AttributeName=expiresAt
```

Grave uma sessão que expira em 30 minutos:

```python
import time, boto3
t = boto3.resource("dynamodb").Table("Sessions")
t.put_item(Item={"sessionId": "s-81f2", "userId": "42",
                 "expiresAt": int(time.time()) + 30 * 60})
```

O serviço de auditoria conecta uma função Lambda ao stream (veja a lição sobre origens de evento do Lambda) e recebe cada mudança com a imagem antiga e a nova.

A transferência de dinheiro, tudo ou nada:

```python
import boto3
client = boto3.client("dynamodb")

client.transact_write_items(
    ClientRequestToken="transfer-7781",            # idempotency for retries
    TransactItems=[
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-1"}},
            "UpdateExpression": "SET balance = balance - :amt",
            "ConditionExpression": "balance >= :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
        {"Update": {
            "TableName": "Accounts",
            "Key": {"accountId": {"S": "A-2"}},
            "UpdateExpression": "SET balance = balance + :amt",
            "ExpressionAttributeValues": {":amt": {"N": "250"}}}},
    ],
)
```

Se a conta A-1 tiver menos de 250, a condição falha, nada muda em nenhuma das contas e a chamada lança `TransactionCanceledException`.

Para dimensionar uma tabela provisionada: 400 leituras fortemente consistentes por segundo de itens de 6 KB exigem 400 x 2 = 800 RCU. 100 gravações por segundo de itens de 1,5 KB exigem 100 x 2 = 200 WCU. Adicione o Application Auto Scaling com uma utilização alvo de cerca de 70 por cento, para que a capacidade acompanhe a carga.

:::predict Quando escolher transações do DynamoDB em vez de chamadas PutItem e UpdateItem separadas?
Use transações quando múltiplos itens precisarem ter sucesso ou falha juntos de forma atômica com garantias ACID.
:::

:::warning Evitar depender de TTL para exclusões exatas no segundo
- **Esquecer de arredondar os tamanhos dos itens para cima.** Uma gravação de 1,1 KB custa 2 WCU, e uma leitura de 4,1 KB custa 2 RCU.
- **Usar o TTL como um temporizador exato.** A expiração pode atrasar. Filtre pelo timestamp quando a precisão importar.
- **TTL em milissegundos.** O atributo precisa estar em **segundos** do Epoch, ou os itens nunca expiram ou expiram na hora errada.
- **Presumir que o stream guarda os dados para sempre.** Os registros ficam disponíveis por 24 horas. Um consumidor que fica parado por mais tempo os perde.
- **Usar transações em todo lugar.** Elas custam o dobro e têm limites. Use uma gravação condicional para atomicidade de um único item.
- **Capacidade provisionada para uma carga com picos.** Limitação durante o pico e desperdício depois. Use o modo sob demanda ou escalonamento agendado.
:::

:::exam-lens Escolher on-demand, provisioned, transações ou streams conforme a necessidade
- Calcule RCU e WCU considerando tamanho do item, consistência e transações.
- Escolha sob demanda ou provisionado a partir do padrão de tráfego e da meta de custo.
- Use TTL corretamente (segundos do Epoch, exclusão não imediata) e DynamoDB Streams (24 horas, tipos de visão) para processar mudanças.
- Escolha `TransactWriteItems` para tudo ou nada entre itens, e `ClientRequestToken` para idempotência.
- Diagnostique `ProvisionedThroughputExceededException` e responda com backoff, capacidade ou redesenho da chave.

Pontos principais:

- 1 RCU é uma leitura fortemente consistente de 4 KB por segundo; 1 WCU é uma gravação de 1 KB por segundo. Leituras eventualmente consistentes custam a metade, e transações custam o dobro.
- O modo sob demanda serve para tráfego desconhecido ou com picos; o provisionado serve para carga constante e usa auto scaling.
- O TTL apaga itens expirados sem custo, mas não de imediato.
- Streams registram mudanças de itens por 24 horas e alimentam o Lambda e outros consumidores.
- Transações são tudo ou nada em até 100 ações.
:::
