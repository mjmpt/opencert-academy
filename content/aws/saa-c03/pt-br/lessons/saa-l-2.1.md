---
id: saa-l-2.1
exam: saa-c03
lang: pt-br
title: "Baixo acoplamento: SQS, SNS, EventBridge e projeto orientado a eventos"
summary: "Desacople os componentes da aplicação com filas, tópicos e barramentos de eventos, para que cada parte possa escalar, falhar e mudar por conta própria."
---

## Cenário

Uma loja online processa pedidos em uma única aplicação web monolítica. Quando o provedor de pagamento fica lento, o checkout trava. Quando a equipe de marketing faz uma promoção, os mesmos servidores que renderizam as páginas também geram faturas e enviam e-mails, e caem. Uma mudança no código de faturas exige a implantação completa de toda a aplicação. Você foi chamado para reestruturar o fluxo de pedidos, para que um componente lento ou com falha não pare os outros e para que cada parte escale sozinha.

## O que você precisa saber

### Acoplamento forte e por que ele prejudica

Dois componentes estão **fortemente acoplados** quando um chama o outro diretamente e espera pela resposta. Se o chamado está lento, quem chamou também fica lento. Se o chamado está fora do ar, quem chamou falha. Os dois precisam escalar juntos. O **baixo acoplamento** (loose coupling) coloca um intermediário entre eles. O remetente entrega uma mensagem e segue em frente. O receptor a processa quando pode. Cada lado pode falhar, escalar, ser implantado e ser substituído de forma independente. O baixo acoplamento é um princípio central de confiabilidade e desempenho do Well-Architected Framework.

### Filas: Amazon SQS

O Amazon SQS é uma fila de mensagens totalmente gerenciada. Um produtor envia mensagens, os consumidores fazem polling para buscá-las, processam-nas e as excluem. A fila armazena as mensagens de forma durável em várias Zonas de Disponibilidade. Ideias principais:

- **Filas padrão** oferecem taxa de transferência quase ilimitada, entrega pelo menos uma vez (at-least-once) e ordenação por melhor esforço. Os consumidores precisam ser idempotentes, porque uma mensagem pode chegar duas vezes.
- **Filas FIFO** preservam a ordem dentro de um grupo de mensagens e suportam processamento exatamente uma vez (com deduplicação), com taxa de transferência menor que as filas padrão. Os nomes terminam em `.fifo`.
- **Tempo de visibilidade** (visibility timeout) oculta uma mensagem dos outros consumidores enquanto um deles a processa. Se o consumidor não a excluir a tempo, ela reaparece. Defina um valor maior que o tempo de processamento.
- **Long polling** (`ReceiveMessageWaitTimeSeconds`, de até 20 segundos) reduz respostas vazias e custo.
- **Fila de mensagens mortas** (dead-letter queue, DLQ) recebe as mensagens que falharam no processamento após um número definido de tentativas (`maxReceiveCount`). Use-a para isolar mensagens problemáticas e para disparar alarmes sobre falhas.
- **Filas de atraso** (delay queues) e temporizadores de mensagem adiam a entrega. A retenção é configurável de um minuto a 14 dias.

Uma fila também funciona como buffer. Quando o produtor é mais rápido que os consumidores, as mensagens se acumulam e a métrica de **profundidade da fila** (queue depth) sobe. Um grupo de Auto Scaling pode escalar os consumidores pelo número de mensagens por instância.

### Tópicos: Amazon SNS

O Amazon SNS é um serviço de publicação e assinatura (publish/subscribe). Um publicador envia uma mensagem para um **tópico**, e o SNS entrega uma cópia a cada assinante: filas SQS, funções Lambda, endpoints HTTP, e-mail, SMS e notificações push para celular. Isso é o **fan-out**. O padrão comum é o SNS para várias filas SQS, de modo que cada sistema a jusante tenha o próprio buffer durável e o próprio comportamento de nova tentativa. A **filtragem de mensagens** permite que um assinante receba somente as mensagens cujos atributos correspondam à política de filtro dele. Os tópicos FIFO do SNS mantêm a ordem e fazem deduplicação para filas FIFO.

### Eventos: Amazon EventBridge

O EventBridge é um barramento de eventos sem servidor. Os eventos vêm de serviços da AWS (por exemplo, uma mudança de estado de uma EC2 ou um achado do GuardDuty), das suas aplicações e de parceiros SaaS. **Regras** correspondem a eventos por padrões e os roteiam para alvos (Lambda, SQS, Step Functions, destinos de API e muitos outros). O EventBridge também oferece o **Scheduler** para tarefas com padrão cron ou únicas, e o **Pipes** para integrações ponto a ponto com filtragem e enriquecimento. Escolha o EventBridge quando precisar de roteamento rico pelo conteúdo do evento, de muitos eventos de serviços da AWS, de integração SaaS ou de esquemas, e o SNS quando precisar de fan-out de alto volume da mesma mensagem para muitos endpoints.

### Comparando os serviços

| Necessidade | Serviço | Por quê |
|---|---|---|
| Armazenar trabalho em buffer para que os consumidores escalem e façam novas tentativas | SQS | Modelo de pull, durável, métrica de backlog |
| Transmitir uma mensagem para muitos assinantes | SNS | Modelo de push, fan-out, filtragem |
| Rotear eventos pelo conteúdo, reagir a eventos da AWS ou de SaaS | EventBridge | Regras, alvos, registro de esquemas |
| Ordenação estrita e deduplicação | SQS FIFO ou SNS FIFO | IDs de grupo de mensagens |
| Stream com repetição e vários leitores | Kinesis Data Streams | Tratado nas lições de ingestão de dados |

### Arquitetura orientada a eventos

Em um projeto orientado a eventos, os componentes emitem eventos que descrevem algo que aconteceu ("OrderPlaced", pedido realizado), e outros reagem. Os produtores não sabem quem consome o evento. Novos consumidores podem ser adicionados sem mudar o produtor. As contrapartidas são a consistência eventual, um rastreamento mais difícil (use o X-Ray e IDs de correlação) e a necessidade de manipuladores idempotentes.

## Como funciona na prática

Reestruturação da loja:

1. A camada web valida o pedido, grava-o no DynamoDB, publica um evento `OrderPlaced` em um tópico do SNS e então devolve a página de confirmação.
2. O tópico faz fan-out para três filas SQS: `payments`, `invoices` e `emails`. Cada uma tem uma DLQ com `maxReceiveCount` igual a 5.
3. Um grupo de consumidores de instâncias EC2 (ou de funções Lambda) lê cada fila. Os workers de faturas escalam pelo backlog por instância. Faturas lentas não atrasam mais o checkout.
4. Um alarme do CloudWatch observa `ApproximateAgeOfOldestMessage` de cada fila e a profundidade da DLQ.
5. O EventBridge roteia o evento `OrderShipped` do sistema do armazém para a fila de e-mails e para uma função Lambda de análise.

Crie uma fila com DLQ pela CLI:

```bash
aws sqs create-queue --queue-name invoices-dlq
aws sqs create-queue --queue-name invoices \
  --attributes '{"VisibilityTimeout":"120","ReceiveMessageWaitTimeSeconds":"20","RedrivePolicy":"{\"deadLetterTargetArn\":\"arn:aws:sqs:eu-west-1:111122223333:invoices-dlq\",\"maxReceiveCount\":\"5\"}"}'
```

Assinando uma fila a um tópico com filtro pelo valor do pedido:

```bash
aws sns subscribe --topic-arn arn:aws:sns:eu-west-1:111122223333:orders \
  --protocol sqs --notification-endpoint arn:aws:sqs:eu-west-1:111122223333:invoices \
  --attributes '{"FilterPolicy":"{\"total\":[{\"numeric\":[\">=\",100]}]}"}'
```

A fila também precisa de uma política de fila que permita ao tópico enviar mensagens para ela.

## Armadilhas comuns

- **Tempo de visibilidade menor que o tempo de processamento.** A mensagem reaparece e é processada duas vezes. Torne os manipuladores idempotentes de qualquer forma.
- **Usar SQS padrão quando a ordem importa.** Use FIFO com um ID de grupo de mensagens e aceite a taxa de transferência menor.
- **Não ter fila de mensagens mortas.** Uma única mensagem problemática entra em loop para sempre e esconde problemas reais.
- **Usar short polling em todo lugar.** Ele devolve respostas vazias e custa mais. Use long polling.
- **Chamar serviços a jusante de forma síncrona "só desta vez".** Uma única chamada síncrona traz o acoplamento de volta.
- **Esquecer a política de fila para o SNS.** A assinatura existe, mas a entrega falha silenciosamente.

## Foco do exame

- Identifique o serviço de desacoplamento pelo requisito: buffer (SQS), fan-out (SNS), roteamento de eventos (EventBridge).
- Escolha filas padrão ou FIFO, e configure corretamente o tempo de visibilidade, a DLQ e o long polling.
- Combine SNS e SQS para fan-out com novas tentativas independentes.
- Escale os consumidores pela profundidade da fila, e não só pela CPU.
- Explique os benefícios de um projeto orientado a eventos e a necessidade de idempotência.

## Resumo

- O baixo acoplamento permite que os componentes falhem, escalem e sejam implantados de forma independente.
- O SQS armazena trabalho em buffer (pull). O SNS faz fan-out de mensagens (push). O EventBridge roteia eventos pelo conteúdo.
- Filas padrão são pelo menos uma vez e sem ordem. Filas FIFO são ordenadas e deduplicadas.
- Filas de mensagens mortas e alarmes tornam as falhas visíveis.
- A profundidade da fila orienta o escalonamento dos consumidores.
- Sistemas orientados a eventos precisam de manipuladores idempotentes e de bom rastreamento.
