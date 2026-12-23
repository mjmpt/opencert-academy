---
id: dva3-l-1.1f
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: pt-br
title: Transmissão de dados com o Amazon Kinesis Data Streams
summary: Shards, chaves de partição, produtores e consumidores, limitação e shards quentes, e como os streams diferem das filas.
sources:
- url: https://docs.aws.amazon.com/streams/latest/dev/key-concepts.html
  title: Amazon Kinesis Data Streams terminology and concepts
  checked: 2026-12-13
  expect:
  - shard
  - partition key
  - sequence number
- url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
  title: Quotas and limits (Amazon Kinesis Data Streams)
  checked: 2026-12-13
  expect:
  - 1 mb
  - 2 mb
  - 1,000 records
- url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
  title: What is Amazon Kinesis Data Streams?
  checked: 2026-12-13
  expect:
  - kinesis data streams
---

:::brief Um pico de cliques sobrecarrega um único shard do Kinesis
Uma empresa de rastreamento de frotas recebe uma posição de GPS a cada poucos segundos de 20.000 caminhões. O painel precisa mostrar as posições com um atraso de poucos segundos, o job de faturamento precisa dos mesmos dados uma hora depois, e o detector de anomalias quer reprocessar os dados de ontem depois de uma correção de bug. Uma fila entregaria cada mensagem a um único consumidor e a apagaria. A equipe precisa de um stream: registros ordenados que vários consumidores podem ler de forma independente e reprocessar. Você vai usar o Amazon Kinesis Data Streams.
:::

## Modelar shards, chaves de partição, retenção e ordenação no Kinesis

### Stream, shard e registro

O Amazon Kinesis Data Streams é um serviço gerenciado para ingerir e processar registros de dados em tempo real, em ordem. Os termos básicos:

- **Registro de dados**: a unidade de dados, formada por uma **chave de partição**, um **número de sequência** e um bloco de dados.
- **Stream**: um conjunto de shards.
- **Shard**: uma sequência de registros com identificação única e a unidade de capacidade. Um stream é tão rápido quanto os shards que ele tem.
- **Chave de partição**: uma string que você escolhe na hora de gravar. O Kinesis aplica um hash nela para decidir qual shard recebe o registro. Registros com a mesma chave vão para o mesmo shard, o que preserva a ordem deles.
- **Número de sequência**: atribuído pelo Kinesis a cada registro dentro de um shard, crescendo com o tempo.

A garantia de ordem é por shard, portanto por chave de partição. Não existe ordem global entre shards.

### Capacidade e cotas

No modo provisionado, cada shard suporta gravações de até 1 MB por segundo e até 1.000 registros por segundo, e leituras de até 2 MB por segundo no total, divididas entre os consumidores que compartilham essa vazão. Os dados de cada registro têm tamanho limitado (consulte a página de limites para o valor atual). A retenção padrão é de 24 horas e pode ser estendida até 365 dias. Um consumidor que fica para trás ainda pode ler, desde que recupere o atraso dentro da janela de retenção.

Existem dois **modos de capacidade**:

| Modo | Como escala | Use quando |
|---|---|---|
| **Provisionado** | Você escolhe o número de shards e altera com redimensionamento (resharding) | Tráfego previsível, controle de custo |
| **Sob demanda** | O Kinesis escala a capacidade automaticamente | Tráfego imprevisível ou com picos, sem planejamento de capacidade |

### Produtores

Um produtor grava registros com `PutRecord` (um) ou `PutRecords` (até 500 por chamada). A **Kinesis Producer Library (KPL)** agrupa e refaz tentativas para alta vazão, o **Kinesis Agent** envia arquivos de log, e serviços da AWS também podem gravar em um stream. O `PutRecords` pode **falhar parcialmente**: a resposta tem um `FailedRecordCount` e erros por registro, que você precisa tentar de novo.

Se um produtor ultrapassar os limites de um shard, ele recebe `ProvisionedThroughputExceededException`. As causas são ter shards em número insuficiente ou, mais comumente, um **shard quente**: muitos registros compartilham a mesma chave de partição (ou algumas poucas chaves), então um shard recebe quase todo o tráfego enquanto os outros ficam ociosos. A correção é escolher uma **chave de partição de alta cardinalidade** (por exemplo o id do caminhão em vez do id da frota), para que os registros se espalhem de forma uniforme, e tentar de novo com backoff.

### Consumidores

Formas de ler:

- **Mapeamento de origem de evento do Lambda**: a mais fácil. O Lambda consulta cada shard e invoca sua função com um lote de registros (veja a lição sobre streams com Lambda).
- **Kinesis Client Library (KCL)**: uma biblioteca para aplicações personalizadas que distribui os shards entre os workers, registra o progresso com **checkpoints** em uma tabela do DynamoDB e cuida do redimensionamento.
- **API direta** com `GetRecords` e um **iterador de shard** que aponta por onde começar: `TRIM_HORIZON` (registro mais antigo), `LATEST`, `AT_TIMESTAMP` ou `AT_SEQUENCE_NUMBER`.
- **Fan-out aprimorado**: cada consumidor registrado recebe, por entrega push, a sua própria cota dedicada de 2 MB por segundo por shard, para que vários consumidores não disputem a vazão de leitura compartilhada.

Ler não apaga nada. Cada consumidor mantém a sua própria posição (checkpoint). Essa é a diferença principal em relação a uma fila.

### Kinesis Data Streams versus SQS

| | Kinesis Data Streams | SQS |
|---|---|---|
| Modelo | Log ordenado que os consumidores leem | Fila de mensagens que os consumidores apagam |
| Consumidores | Muitos consumidores independentes leem os mesmos dados | Um consumidor trata cada mensagem |
| Reprocessamento | Sim, dentro da retenção | Não, apagada ao ser processada |
| Ordenação | Por shard (chave de partição) | Filas FIFO por grupo de mensagens |
| Unidade de escala | Shard (ou sob demanda) | Automática |

Serviços relacionados: o **Amazon Data Firehose** entrega dados de streaming para S3, Redshift, OpenSearch e outros com pouco código, e o **Amazon Managed Service for Apache Flink** executa análises sobre streams.

**Presumir exatamente uma vez.** Novas tentativas do produtor podem gravar duplicatas, e consumidores podem reler após uma falha. Torne o processamento idempotente.

## Escalar a vazão dos shards e evitar chaves de partição quentes

Crie um stream com dois shards e grave um registro com a AWS CLI v2:

```bash
aws kinesis create-stream --stream-name truck-gps --shard-count 2

aws kinesis put-record --stream-name truck-gps \
  --partition-key truck-0417 \
  --data "$(echo '{"lat":59.33,"lon":18.06}' | base64)"
```

Ou use o modo sob demanda:

```bash
aws kinesis create-stream --stream-name truck-gps \
  --stream-mode-details StreamMode=ON_DEMAND
```

Um produtor em Python que agrupa os registros e trata a falha parcial:

```python
import json, time, boto3

kinesis = boto3.client("kinesis")

def send(positions):
    records = [{"Data": json.dumps(p).encode(), "PartitionKey": p["truckId"]}
               for p in positions]
    delay = 0.1
    while records:
        resp = kinesis.put_records(StreamName="truck-gps", Records=records)
        if resp["FailedRecordCount"] == 0:
            return
        # keep only the failed records, in the same order
        records = [r for r, res in zip(records, resp["Records"]) if "ErrorCode" in res]
        time.sleep(delay)
        delay = min(delay * 2, 3)
```

A chave de partição é `truckId`: 20.000 chaves distintas se espalham por todos os shards, e os pontos de cada caminhão permanecem em ordem. Se a equipe tivesse usado `"fleet-1"` como chave, um único shard absorveria tudo e sofreria limitação.

O consumidor do painel é uma função Lambda com um mapeamento de origem de evento. O job de faturamento usa um segundo consumidor. O detector de anomalias lê a partir de `TRIM_HORIZON` ou de `AT_TIMESTAMP` para reprocessar os dados de ontem. Nenhum deles afeta os outros. Se o consumidor do painel ficar lento, o fan-out aprimorado lhe dá a sua própria vazão de leitura, para que ele não atrase os demais.

Quando um lote contém um registro envenenado (poison record) que faz um consumidor falhar, um consumidor de stream pode ficar **bloqueado naquele shard**, porque repete o mesmo lote, na ordem, até que dê certo ou que o registro expire. O Lambda permite limitar isso com idade máxima do registro, número de tentativas, divisão do lote em caso de erro e um destino para falhas (coberto nas lições sobre Lambda).

:::predict Vários apps analíticos precisam reproduzir as últimas 24 horas de eventos ordenados. SQS ou Kinesis Data Streams?
Amazon Kinesis Data Streams se encaixa melhor porque preserva a ordem por chave de partição e permite múltiplos consumidores e replay.
:::

:::warning Evitar chaves estáticas que concentrem escritas em um único shard
- **Chave de partição de baixa cardinalidade.** Um shard quente, limitação e capacidade ociosa nos outros. Escolha uma chave com muitos valores usados de forma uniforme.
- **Esperar ordem global.** A ordem vale somente por shard. Se a ordem importa entre entidades, use uma chave por domínio de ordenação.
- **Ignorar o `FailedRecordCount`.** O `PutRecords` retorna sucesso para a chamada enquanto alguns registros falharam. Tente de novo apenas esses.
- **Usar Kinesis onde o SQS serve.** Se você só precisa entregar cada mensagem a um worker e depois apagá-la, uma fila é mais simples e mais barata.
- **Deixar os consumidores ficarem atrasados além da retenção.** Os registros expiram após 24 horas por padrão. Aumente a retenção ou corrija o consumidor.
- **Vários consumidores na vazão compartilhada.** Eles dividem 2 MB por segundo por shard. Use fan-out aprimorado quando houver mais de dois.
:::

:::exam-lens Comparar Kinesis Data Streams com SQS para fluxos com replay
- Escolha um stream em vez de uma fila quando precisar de registros ordenados, de vários consumidores independentes ou de reprocessamento.
- Diagnostique `ProvisionedThroughputExceededException` como shard quente ou shards insuficientes, e corrija com uma chave de partição melhor, mais shards ou o modo sob demanda.
- Use os tipos de iterador de shard para começar do ponto certo, e o fan-out aprimorado para vazão dedicada.
- Trate falhas parciais no `PutRecords`.
- Associe serviços: Firehose para entrega a armazenamentos, Flink para análise de streams, Lambda para processamento simples.

Pontos principais:

- Um stream é um conjunto de shards. Registros com a mesma chave de partição vão para o mesmo shard, em ordem.
- No modo provisionado, um shard recebe 1 MB e 1.000 registros por segundo e entrega 2 MB por segundo. A retenção é de 24 horas por padrão e pode chegar a 365 dias.
- O modo provisionado exige planejamento de shards; o modo sob demanda escala por você.
- Os consumidores mantêm a própria posição e podem reprocessar. O fan-out aprimorado dá a cada um a sua vazão.
- Use chaves de partição de alta cardinalidade e tente de novo apenas os registros com falha do `PutRecords`.
:::
