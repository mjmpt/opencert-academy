---
id: dva3-l-1.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: pt-br
title: Tipos de invocação do Lambda, novas tentativas, destinos e filas de mensagens mortas
summary: Invocação síncrona, assíncrona e por polling, como cada uma trata erros, e como destinos e filas de mensagens mortas guardam os eventos que falharam.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html
  title: Handling errors for an asynchronous Lambda invocation
  checked: 2026-12-13
  expect:
  - 6 hours
  - retries
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-retain-records.html
  title: Capturing records of Lambda asynchronous invocations
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-configuring.html
  title: Configuring asynchronous invocation
  checked: 2026-12-13
  expect:
  - destination
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - reportbatchitemfailures
---

:::brief Tarefa assíncrona da Lambda descarta eventos após esgotar retentativas
Um portal de suporte envia anexos para o S3. Um evento do S3 invoca uma função Lambda que analisa cada arquivo e grava o veredito no DynamoDB. Na última terça-feira, o serviço de análise ficou fora do ar por duas horas. Alguns arquivos nunca foram analisados, e ninguém percebeu até um cliente reclamar. Você precisa decidir como a função é invocada, como o Lambda faz novas tentativas e para onde vão os eventos que falharam, para que nada desapareça em silêncio.
:::

## Comparar invocações síncronas, assíncronas e event source mappings

### Três formas de o Lambda executar o seu código

| Modelo | Quem chama | Espera? | Exemplos | Quem faz novas tentativas em caso de erro |
|---|---|---|---|---|
| **Síncrono** | Quem chama invoca e aguarda a resposta | Sim | API Gateway, Application Load Balancer, `Invoke` do SDK com `RequestResponse`, gatilhos do Cognito | Quem chama |
| **Assíncrono** | Quem chama entrega o evento à fila interna do Lambda e recebe `202` | Não | S3, SNS, EventBridge, `Invoke` do SDK com `Event` | O Lambda |
| **Baseado em polling** (mapeamento de origem de evento) | O Lambda consulta uma origem e invoca sua função com um lote | Não se aplica | SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka | Depende da origem |

O gatilho do S3 do cenário é assíncrono, então o Lambda é responsável pelas novas tentativas.

### Erros síncronos

Em uma chamada síncrona, o erro volta na própria resposta. Quem chama (o API Gateway, o seu código) decide o que fazer. O Lambda não faz novas tentativas por você. Por isso clientes e o SDK têm sua própria lógica de novas tentativas com backoff.

### Erros assíncronos

Quando uma invocação assíncrona falha, o Lambda **faz novas tentativas**. Por padrão, tenta duas vezes (três tentativas no total), com um intervalo entre elas, e mantém o evento por até 6 horas enquanto tenta (erros de limitação e de sistema podem ser repetidos durante toda a janela). Você pode reduzir o **número máximo de novas tentativas** (de 0 a 2) e a **idade máxima do evento** na configuração assíncrona da função. Se o evento ainda não for processado, ele é descartado, **a menos que** você tenha configurado um lugar para as falhas.

Duas formas de guardar eventos que falharam:

- **Fila de mensagens mortas (DLQ)**: uma fila SQS ou um tópico SNS que recebe o conteúdo do evento depois que as tentativas falham. É o recurso mais antigo. Ela carrega o evento com alguns atributos.
- **Destinos**: uma opção mais nova e mais completa. Você configura um destino **em caso de falha** e um destino **em caso de sucesso**: outra função Lambda, uma fila SQS, um tópico SNS ou um barramento do EventBridge. Um destino recebe o **registro da invocação**: o evento original, a resposta ou o erro, e o contexto, como o id da requisição e a contagem aproximada de invocações. A AWS recomenda destinos em vez de DLQs para trabalhos novos, porque o registro mostra por que a falha aconteceu. Uma DLQ e um destino de falha podem coexistir.

O papel de execução da função precisa de permissão para enviar ao destino (`sqs:SendMessage`, `sns:Publish`, `events:PutEvents`, `lambda:InvokeFunction`).

### Origens baseadas em polling: lote e falha parcial

Com um mapeamento de origem de evento do SQS, o Lambda lê um lote de mensagens e invoca a função uma vez para o lote. Se a função **lançar uma exceção**, o **lote inteiro** volta para a fila (depois do tempo de visibilidade) e cada mensagem é repetida, inclusive as que já tinham dado certo. Para evitar o reprocessamento, ative a **resposta parcial de lote** (`ReportBatchItemFailures`) e devolva os ids das mensagens que falharam:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            process(record["body"])
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

Somente as mensagens listadas voltam para a fila. As mensagens que continuam falhando vão para a **DLQ da fila** depois de `maxReceiveCount` recebimentos. No SQS, a DLQ pertence à fila, não à função. Origens de stream (Kinesis, DynamoDB Streams) se comportam de outra forma, porque os registros precisam ser processados em ordem por shard: um lote com falha bloqueia o shard até que ele dê certo ou expire. A lição sobre streams mostra os controles.

### Idempotência

Como novas tentativas e entrega pelo menos uma vez existem em toda parte, a sua função pode receber o mesmo evento mais de uma vez. Projete para isso: use um id de requisição único como chave, grave com uma **expressão condicional** (`attribute_not_exists`) para que uma segunda gravação falhe sem causar dano, ou use uma biblioteca como o utilitário de idempotência do Powertools for AWS Lambda, que guarda as chaves no DynamoDB.

### Invocar pelo código

A chamada `Invoke` do SDK recebe um `InvocationType`: `RequestResponse` (padrão, síncrono), `Event` (assíncrono) ou `DryRun` (apenas valida as permissões). `LogType=Tail` devolve os últimos 4 KB do log na resposta, o que é útil em testes.

**Falta de permissão para o destino.** As falhas então desaparecem, e você vê apenas uma métrica de erro.

```oca-walkthrough
{
  "id": "dva3-l-1-2b-lambda-async-flow",
  "mode": "flow",
  "platform": "AWS Lambda",
  "title": "Invocação assíncrona da Lambda, retentativas e Destinations",
  "caption": "O AWS Lambda enfileira eventos assíncronos internamente e tenta novamente duas vezes antes de encaminhar falhas.",
  "trademark": "Diagrama ilustrativo baseado na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {
      "id": "caller",
      "label": "Invoker",
      "sub": "Chamada Event assíncrona"
    },
    {
      "id": "queue",
      "label": "Internal Queue",
      "sub": "Gerenciada pela Lambda"
    },
    {
      "id": "fn",
      "label": "Lambda Function",
      "sub": "Até 2 retentativas"
    },
    {
      "id": "dest",
      "label": "Destination / DLQ",
      "sub": "OnFailure ou OnSuccess"
    }
  ],
  "steps": [
    {
      "label": "1. O chamador envia o evento",
      "note": "A Lambda retorna 202 Accepted após colocar o evento na fila interna.",
      "activeNodes": [
        "caller",
        "queue"
      ]
    },
    {
      "label": "2. A função executa e tenta novamente",
      "note": "Em caso de erro, a Lambda realiza até duas novas tentativas com espera.",
      "activeNodes": [
        "fn"
      ]
    },
    {
      "label": "3. Rotear o resultado final",
      "note": "Falhas esgotadas vão para um Destination OnFailure ou DLQ para análise e reprocessamento.",
      "activeNodes": [
        "dest"
      ]
    }
  ]
}
```

## Direcionar falhas assíncronas para Destinations ou filas DLQ

Configure a função de análise para que as falhas sejam guardadas. Com a AWS CLI v2:

```bash
aws lambda put-function-event-invoke-config \
  --function-name file-scanner \
  --maximum-retry-attempts 2 \
  --maximum-event-age-in-seconds 3600 \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}}'
```

Permita que o papel grave na fila:

```json
{"Effect":"Allow","Action":"sqs:SendMessage",
 "Resource":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}
```

Adicione um alarme do CloudWatch sobre `ApproximateNumberOfMessagesVisible` da fila, para que uma pessoa seja avisada. Quando o serviço de análise voltar, uma pequena função ou um script lê a fila de falhas e reenvia os eventos. O registro entregue tem esta forma (resumida):

```json
{
  "version": "1.0",
  "timestamp": "2026-11-17T09:12:44.012Z",
  "requestContext": {
    "requestId": "9c3d...", "functionArn": "arn:aws:lambda:eu-west-1:111122223333:function:file-scanner:$LATEST",
    "condition": "RetriesExhausted", "approximateInvokeCount": 3
  },
  "requestPayload": { "Records": [ { "s3": { "object": { "key": "uploads/invoice.pdf" } } } ] },
  "responseContext": { "statusCode": 200, "functionError": "Unhandled" },
  "responsePayload": { "errorMessage": "scanner unreachable" }
}
```

O campo `condition` mostra `RetriesExhausted`, e o payload carrega o evento original. Agora as interrupções criam um backlog visível, e não arquivos perdidos.

Para chamadores síncronos, trate os erros no próprio chamador. Chamar a função a partir de um serviço com o SDK fica assim:

```python
import json, boto3
lam = boto3.client("lambda")
resp = lam.invoke(FunctionName="price-quote", Payload=json.dumps({"sku": "A1"}).encode())
if resp.get("FunctionError"):             # function ran but raised an error
    raise RuntimeError(resp["Payload"].read().decode())
result = json.loads(resp["Payload"].read())
```

Observe que uma exceção não tratada na função faz a própria API `Invoke` retornar o status HTTP `200`, com `FunctionError` preenchido. Um chamador que verifica apenas o código de status não percebe isso.

:::predict Qual vantagem os Lambda Destinations oferecem sobre uma DLQ simples em invocações assíncronas?
Destinations encaminham sucessos e falhas com metadados mais ricos para alvos como SQS, SNS, Lambda ou EventBridge.
:::

:::warning Evitar ignorar falhas após o esgotamento das retentativas assíncronas
- **Presumir que o Lambda repete erros síncronos.** Ele não repete. O API Gateway simplesmente devolve um `502` ou um `500`.
- **Nenhum destino de falha em uma função assíncrona.** Depois das tentativas, o evento se perde. Adicione um destino ou uma DLQ e crie um alarme sobre ele.
- **Colocar uma DLQ na função Lambda para uma origem SQS.** Essa configuração se aplica à invocação assíncrona. Para o SQS, configure a **política de redirecionamento** da fila.
- **Lançar exceção por causa de uma mensagem ruim em um lote do SQS.** Todas as mensagens são repetidas e os efeitos colaterais se repetem. Use a resposta parcial de lote.
- **Não ser idempotente.** Novas tentativas, duplicatas e reprocessamentos vão cobrar ou enviar e-mail em dobro.
- **Tempo de visibilidade menor que o timeout da função.** Uma mensagem pode ser entregue a uma segunda invocação enquanto a primeira ainda roda.
:::

:::exam-lens Verificar retentativas, backoff e diferenças entre Destination e DLQ
- Classifique uma origem de evento como síncrona, assíncrona ou baseada em polling, e diga quem faz as novas tentativas e quantas vezes.
- Escolha destinos (com o registro da invocação) ou uma DLQ para capturar eventos assíncronos que falharam, e saiba a permissão do IAM necessária.
- Corrija o sintoma de "lote inteiro reprocessado" com resposta parcial de lote, e o sintoma de "mensagem ruim bloqueia o shard" com os controles de stream.
- Escolha um projeto idempotente para sobreviver a duplicatas.
- Conheça os tipos de `Invoke`: `RequestResponse`, `Event`, `DryRun`.

Pontos principais:

- Chamadores síncronos tratam os próprios erros e novas tentativas. O Lambda repete eventos assíncronos (duas vezes por padrão, por até 6 horas) e guarda as falhas somente se você configurar um destino ou uma DLQ.
- Destinos carregam o registro completo da invocação e cobrem sucesso e falha.
- SQS, Kinesis e DynamoDB Streams são consultados pelo Lambda. Use a resposta parcial de lote para que um registro ruim não repita o lote inteiro.
- Cada fila tem a sua própria DLQ. Crie um alarme sobre ela.
- Escreva handlers idempotentes.
:::
