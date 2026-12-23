---
id: dva3-l-1.2d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: pt-br
title: Processar dados quase em tempo real com origens de eventos do Lambda
summary: Mapeamentos de origem de evento para SQS, Kinesis e DynamoDB Streams, tamanho e janela de lote, filtragem de eventos, controles de erro, e o Lambda para eventos do S3 e de APIs.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventsourcemapping.html
  title: How Lambda processes records from stream and queue-based event sources
  checked: 2026-12-13
  expect:
  - event source mapping
  - batch
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html
  title: Using Lambda with Amazon SQS
  checked: 2026-12-13
  expect:
  - visibility timeout
  - batch size
  - maximum concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-kinesis.html
  title: Using Lambda with Amazon Kinesis Data Streams
  checked: 2026-12-13
  expect:
  - shard
  - parallelization factor
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-ddb.html
  title: Using Lambda with Amazon DynamoDB
  checked: 2026-12-13
  expect:
  - trim_horizon
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventfiltering.html
  title: Control which events Lambda sends to your function
  checked: 2026-12-13
  expect:
  - filter
---

:::brief Uma mensagem SQS inválida força retentativa de todo o lote na Lambda
Uma equipe de pagamentos guarda cada transação de cartão em uma tabela do DynamoDB e quer uma verificação de fraude em poucos segundos após cada gravação, sem adicionar código ao serviço de pagamentos. Um segundo fluxo, vindo de um stream do Kinesis, traz eventos de cliques no site que precisam ser resumidos uma vez por minuto. Uma terceira fila guarda jobs de imagem que não podem sobrecarregar uma API downstream. Os três casos podem ser resolvidos com **mapeamentos de origem de evento** (event source mappings) do Lambda, mas cada origem tem regras diferentes de lotes, ordem e erros.
:::

## Configurar event source mappings para SQS, Kinesis e DynamoDB Streams

### O que é um mapeamento de origem de evento

Um **mapeamento de origem de evento (ESM)** é um recurso do Lambda que **lê uma origem por você** e invoca sua função com lotes. Você não escreve um loop de polling. O Lambda consulta a origem (SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka e outras), monta um lote, invoca a função de forma síncrona com esse lote e, em caso de sucesso, apaga as mensagens ou avança a posição. O papel de execução precisa de permissão para ler da origem (por exemplo `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes` ou as ações de leitura do Kinesis).

Como o ESM invoca a função de forma síncrona, um erro volta para quem faz o polling, e quem faz o polling decide sobre as novas tentativas. Por isso existe o comportamento específico de cada origem descrito abaixo.

### Configurações comuns

- **Tamanho do lote (batch size)**: o número máximo de registros enviados em uma invocação. Um lote maior reduz o número de invocações e o custo, mas um registro com falha pode afetar mais registros, e a carga precisa caber no limite de tamanho de invocação (6 MB para cargas síncronas).
- **Janela de lote (`MaximumBatchingWindowInSeconds`)**: quanto tempo o Lambda espera acumular registros antes de invocar, para formar lotes maiores a partir de origens lentas. Uma janela mais longa significa menos invocações e mais latência.
- **Critérios de filtro**: um padrão JSON, parecido com um padrão do EventBridge, que seleciona quais registros invocam a função. Os registros que não casam são descartados (no caso de filas, apagados) sem invocação, o que economiza custo.
- **Destino em caso de falha**, **número máximo de novas tentativas** e **idade máxima do registro**, para streams.

### SQS como origem de evento

O Lambda aumenta o número de consultores (pollers) de acordo com a profundidade da fila. A função precisa conseguir processar um lote dentro do tempo de visibilidade da fila, então defina o tempo de visibilidade acima do timeout da função. Se a função falhar, o lote inteiro volta a ficar visível (use respostas parciais de lote para limitar isso), e as mensagens que excedem `maxReceiveCount` vão para a DLQ da fila.

A **concorrência máxima** no mapeamento limita quantas invocações simultâneas uma origem SQS pode gerar. Use-a para proteger um sistema downstream sem reduzir a concorrência reservada da função inteira. Filas padrão oferecem entrega pelo menos uma vez, então os handlers precisam ser idempotentes. Com filas FIFO, o Lambda processa as mensagens de um mesmo grupo em ordem.

### Kinesis e DynamoDB Streams como origens de evento

Streams têm ordem por shard. O Lambda lê cada shard, um lote por vez, em ordem. Portanto:

- Um lote com falha **bloqueia aquele shard**: o Lambda repete os mesmos registros até que deem certo ou expirem do stream. Um único registro envenenado pode atrasar tudo o que vem depois.
- Controles para limitar o dano: **número máximo de novas tentativas**, **idade máxima do registro**, **dividir o lote em caso de erro da função** (bisect batch on function error, que divide um lote com falha em dois para isolar o registro ruim), **resposta parcial de lote** (informar o primeiro número de sequência com falha) e um **destino em caso de falha** (uma fila SQS ou um tópico SNS que recebe metadados do lote com falha, para que você busque os registros no stream).
- **Fator de paralelização** (de 1 a 10) processa mais de um lote por shard ao mesmo tempo, mantendo a ordem por chave de partição.
- **Posição inicial**: `TRIM_HORIZON` (a partir do registro mais antigo), `LATEST` (somente novos registros) ou `AT_TIMESTAMP` (Kinesis).
- **Janelas tumbling** permitem que o Lambda agregue entre invocações em uma janela fixa (por exemplo, contagens por minuto), passando estado entre os lotes.

O DynamoDB Streams registra as mudanças de uma tabela (o tipo de visão do stream escolhe `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE` ou `NEW_AND_OLD_IMAGES`). Ative o stream na tabela e depois crie o ESM no ARN do stream.

### Outros gatilhos para trabalho quase em tempo real

- **Notificações de evento do Amazon S3** invocam uma função de forma assíncrona quando um objeto é criado ou removido. Um filtro de prefixo e de sufixo limita quais chaves disparam.
- **API Gateway** e **ALB** chamam funções de forma síncrona.
- **EventBridge** e **SNS** chamam de forma assíncrona.

### Como escolher

| Origem | Ordem | Efeito de registro envenenado | Uso típico |
|---|---|---|---|
| SQS padrão | Nenhuma | O lote é devolvido, depois DLQ após `maxReceiveCount` | Filas de trabalho, buffer |
| SQS FIFO | Por grupo de mensagens | Bloqueia o grupo de mensagens | Eventos de negócio ordenados |
| Kinesis | Por shard | Bloqueia o shard até ser corrigido ou expirar | Cliques, telemetria |
| DynamoDB Streams | Por chave de item | Bloqueia o shard | Captura de mudanças de dados, auditoria, gatilhos |
| S3, SNS, EventBridge | Nenhuma | Repetido pelo Lambda, depois DLQ ou destino | Reação a eventos |

**Esperar ordem de uma fila padrão.**

## Habilitar resposta parcial de lotes para isolar registros problemáticos

Crie o mapeamento para a verificação de fraude, mantendo apenas inserções e valores altos:

```bash
aws lambda create-event-source-mapping \
  --function-name fraud-check \
  --event-source-arn arn:aws:dynamodb:eu-west-1:111122223333:table/Payments/stream/2026-11-01T00:00:00.000 \
  --starting-position LATEST \
  --batch-size 100 \
  --maximum-batching-window-in-seconds 2 \
  --maximum-retry-attempts 3 \
  --maximum-record-age-in-seconds 3600 \
  --bisect-batch-on-function-error \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:fraud-failed"}}' \
  --filter-criteria '{"Filters":[{"Pattern":"{\"eventName\":[\"INSERT\"],\"dynamodb\":{\"NewImage\":{\"amount\":{\"N\":[{\"numeric\":[\">\",1000]}]}}}}"}]}'
```

O handler de um lote de stream:

```python
def handler(event, context):
    for rec in event["Records"]:
        if rec["eventName"] != "INSERT":
            continue
        image = rec["dynamodb"]["NewImage"]          # DynamoDB JSON, values typed
        amount = int(image["amount"]["N"])
        check(image["paymentId"]["S"], amount)
    return {"batchItemFailures": []}
```

Se `check` lançar exceção para um registro, a função falha, o Lambda tenta de novo até 3 vezes, divide o lote para isolar o registro envenenado e, se ainda falhar, envia os metadados para a fila de falhas. Depois disso o shard segue em frente, então um pagamento ruim não paralisa a detecção de fraude para sempre.

Para os jobs de imagem da SQS, limite a pressão sobre a API downstream:

```bash
aws lambda create-event-source-mapping --function-name image-job \
  --event-source-arn arn:aws:sqs:eu-west-1:111122223333:image-jobs \
  --batch-size 10 \
  --scaling-config MaximumConcurrency=5 \
  --function-response-types ReportBatchItemFailures
```

Para o resumo de cliques minuto a minuto, use um mapeamento do Kinesis com uma janela tumbling de 60 segundos. A invocação recebe o `state` acumulado do lote anterior, soma a ele e, na última invocação da janela, devolve os totais. Mantenha o estado pequeno, porque ele tem limite de tamanho.

:::predict Como evitar que uma mensagem SQS malformada faça nove mensagens saudáveis do mesmo lote serem reprocessadas?
Habilite ReportBatchItemFailures no event source mapping e retorne apenas os IDs com falha em batchItemFailures.
:::

:::warning Evitar lançar erro não tratado por causa de uma única mensagem inválida
- **Visibility timeout menor que o timeout da função** em SQS: as mensagens são processadas duas vezes.
- **Não usar resposta parcial de lote**, então um registro ruim repete o lote inteiro.
- **Deixar um registro envenenado bloquear um shard de stream** com novas tentativas infinitas. Defina um número máximo de novas tentativas, idade máxima do registro e um destino em caso de falha.
- **Tamanho de lote enorme com uma função lenta**: um timeout perde o lote inteiro e o repete. Ajuste o tamanho do lote ao tempo de processamento.
- **Esquecer a retenção do stream.** Se a função ficar parada por mais tempo do que a retenção (24 horas por padrão no Kinesis), os registros se perdem antes que ela possa lê-los.
- **Ler JSON do DynamoDB como JSON comum.** Os registros de stream usam valores tipados, como `{"N": "5"}`. Use o desserializador do SDK.
:::

:::exam-lens Ajustar tamanho de lote, janela e tratamento de erros por fonte
- Explique um mapeamento de origem de evento: o Lambda consulta, agrupa, invoca de forma síncrona e cuida da exclusão ou do checkpoint.
- Ajuste o tamanho do lote e a janela de lote, e use critérios de filtro para evitar invocações desnecessárias.
- Escolha os controles de erro certos para filas (tempo de visibilidade, DLQ, lote parcial) e para streams (limite de tentativas, idade do registro, divisão do lote, destino em caso de falha).
- Limite a pressão sobre sistemas downstream com concorrência máxima ou concorrência reservada.
- Escolha o tipo de gatilho para cenários de S3, API, stream e fila.

Pontos principais:

- Um mapeamento de origem de evento permite que o Lambda leia do SQS, do Kinesis, do DynamoDB Streams e de outras origens, e chame sua função com lotes.
- Tamanho do lote, janela de lote e filtros trocam latência por custo e número de invocações.
- Filas repetem por meio do tempo de visibilidade e de uma DLQ. Streams repetem em ordem e podem bloquear um shard, então defina limites de tentativas, divisão do lote e um destino em caso de falha.
- Respostas parciais de lote evitam repetir registros que já deram certo.
- Concorrência máxima e concorrência reservada protegem sistemas downstream.
:::
