---
id: saa-l-2.1
exam: saa-c03
lang: pt-br
title: "Baixo acoplamento: SQS, SNS, EventBridge e projeto orientado a eventos"
summary: "Desacople os componentes da aplicação com filas, tópicos e barramentos de eventos, para que cada parte possa escalar, falhar e mudar por conta própria."
---

:::brief Incidente no checkout: o processo de faturamento parou
Uma loja online aceita pedidos, mas também gera a fatura e envia uma confirmação antes de responder ao navegador. Durante uma promoção, todos os processos de faturamento ficam ocupados. Os clientes recebem um erro de tempo limite e tentam comprar novamente. A equipe de pagamentos observa duas tentativas para alguns pedidos. A solicitação de mudança pede que o checkout confirme o registro durável do pedido enquanto os processos em segundo plano esvaziam a fila. A confirmação deve indicar se o pedido está com pagamento pendente ou concluído.
:::

## Separe a aceitação do pedido do processamento em segundo plano

Valide os dados e decida se o pedido pode ser aceito enquanto atende à solicitação do cliente. Um pedido aceito precisa de um registro durável. Se a autorização ocorrer de forma assíncrona, informe que o pagamento está pendente. Quando o pagamento for confirmado, o faturamento e o envio de e-mail podem começar de forma independente. Confirmar o pagamento antes de receber o resultado da autorização é um erro do sistema, mesmo que a fila funcione como configurado.

Publicar um evento e gravar um pedido são operações separadas. Se o pedido for gravado e a publicação falhar, os outros sistemas não recebem o evento sem uma nova tentativa do produtor. Uma opção é gravar o pedido e um registro de saída, chamado outbox, na mesma transação. Outro processo publica o evento no serviço de mensagens e registra o envio. Se houver uma nova tentativa entre a publicação e o registro de sucesso, a entrega pode se repetir. Use um ID estável do pedido ou do evento para que o consumidor reconheça repetições. Com o registro durável, a equipe de suporte também consegue conferir o estado do pedido sem consultar a fila.

## Escolha o serviço conforme a necessidade do consumidor

| Requisito | Serviço | O que verificar |
|---|---|---|
| Guardar tarefas de faturamento até que haja capacidade | Amazon SQS | O consumidor processa o item e o exclui explicitamente após o sucesso |
| Entregar o mesmo evento ao faturamento e às notificações de forma independente | Amazon SNS com filas SQS inscritas separadamente | Cada equipe recebe uma cópia em sua própria fila e controla suas novas tentativas |
| Encaminhar eventos do armazém a destinos diferentes de acordo com os campos | Amazon EventBridge | O evento corresponde ao padrão da regra e chega ao destino previsto |

Uma fila padrão do SQS é um bom ponto de partida quando as faturas podem ser geradas em qualquer ordem e o consumidor consegue processar o mesmo ID de pedido mais de uma vez sem duplicar o resultado. Dois processos que leem da mesma fila concorrem pelo trabalho. Se a expedição e o serviço de e-mail precisarem de uma cópia cada, inscreva uma fila para cada sistema no tópico SNS. Assim, um processo de e-mail lento acumula itens em sua própria fila sem atrasar a expedição. Use o EventBridge quando o encaminhamento depender de vários campos. Uma regra pode enviar eventos de pedidos de uma aplicação para um destino de auditoria, enquanto outra trata os eventos do armazém.

Um filtro de assinatura do SNS avalia os atributos da mensagem, a menos que a assinatura configure `FilterPolicyScope` como `MessageBody`. Se a aplicação gravar `total` no corpo JSON, defina o escopo do filtro como o corpo ou publique `total` como atributo e filtre por esse atributo. Enviar um evento diretamente ao SQS testa o consumidor da fila. Para testar a assinatura de ponta a ponta, publique também no SNS e confirme que a política da fila permite que o ARN do tópico específico chame `sqs:SendMessage`.

## Acompanhe uma mensagem pela fila de faturamento

O guia da AWS CLI traz [exemplos de comandos para o Amazon SQS](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) para enviar, receber e excluir mensagens. Este passo a passo adapta as três operações ao processamento de uma fatura. Os nomes dos recursos e as saídas são ilustrativos. Você pode acompanhar a sequência sem uma conta na AWS e sem instalar a CLI.

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "Envie, receba e confirme uma tarefa de faturamento",
  "caption": "Sequência ilustrada de comandos adaptada dos exemplos do Amazon SQS para a AWS CLI v2.",
  "trademark": "Amazon SQS e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. A OpenCert Academy não tem vínculo com a AWS.",
  "nodes": [
    {"id": "send", "label": "Enviar", "sub": "send-message"},
    {"id": "receive", "label": "Receber", "sub": "receive-message"},
    {"id": "commit", "label": "Gravar a fatura", "sub": "Pedido ORD-1042"},
    {"id": "delete", "label": "Confirmar", "sub": "delete-message"}
  ],
  "steps": [
    {"label": "Envie a tarefa", "note": "O produtor envia um ID de pedido. O SQS atribui um MessageId.", "activeNodes": ["send"]},
    {"label": "Leia a tarefa", "note": "A resposta contém o corpo, o MessageId e o identificador de recebimento desta entrega. O prazo de visibilidade começa.", "activeNodes": ["receive"]},
    {"label": "Grave a fatura", "note": "O processo grava a fatura com o ID estável do pedido. Se o prazo de recebimento expirar, o processo da próxima entrega poderá localizar a fatura gravada.", "activeNodes": ["commit"]},
    {"label": "Exclua a mensagem desta entrega", "note": "Depois de gravar a fatura de forma durável, informe o identificador de recebimento mais recente em delete-message. O MessageId identifica a mensagem, mas não confirma o recebimento.", "activeNodes": ["delete"]}
  ]
}
```

Em um ambiente de testes na AWS, comece com uma fila padrão já criada. Substitua `queue_url` pelo URL da fila e use a Região à qual ela pertence. A identidade usada no teste precisa de permissão para as três operações nessa fila. Use uma mensagem descartável, pois o último comando a exclui. O número do pedido representa o identificador usado pelo sistema de vendas.

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

O primeiro comando retorna um `MessageId`. O segundo retorna, no máximo, uma mensagem disponível com `Body` e `ReceiptHandle`. Outro processo pode recebê-la primeiro, então a resposta pode vir vazia mesmo que o envio tenha funcionado. Repita o teste em uma fila sem outro consumidor para acompanhar uma única entrega. A espera de dez segundos se aplica à solicitação de recebimento. O prazo de visibilidade de sessenta segundos se aplica à mensagem recebida. Configure o limite de tempo da resposta HTTP do cliente acima da espera de recebimento.

Após gravar a fatura, confirme a entrega com o `ReceiptHandle` copiado da resposta de recebimento. Se a mensagem for entregue novamente, use o novo identificador gerado para a entrega mais recente. O comando não produz saída em caso de sucesso. Um identificador antigo pode retornar sucesso sem excluir a mensagem.

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## Prepare o sistema para novas entregas e investigue pela fila

Suponha que o processo leia o pedido às 10:00:00 e grave a fatura às 10:00:16. Ele falha antes de solicitar a exclusão. Por volta de 10:01:00, depois que o prazo de visibilidade vence, outro processo pode receber a mesma tarefa. Esse processo usa o ID do pedido para localizar a fatura já gravada e confirmar a sua própria entrega. Uma chave exclusiva no banco impede que a disputa entre dois processos crie duas linhas de fatura. Outros efeitos, como o envio da fatura por e-mail, também precisam tolerar repetições.

Filas FIFO preservam a ordem dentro de cada grupo de mensagens. Todas as mudanças de um pedido, por exemplo, podem compartilhar um ID de grupo, enquanto outros pedidos usam IDs diferentes. Uma fila FIFO deduplica envios repetidos dentro de uma janela de cinco minutos. Isso resolve as novas tentativas de envio nesse intervalo. Um consumidor que perde o identificador de recebimento ou falha depois de gravar os dados pode receber a mensagem novamente. O faturamento ainda precisa lidar com novas entregas.

Configure uma fila de mensagens mortas quando a equipe precisar examinar tarefas recebidas várias vezes sem conclusão. Por exemplo, configure `maxReceiveCount` como cinco e investigue uma mensagem com identificador de cliente inválido antes de reenviá-la. Crie primeiro a fila de mensagens mortas. Escolha um limite de recebimentos que dê tempo para a recuperação de falhas transitórias. Para filas padrão, use um prazo de retenção maior na fila de mensagens mortas, pois o tempo de retenção usa a data de entrada original.

Em um incidente, compare a idade da tarefa mais antiga com o prazo de faturamento e examine o tempo de processamento e os erros do consumidor. Se o volume de tarefas pendentes crescer durante uma promoção, pode ser necessário aumentar o número de processos. Uma única tarefa inválida pode exigir uma correção de dados. O long polling reduz solicitações de recebimento que retornam vazias, mas esperar mais não resolve a expiração do prazo de um processo que ainda não gravou a fatura.

:::predict A fatura já existe, mas o processo falhou antes de `delete-message`. O que acontece depois que o prazo de visibilidade vence?
A tarefa volta a ficar disponível para recebimento. O próximo processo consulta o ID estável do pedido, reconhece a fatura já gravada e exclui a mensagem usando o identificador da sua própria entrega.
:::

:::exam-lens Identifique o ponto de integração que precisa mudar
Use uma fila para guardar trabalho, um tópico para entregar cópias a assinantes independentes e um barramento de eventos para escolher destinos com base em regras sobre o evento. Se uma opção disser que uma configuração de visibilidade elimina todos os efeitos duplicados, procure a estratégia de idempotência do consumidor. Se o requisito for manter a ordem, identifique quais mensagens devem ficar juntas antes de escolher o grupo.
:::
