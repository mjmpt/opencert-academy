---
id: dva3-l-1.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: pt-br
title: Mensagens com Amazon SQS e Amazon SNS
summary: 'Filas, tópicos e fanout: filas padrão versus FIFO, tempo de visibilidade, long polling, filas de mensagens mortas e filtragem de mensagens no SNS.'
sources:
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
  title: Amazon SQS visibility timeout
  checked: 2026-12-13
  expect:
  - visibility timeout
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
  title: Amazon SQS dead-letter queues
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-short-and-long-polling.html
  title: Amazon SQS short and long polling
  checked: 2026-12-13
  expect:
  - long polling
- url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html
  title: Amazon SNS message filtering
  checked: 2026-12-13
  expect:
  - filter policy
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/quotas-messages.html
  title: Amazon SQS message quotas
  checked: 2026-12-13
  expect:
  - message retention
  - visibility timeout
---

:::brief Um evento de pedido precisa alimentar envio, faturamento e análise
Um site de ingressos envia uma confirmação por e-mail, atualiza o saldo de pontos de fidelidade e grava um registro de auditoria toda vez que alguém compra um ingresso. Fazer as três coisas dentro da requisição de compra a deixa lenta e frágil. No mês passado, o provedor de e-mail ficou fora do ar por dez minutos e todas as compras falharam. Você vai desacoplar as três tarefas com o Amazon SNS e o Amazon SQS, para que cada uma possa falhar, ficar lenta ou tentar de novo sem afetar as outras.
:::

## Combinar filas Amazon SQS e tópicos Amazon SNS de forma intencional

### Amazon SQS: a fila

O Amazon Simple Queue Service (SQS) guarda mensagens até que um consumidor as processe. Um produtor chama `SendMessage`. Um consumidor chama `ReceiveMessage`, processa a mensagem e depois chama `DeleteMessage`. Ler uma mensagem não a remove: o consumidor precisa excluí-la quando o trabalho estiver concluído.

Fatos que a prova exige, segundo a página de cotas do SQS:

- Uma mensagem pode ter de 1 byte até 1.048.576 bytes (1 MiB). Cargas maiores geralmente são guardadas no S3, e a mensagem carrega um ponteiro.
- As mensagens são mantidas por 4 dias por padrão. A retenção pode ser definida de 60 segundos até 14 dias.
- Uma mensagem pode ser atrasada na entrega com **delay seconds**, de até 15 minutos.
- Chamadas em lote carregam até 10 mensagens.

### Filas padrão e FIFO

| | Fila padrão | Fila FIFO |
|---|---|---|
| Ordem | Melhor esforço, pode chegar fora de ordem | Ordem estrita dentro de um grupo de mensagens |
| Entrega | Pelo menos uma vez, duplicatas são possíveis | Processamento exatamente uma vez dentro da janela de deduplicação |
| Vazão | Muito alta, quase ilimitada | Limitada por partição, maior no modo de alta vazão |
| Nome | qualquer | deve terminar em `.fifo` |
| Campos extras | nenhum | `MessageGroupId` (obrigatório), `MessageDeduplicationId` |

Use FIFO quando a ordem ou a ausência de duplicatas importar (operações bancárias de uma mesma conta, alterações de estoque de um mesmo produto). O `MessageGroupId` define a faixa de ordenação: mensagens com o mesmo id de grupo são entregues em ordem, e grupos diferentes podem ser processados em paralelo. Use filas padrão para todo o resto, porque elas escalam mais e o projeto supõe que os consumidores tratam duplicatas.

### Tempo de visibilidade

Quando um consumidor recebe uma mensagem, o SQS não a remove. Ele a oculta pelo **tempo de visibilidade** (visibility timeout), para que outros consumidores não a processem ao mesmo tempo. O padrão é 30 segundos, o mínimo é 0 e o máximo é 12 horas. Se o consumidor excluir a mensagem antes do fim do tempo, ela está concluída. Se não, a mensagem volta a ficar visível e outro consumidor a recebe, e é assim que as novas tentativas acontecem.

Defina o tempo maior do que o necessário para o consumidor processar uma mensagem. Se o tempo for curto demais, um consumidor lento, mas saudável, ainda está trabalhando quando a mensagem reaparece, e um segundo consumidor duplica o trabalho. Para consumidores Lambda, defina o tempo de visibilidade da fila com folga acima do timeout da função, para que a mensagem não seja entregue a outra invocação enquanto a primeira ainda roda. Um consumidor também pode estender o tempo de uma mensagem específica com `ChangeMessageVisibility`.

### Short polling e long polling

Com o **short polling**, `ReceiveMessage` responde imediatamente, mesmo com uma lista vazia, e pode consultar apenas alguns servidores. Com o **long polling**, você define `WaitTimeSeconds` (até 20), para que a chamada espere a chegada de uma mensagem e consulte todos os servidores. O long polling reduz respostas vazias, diminui o custo e corta a latência. É a configuração recomendada.

### Filas de mensagens mortas

Uma mensagem que continua falhando não deve ficar em loop para sempre. Uma **fila de mensagens mortas (dead-letter queue, DLQ)** é uma segunda fila que recebe as mensagens depois de terem sido recebidas `maxReceiveCount` vezes sem serem excluídas. Isso é definido na **política de redirecionamento** (redrive policy) da fila de origem. A DLQ de uma fila FIFO também precisa ser FIFO, e a DLQ de uma fila padrão precisa ser padrão. Coloque um alarme na profundidade da DLQ, investigue as mensagens, corrija o erro e depois use o recurso de redirecionamento do console para mover as mensagens de volta para a fila de origem.

### Amazon SNS: o tópico

O Amazon Simple Notification Service (SNS) é publicação e assinatura (publish/subscribe). Um publicador envia uma mensagem para um **tópico**. O SNS envia uma cópia para cada **assinatura**: filas SQS, funções Lambda, endpoints HTTP, e-mail, SMS, push para celular e outros. Comparado ao SQS, o SNS empurra (push) as mensagens e não as guarda para consulta posterior, então um consumidor que está fora do ar perde a mensagem, a menos que seja uma fila SQS ou que a entrega seja repetida.

### O padrão de fanout

Assine várias filas SQS em um mesmo tópico SNS. O publicador envia uma vez. Cada fila recebe a sua própria cópia, e cada consumidor processa no próprio ritmo, com suas próprias tentativas e sua própria DLQ. Isso é **fanout**, e é a forma padrão de enviar um evento para vários trabalhos independentes.

### Filtragem de mensagens no SNS

Por padrão, cada assinante recebe todas as mensagens. Uma assinatura pode ter uma **política de filtro** (filter policy), um documento JSON que compara atributos da mensagem (ou o corpo, se você escolher a filtragem baseada no payload). O SNS entrega ao assinante somente as mensagens que combinam. A filtragem tira a lógica de "quem precisa disto?" do código do consumidor, o que economiza invocações e custo.

```json
{
  "eventType": ["purchase"],
  "amount": [{"numeric": [">=", 100]}]
}
```

**Short polling em loop.** Ele retorna respostas vazias o tempo todo e custa dinheiro. Use long polling.

```oca-walkthrough
{
  "id": "dva3-l-1-1c-sns-sqs-fanout",
  "mode": "flow",
  "platform": "Amazon SNS and Amazon SQS",
  "title": "Fan-out de tópico SNS para filas SQS independentes",
  "caption": "Um evento publicado é distribuído para filas isoladas para que um consumidor lento não bloqueie os demais.",
  "trademark": "Diagrama ilustrativo baseado na documentação oficial da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {
      "id": "pub",
      "label": "Order API",
      "sub": "Publica uma vez"
    },
    {
      "id": "sns",
      "label": "SNS Topic",
      "sub": "Roteador fan-out"
    },
    {
      "id": "q1",
      "label": "SQS Billing",
      "sub": "Retentativas isoladas"
    },
    {
      "id": "q2",
      "label": "SQS Shipping",
      "sub": "Ritmo próprio"
    },
    {
      "id": "dlq",
      "label": "SQS DLQ",
      "sub": "Mensagens problemáticas"
    }
  ],
  "steps": [
    {
      "label": "1. Publicar evento de pedido",
      "note": "O produtor envia um único evento sem conhecer cada consumidor.",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. Fan-out via SNS",
      "note": "O tópico SNS copia a mensagem para cada fila SQS assinada.",
      "activeNodes": [
        "sns"
      ]
    },
    {
      "label": "3. Isolar trabalho dos consumidores",
      "note": "Billing e Shipping consomem suas próprias filas em ritmos independentes.",
      "activeNodes": [
        "q1",
        "q2"
      ]
    },
    {
      "label": "4. Capturar falhas na DLQ",
      "note": "Mensagens que excedem maxReceiveCount vão para a fila dead-letter.",
      "activeNodes": [
        "dlq"
      ]
    }
  ]
}
```

## Ajustar visibility timeout, long polling e filas dead-letter

Crie o tópico, as três filas e faça as assinaturas. Os comandos da AWS CLI v2 ficam assim:

```bash
TOPIC=$(aws sns create-topic --name ticket-purchased --query TopicArn --output text)

aws sqs create-queue --queue-name email-jobs-dlq
aws sqs create-queue --queue-name email-jobs \
  --attributes '{"VisibilityTimeout":"60","ReceiveMessageWaitTimeSeconds":"20"}'

QARN=$(aws sqs get-queue-attributes \
  --queue-url "$(aws sqs get-queue-url --queue-name email-jobs --query QueueUrl --output text)" \
  --attribute-names QueueArn --query Attributes.QueueArn --output text)

aws sns subscribe --topic-arn "$TOPIC" --protocol sqs --notification-endpoint "$QARN" \
  --attributes '{"RawMessageDelivery":"true"}'
```

A fila também precisa de uma política de recurso que permita ao tópico enviar para ela (uma permissão `sqs:SendMessage` com `aws:SourceArn` definido como o ARN do tópico). Sem ela, a assinatura é criada, mas nada chega. Essa política ausente é o motivo mais comum de o fanout "não fazer nada".

A política de redirecionamento que envia as mensagens com falha para a DLQ depois de cinco tentativas:

```json
{"deadLetterTargetArn":"arn:aws:sqs:eu-west-1:111122223333:email-jobs-dlq","maxReceiveCount":"5"}
```

O loop do consumidor, com long polling e exclusão depois do sucesso:

```python
import boto3

sqs = boto3.client("sqs")
url = sqs.get_queue_url(QueueName="email-jobs")["QueueUrl"]

while True:
    resp = sqs.receive_message(
        QueueUrl=url, MaxNumberOfMessages=10, WaitTimeSeconds=20
    )
    for m in resp.get("Messages", []):
        send_email(m["Body"])                      # must be idempotent
        sqs.delete_message(QueueUrl=url, ReceiptHandle=m["ReceiptHandle"])
```

Agora o manipulador da compra publica uma vez no tópico e retorna. Se o provedor de e-mail cair, apenas a `email-jobs` acumula mensagens. As filas de fidelidade e de auditoria continuam funcionando, e as mensagens de e-mail são repetidas pelo tempo de visibilidade até o provedor voltar, ou vão para a DLQ depois de cinco tentativas.

:::predict Três serviços independentes precisam receber cada novo pedido e processá-lo no próprio ritmo. Qual padrão se encaixa melhor?
Publique os pedidos em um tópico Amazon SNS e assine uma fila Amazon SQS dedicada para cada serviço consumidor (fan-out com SNS).
:::

:::warning Evitar que consumidores independentes disputem a mesma fila
- **Tempo de visibilidade menor que o tempo de processamento.** A mensagem reaparece enquanto o primeiro consumidor ainda trabalha, e o trabalho é feito duas vezes. Meça o tempo e defina o tempo de visibilidade acima dele.
- **Esquecer o `DeleteMessage`.** A mensagem reaparece e fica em loop até chegar à DLQ. Exclua somente depois que o trabalho tiver dado certo.
- **Presumir que filas padrão mantêm a ordem.** Elas não mantêm. Use FIFO com um `MessageGroupId`, ou faça o consumidor não depender da ordem.
- **Fanout sem política na fila.** O SNS não consegue gravar na fila até que a política da fila permita o tópico.
- **Uma fila compartilhada para trabalhos diferentes.** Cada consumidor então disputa mensagens destinadas a outro trabalho. Use uma fila por consumidor atrás do tópico.
- **Misturar tipos de fila na DLQ.** Uma fila FIFO precisa de uma DLQ FIFO. Um descompasso é rejeitado.
:::

:::exam-lens Selecionar SQS padrão, FIFO, fan-out com SNS e ajustes de DLQ
- Escolha SQS (puxar, armazenar em buffer, repetir) ou SNS (empurrar, fanout), e combine os dois para fanout.
- Escolha FIFO para ordem e deduplicação, padrão para vazão, e saiba o papel do `MessageGroupId`.
- Ajuste o tempo de visibilidade, o long polling, a retenção e o atraso a um sintoma descrito (processamento duplicado, recebimentos vazios, mensagens perdidas).
- Configure uma DLQ com `maxReceiveCount` e saiba que ela precisa de monitoramento e de redirecionamento.
- Use políticas de filtro do SNS para reduzir entregas desnecessárias.

Pontos principais:

- O SQS guarda mensagens até que um consumidor as exclua. O tempo de visibilidade oculta uma mensagem recebida, e o fim desse tempo provoca uma nova tentativa.
- Filas padrão são de pelo menos uma vez e sem ordem; filas FIFO preservam a ordem por grupo de mensagens e deduplicam.
- O long polling (até 20 segundos) é a forma eficiente de receber mensagens.
- Uma DLQ captura as mensagens que excedem `maxReceiveCount`. Monitore-a e faça o redirecionamento depois de corrigir a causa.
- O SNS publica para muitos assinantes. Fanout de SNS para SQS dá a cada consumidor o seu próprio buffer. Políticas de filtro limitam o que cada um recebe.
:::
