---
id: dva3-l-1.1d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: pt-br
title: Padrões orientados a eventos com Amazon EventBridge e AWS Step Functions
summary: Barramentos de eventos, regras e padrões de evento, agendamentos e filas de mensagens mortas, e quando uma máquina de estados do Step Functions é o coordenador melhor.
sources:
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html
  title: Amazon EventBridge rules
  checked: 2026-12-13
  expect:
  - rule
  - event bus
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html
  title: Amazon EventBridge event patterns
  checked: 2026-12-13
  expect:
  - event pattern
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html
  title: Using dead-letter queues in EventBridge
  checked: 2026-12-13
  expect:
  - dead-letter
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-13
  expect:
  - retry
  - catch
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html
  title: Choosing workflow type in Step Functions
  checked: 2026-12-13
  expect:
  - express
  - standard
---

:::brief O atendimento de pedidos exige ramificações, esperas e compensação
Uma empresa de logística quer reagir a três coisas: um evento de leitura de uma encomenda vindo da própria aplicação, um arquivo que chega a um bucket do S3 e um job noturno às 02:00. Cada uma deve iniciar um código diferente, e uma nova equipe quer adicionar um quarto consumidor sem mexer nos produtores. Mais tarde, a mesma empresa precisa de um processo de várias etapas de "devolução de encomenda": criar a etiqueta, esperar o cliente ler a etiqueta, estornar o pagamento e compensar se o estorno falhar. Você vai usar o Amazon EventBridge para a primeira necessidade e o AWS Step Functions para a segunda.
:::

## Comparar roteamento com Amazon EventBridge e fluxos AWS Step Functions

### Amazon EventBridge: barramento, evento, regra, destino

O Amazon EventBridge é um roteador de eventos sem servidor. As peças:

- **Evento**: um documento JSON que informa que algo aconteceu. Ele sempre tem campos como `source`, `detail-type` e `detail`, além de metadados como `time` e `account`.
- **Barramento de eventos**: o canal para onde os eventos são enviados. Toda conta tem um barramento **default**, que recebe eventos dos serviços da AWS. Você pode criar barramentos **personalizados** para as suas aplicações e receber eventos de parceiros SaaS em barramentos de parceiros.
- **Regra**: anexada a um barramento, ela casa eventos por um **padrão de evento** ou dispara em um **agendamento**. Um evento que casa é enviado para os destinos anexados à regra.
- **Destino (target)**: para onde o evento vai, por exemplo uma função Lambda, uma fila SQS, um tópico SNS, uma máquina de estados do Step Functions, um stream do Kinesis, um destino de API (um endpoint HTTPS) ou outro barramento.

As regras não fazem polling. O produtor chama `PutEvents` (ou um serviço da AWS emite o evento automaticamente), o barramento avalia as regras e empurra os eventos para os destinos.

### Padrões de evento

Um padrão de evento é um JSON que espelha a estrutura do evento. Um campo casa quando o valor está na lista que você informou. Listas significam "qualquer um dos". Você também pode casar por prefixos, faixas numéricas, existência de campo e outros critérios.

```json
{
  "source": ["logistics.parcels"],
  "detail-type": ["ParcelScanned"],
  "detail": {
    "status": ["DELIVERED", "RETURNED"],
    "weightKg": [{"numeric": [">", 20]}]
  }
}
```

Esse padrão casa apenas encomendas entregues ou devolvidas com mais de 20 kg. Todo o resto é ignorado por essa regra e não custa nada ao consumidor. Filtrar no barramento é mais barato e mais simples do que receber tudo e descartar no código.

### Agendamentos

Uma regra pode rodar em um agendamento: uma expressão de **taxa** (`rate(5 minutes)`) ou uma expressão **cron** (`cron(0 2 * * ? *)`, com seis campos, em UTC para regras). O EventBridge Scheduler é um serviço mais novo para agendamentos únicos e recorrentes, com suporte próprio a fusos horários, mas os conceitos do guia da prova são os mesmos: um relógio produz um evento que inicia um destino.

### Confiabilidade: novas tentativas e filas de mensagens mortas

O EventBridge tenta entregar de novo ao destino quando a falha é repetível. Você pode definir uma **política de novas tentativas** por destino (idade máxima do evento e número máximo de tentativas) e anexar uma **fila de mensagens mortas**, uma fila SQS que recebe os eventos que não puderam ser entregues. Sem uma DLQ, um evento que não é entregue depois das tentativas é descartado. Lembre-se desta diferença: a DLQ do EventBridge captura falhas de **entrega** ao destino. Falhas que acontecem dentro do código do destino são responsabilidade do próprio destino (uma função Lambda tem sua própria DLQ ou seu próprio destino de falha).

O EventBridge também oferece um **arquivo** (archive) para guardar eventos e um **replay** para reenviar eventos arquivados a um barramento, o que ajuda quando um novo consumidor precisa do histórico ou depois que um erro foi corrigido.

### Esquema e testes

O registro de esquemas guarda a estrutura dos eventos e pode gerar bindings de código, para que as equipes concordem com o formato de um evento. Durante o desenvolvimento, você pode testar um padrão contra um evento de exemplo no console ou com `aws events test-event-pattern`.

### AWS Step Functions: orquestração

Uma **máquina de estados** do Step Functions é definida na **Amazon States Language (ASL)**, um documento JSON. Os estados incluem `Task` (executar trabalho, por exemplo invocar um Lambda ou chamar uma API da AWS diretamente), `Choice` (desviar o fluxo), `Parallel`, `Map` (iterar), `Wait`, `Pass`, `Succeed` e `Fail`. As **integrações** embutidas permitem que um estado chame as APIs de muitos serviços da AWS sem exigir funções Lambda de cola.

O tratamento de erros é declarado, não programado: um bloco `Retry` define os nomes dos erros, o intervalo, a taxa de backoff e o número máximo de tentativas. Um bloco `Catch` direciona para um estado de recuperação quando as tentativas acabam, e é assim que você implementa a **compensação** (desfazer as etapas anteriores).

Dois tipos de fluxo de trabalho:

| | Standard | Express |
|---|---|---|
| Duração | Longa (até um ano) | Curta (até cinco minutos) |
| Modelo de execução | Exatamente uma vez, histórico completo mantido | Pelo menos uma vez, resultados vão para o CloudWatch Logs |
| Preço | Por transição de estado | Por número de execuções e duração |
| Use para | Processamento de pedidos, aprovações, espera humana | Processamento de eventos de alto volume, ETL de streaming |

Fluxos Standard também podem esperar por um token de tarefa, então um estado fica pausado até que um sistema externo (ou uma pessoa) responda com `SendTaskSuccess` ou `SendTaskFailure`.

### Quando usar cada um

Use o EventBridge para **rotear** eventos para consumidores independentes (coreografia). Use o Step Functions quando precisar de um processo ordenado com desvios, esperas, novas tentativas e reversão em uma única definição visível (orquestração). Eles combinam bem: uma regra do EventBridge inicia uma máquina de estados.

**Coreografar um processo que precisa de reversão.** Muitas regras reagindo umas às outras não conseguem desfazer etapas com facilidade. Use o Step Functions com um caminho `Catch`.

## Modelar regras de eventos, retentativas e caminhos Catch explicitamente

Crie um barramento personalizado e duas regras com a AWS CLI v2:

```bash
aws events create-event-bus --name logistics

aws events put-rule --event-bus-name logistics --name delivered-parcels \
  --event-pattern file://pattern.json

aws events put-targets --event-bus-name logistics --rule delivered-parcels \
  --targets 'Id=notify,Arn=arn:aws:lambda:eu-west-1:111122223333:function:notify-customer,DeadLetterConfig={Arn=arn:aws:sqs:eu-west-1:111122223333:eb-dlq},RetryPolicy={MaximumRetryAttempts=5,MaximumEventAgeInSeconds=3600}'

aws events put-rule --name nightly-cleanup --schedule-expression 'cron(0 2 * * ? *)'
```

Para um destino Lambda, a função precisa de uma política de recurso que permita ao EventBridge invocá-la (`aws lambda add-permission` com o principal `events.amazonaws.com` e o ARN da regra como origem). Uma permissão faltando é o motivo habitual de uma regra casar e nada rodar. Destinos SQS, SNS e outros também precisam de permissão, seja uma política de recurso no destino, seja um papel IAM que o EventBridge assume para o destino.

O código do produtor publica usando o nome de um barramento personalizado:

```python
import json, boto3
eb = boto3.client("events")
resp = eb.put_events(Entries=[{
    "EventBusName": "logistics",
    "Source": "logistics.parcels",
    "DetailType": "ParcelScanned",
    "Detail": json.dumps({"parcelId": "P-1042", "status": "DELIVERED", "weightKg": 22}),
}])
assert resp["FailedEntryCount"] == 0   # PutEvents can partially fail
```

Verifique o `FailedEntryCount`: o `PutEvents` retorna sucesso para a chamada mesmo quando algumas entradas falharam.

Para o processo de "devolução de encomenda", a ASL abaixo tenta o estorno duas vezes com backoff e, se ele ainda falhar, executa um passo de compensação:

```json
{
  "StartAt": "CreateLabel",
  "States": {
    "CreateLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "create-label", "Payload.$": "$"}, "Next": "Refund"},
    "Refund": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "refund-payment", "Payload.$": "$"},
      "Retry": [{"ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2,
                 "MaxAttempts": 2, "BackoffRate": 2.0}],
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "CancelLabel"}],
      "End": true},
    "CancelLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "cancel-label", "Payload.$": "$"}, "End": true}
  }
}
```

:::predict Quando escolher AWS Step Functions em vez de regras diretas do EventBridge?
Quando o fluxo precisa de transições de estado explícitas, ramos paralelos, esperas, retentativas ou compensação em uma única execução.
:::

:::warning Evitar esconder estado complexo em chamadas Lambda encadeadas
- **A regra casa, mas o destino nunca roda.** Verifique a permissão do destino (política de recurso do Lambda, política de fila do SQS, papel IAM). O EventBridge informa a falha na métrica `FailedInvocations`.
- **Achar que o `PutEvents` é tudo ou nada.** Inspecione o `FailedEntryCount` e tente de novo as entradas que falharam.
- **Nenhuma DLQ em um destino de regra.** Eventos não entregues são perdidos depois da janela de novas tentativas.
- **Padrão amplo demais ou com erro de digitação.** Um padrão que nunca casa produz silêncio. Teste com `test-event-pattern` e com um evento de exemplo real.
- **Usar fluxos Standard para jobs curtos de volume muito alto.** O preço por transição se acumula. Fluxos Express servem melhor nesse caso.
- **Escrever novas tentativas dentro de cada Lambda de um fluxo.** Declare `Retry` e `Catch` na máquina de estados, para que o comportamento fique visível em um só lugar.
:::

:::exam-lens Distinguir coreografia com EventBridge de orquestração com Step Functions
- Escolha o EventBridge para roteamento e filtragem de eventos para vários destinos, e o Step Functions para fluxos de várias etapas coordenados.
- Escreva ou leia um padrão de evento e decida se um evento casa com ele.
- Conheça regras de agendamento (taxa e cron), arquivos e replay, e DLQs para falhas de entrega ao destino.
- Escolha entre fluxos Standard e Express pela duração, pelo volume e pela necessidade de exatamente uma vez.
- Aplique `Retry` e `Catch` em uma máquina de estados para tratamento de erros e compensação.

Pontos principais:

- O EventBridge roteia eventos de um barramento para destinos, com regras que usam padrões de evento ou agendamentos.
- Adicione política de novas tentativas e uma DLQ aos destinos. Verifique o `FailedEntryCount` depois do `PutEvents`.
- Arquivo e replay ajudam novos consumidores e a recuperação.
- As máquinas de estados do Step Functions (ASL) orquestram etapas com Retry, Catch, Choice, Parallel e Map declarados.
- Fluxos Standard são de longa duração e exatamente uma vez; fluxos Express são curtos e de alto volume.
:::
