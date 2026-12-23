---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: pt-br
title: "Acoplamento flexível: SQS, SNS, EventBridge e desenho orientado a eventos"
summary: "Desacople componentes do aplicativo com filas, tópicos e event buses para que cada parte possa escalar, falhar e mudar por conta própria."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidente no checkout: o worker de faturas parou
Uma loja online aceita pedidos, mas também renderiza uma fatura e envia uma confirmação antes de responder ao navegador. Durante uma promoção, o serviço de faturas fica sem workers. Os clientes veem um timeout e tentam de novo. A equipe de pagamentos identifica duas tentativas para alguns dos mesmos pedidos. O chamado de mudança pede um checkout que confirme um pedido durável enquanto os workers downstream recuperam o atraso. A confirmação precisa informar ao cliente se o pedido está pendente ou pago.
:::

## Separe a decisão do pedido do trabalho em segundo plano

Mantenha a validação do pedido e a decisão de aceitá-lo no caminho da solicitação. Um pedido aceito precisa ter um registro durável. Mostre o estado de pagamento pendente se a autorização ocorrer de forma assíncrona. Quando o pagamento for aprovado, os fluxos de fatura e e-mail podem começar de forma independente. Um recibo que diz que o pagamento foi aprovado antes de chegar o resultado é um erro de produto, mesmo que a fila esteja configurada exatamente como esperado.

Publicar um evento e gravar um pedido são duas operações. Se a gravação do pedido tiver êxito e a publicação falhar, sistemas downstream nunca verão o pedido, a menos que o produtor tente novamente. Um desenho possível é gravar um registro outbox junto com o pedido em uma transação. Um publisher separado copia o evento para o serviço de mensagens e registra que o enviou. Uma nova tentativa entre o envio da mensagem e o registro de sucesso pode produzir outra entrega. Mantenha um ID estável do pedido ou evento para que consumidores detectem repetições. O registro durável também dá ao suporte um local independente da fila para verificar o estado do pedido.

## Escolha o handoff adequado ao consumidor

| Requisito | Serviço | O que verificar |
|---|---|---|
| Manter jobs de fatura na fila até os workers terem capacidade | Amazon SQS | Um worker processa uma mensagem e a exclui explicitamente após o sucesso |
| Entregar o mesmo evento de forma independente ao faturamento e às notificações | Amazon SNS com subscriptions SQS separadas | Cada equipe recebe uma cópia em sua própria fila e gerencia seu backlog de retry |
| Enviar eventos do armazém a destinos diferentes conforme os campos do evento | Amazon EventBridge | Um evento corresponde ao padrão da regra e chega ao destino previsto |

Uma fila SQS standard é um bom ponto de partida quando os jobs de fatura podem ser executados em qualquer ordem e o handler consegue processar o mesmo ID de pedido mais de uma vez com segurança. Dois workers que leem uma fila disputam o trabalho. Se o sistema de fulfillment e o de e-mail precisam de uma cópia, inscreva uma fila para cada sistema no tópico SNS. Um worker de e-mail lento deixa backlog na fila de e-mail sem bloquear fulfillment. EventBridge se encaixa quando as rotas dependem de vários campos. Por exemplo, uma regra pode enviar eventos de pedidos de um aplicativo específico a um destino de auditoria, enquanto outra trata eventos do armazém.

Um filtro de subscription SNS avalia message attributes, a menos que a subscription configure explicitamente `FilterPolicyScope` como `MessageBody`. Se o aplicativo gravar `total` no corpo JSON, defina o escopo do filtro como body ou publique `total` como message attribute e filtre por esse atributo. Enviar um evento diretamente ao SQS verifica o consumidor da fila. Para verificar a subscription de ponta a ponta, publique também no SNS e confirme que a queue policy permite ao ARN específico do tópico chamar `sqs:SendMessage`.

## Acompanhe uma mensagem pela fila de faturamento

O guia da AWS CLI fornece [exemplos de comandos Amazon SQS](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) para enviar, receber e excluir mensagens. Este walkthrough adapta as três operações a um job de fatura de exemplo. Os nomes de recursos e a saída são ilustrativos. O walkthrough não exige conta AWS nem instalação da CLI.

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "Envie, receba e confirme um job de fatura",
  "caption": "Sequência de comandos ilustrada e adaptada dos exemplos Amazon SQS para AWS CLI v2.",
  "trademark": "Amazon SQS e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada à AWS.",
  "nodes": [
    {"id": "send", "label": "Enviar", "sub": "send-message"},
    {"id": "receive", "label": "Receber", "sub": "receive-message"},
    {"id": "commit", "label": "Gravar fatura", "sub": "Order ORD-1042"},
    {"id": "delete", "label": "Confirmar", "sub": "delete-message"}
  ],
  "steps": [
    {"label": "Envie o job", "note": "O produtor envia um ID de pedido. O SQS atribui um MessageId.", "activeNodes": ["send"]},
    {"label": "Leia o job", "note": "A resposta contém o corpo, MessageId e o receipt handle desta entrega. A contagem de visibilidade começa.", "activeNodes": ["receive"]},
    {"label": "Grave a fatura", "note": "O worker confirma a fatura usando o ID de pedido estável. Se esta recepção expirar, uma entrega posterior pode consultar a fatura gravada.", "activeNodes": ["commit"]},
    {"label": "Exclua esta entrega", "note": "Depois que a fatura estiver durável, passe o receipt handle mais recente a delete-message. MessageId identifica a mensagem, mas não confirma uma recepção.", "activeNodes": ["delete"]}
  ]
}
```

Em um sandbox AWS, comece com uma fila standard existente. Substitua `queue_url` pela URL dela e use a Região proprietária da fila. O caller precisa de permissão para as três operações nessa fila. Use uma mensagem descartável porque o comando final a exclui. O número do pedido representa o identificador comercial real de um job.

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

O primeiro comando retorna um `MessageId`. O segundo retorna no máximo uma mensagem disponível com `Body` e `ReceiptHandle`. Outro worker pode receber o job primeiro, então uma resposta vazia é possível mesmo se o envio teve êxito. Repita o teste em uma fila sem outro consumidor se precisar acompanhar uma única entrega. A espera de dez segundos se aplica à solicitação de receive. O visibility timeout de sessenta segundos se aplica à mensagem retornada. Defina o timeout de resposta HTTP do cliente acima do tempo de polling.

Depois de salvar a fatura, use o `ReceiptHandle` copiado daquela resposta de receive para confirmar a mensagem. Quando um job for entregue novamente, use o receipt handle mais recente dessa entrega. O comando não produz saída no sucesso. Um receipt handle obsoleto pode parecer ter sido aceito sem excluir a mensagem.

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## Prepare o sistema para novas entregas e investigue pela fila

Suponha que o worker leia o pedido às 10:00:00 e grave a fatura às 10:00:16. Ele falha antes da solicitação de exclusão. Por volta das 10:01:00, depois de expirar o período de visibilidade, outro worker pode receber o mesmo job. O segundo worker usa o ID do pedido para encontrar a fatura concluída e confirma a própria entrega. Uma chave de banco exclusiva evita duas linhas de fatura quando os workers disputam. Outros efeitos, como enviar um e-mail de fatura, precisam de seu próprio tratamento seguro contra repetições.

Filas FIFO oferecem entrega ordenada dentro de um message group. Por exemplo, todas as mudanças de um pedido específico podem compartilhar um group ID, enquanto outros pedidos usam group IDs distintos. Uma fila FIFO deduplica envios durante seu intervalo de deduplicação de cinco minutos. Isso trata envios repetidos nesse intervalo. Um consumidor que perde o receipt ou falha depois do trabalho ainda pode ver a mensagem outra vez. Portanto, o registro da fatura ainda precisa tolerar tentativas repetidas.

Configure uma dead-letter queue quando a equipe precisar de um lugar para inspecionar jobs após várias recepções sem conclusão bem-sucedida. Por exemplo, defina `maxReceiveCount` como cinco e investigue um job com identificador de cliente inválido antes de enviá-lo de volta. Crie primeiro a dead-letter queue. Escolha um limite de recepções que dê tempo para falhas transitórias se recuperarem. Em filas standard, mantenha a retenção da dead-letter queue mais longa que a retenção da origem, pois o timestamp original de enfileiramento conta para expiração.

Durante um incidente, compare a idade do job mais antigo na fila com o prazo de negócio e examine o tempo de processamento e os erros do consumidor. Um backlog crescente durante uma promoção pode justificar mais workers. Um único job inválido pode precisar de uma correção de dados. Long polling reduz solicitações de receive vazias, mas polling mais lento não corrige um worker que expira repetidamente antes de confirmar seu trabalho.

:::predict A linha da fatura existe, mas o worker falhou antes de `delete-message`. O que acontece depois do visibility timeout?
O job fica elegível para ser recebido de novo. O próximo worker consulta o ID estável do pedido, reconhece a fatura gravada e exclui a mensagem usando o handle da própria resposta de receive.
:::

:::exam-lens Decida qual limite precisa mudar
Use uma fila para armazenar trabalho temporariamente, um tópico para entregar cópias a subscribers independentes e um event bus quando regras de roteamento selecionam destinos conforme o evento. Quando uma opção promete que uma configuração de visibilidade elimina todos os efeitos duplicados, procure a estratégia de idempotência do consumidor. Se a questão exigir ordem, identifique quais mensagens precisam ficar juntas antes de escolher o message group.
:::
