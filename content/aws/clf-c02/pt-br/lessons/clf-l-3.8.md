---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: pt-br
title: "Outros serviços no escopo: mensageria, aplicações de negócio, ferramentas de desenvolvedor, computação para o usuário final e IoT"
summary: "SQS, SNS e EventBridge para desacoplamento, Amazon Connect e Amazon SES para necessidades de negócio, CodeBuild, CodePipeline e X-Ray para desenvolvedores, WorkSpaces, Amplify e AWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

A empresa de e-commerce tem um problema: o serviço de pedidos trava sempre que o sistema do armazém fica lento, porque cada pedido espera a resposta do armazém antes de confirmar ao cliente. O atendimento quer uma central de contato em nuvem no lugar do antigo sistema telefônico. O marketing precisa enviar e-mails de confirmação de pedido em grande volume. Terceirizados em outro país precisam de uma área de trabalho Windows com as ferramentas da empresa, sem receber notebooks. Os desenvolvedores querem builds automatizados e uma forma de ver qual parte do checkout está lenta. A equipe de plataforma recebe os cinco pedidos na mesma reunião de planejamento de sprint.

## O que você precisa saber

### Integração de aplicações

Desacoplar significa que os componentes se comunicam por um buffer ou um broker, em vez de chamar uns aos outros diretamente. Se uma parte ficar lenta ou falhar, as outras continuam funcionando.

| Serviço | Padrão | Como funciona | Exemplo |
|---|---|---|---|
| **Amazon SQS** | **Fila** | Um produtor envia mensagens para uma fila; um consumidor as puxa quando pode e as apaga depois de processar | Pedidos esperam em uma fila até o armazém pegá-los |
| **Amazon SNS** | **Publicação e assinatura** | Um publicador envia uma mensagem para um tópico; o SNS envia cópias a cada assinante (e-mail, SMS, HTTP, SQS, Lambda) | "Pedido enviado" vai para o cliente e para a análise ao mesmo tempo |
| **Amazon EventBridge** | **Barramento de eventos** | Eventos de serviços da AWS, das suas aplicações e de parceiros SaaS são comparados com regras e roteados para destinos | Quando um pagamento falha, iniciar uma função Lambda |

O SQS oferece **filas padrão**, com throughput muito alto, e **filas FIFO**, que mantêm a ordem dentro de grupos de mensagens e oferecem deduplicação de envios no intervalo de cinco minutos. Essa deduplicação evita certos envios repetidos elegíveis nesse intervalo; ela não garante que o efeito comercial seja executado uma única vez. A fila guarda mensagens durante o período de retenção configurado, então um consumidor lento pode alcançar o atraso depois. Se um worker recebe uma mensagem e não a exclui antes do fim do visibility timeout, a mensagem pode reaparecer e ser entregue novamente. Use o ID do pedido como chave idempotente para que uma repetição não duplique cobrança, separação de estoque ou e-mail.

### Aplicações de negócio

- O **Amazon Connect** é uma central de contato em nuvem para voz e chat. Você paga pelo que usa, sem hardware de telefonia. Ele pode usar bots do Amazon Lex para autoatendimento.
- O **Amazon Simple Email Service (Amazon SES)** envia e-mails transacionais e de marketing em grande volume, e também pode receber e-mails.

### Ferramentas para desenvolvedores

| Serviço | Função |
|---|---|
| **AWS CodeBuild** | Compila o código-fonte, executa testes e gera artefatos de build, sem servidores de build para gerenciar |
| **AWS CodePipeline** | Automatiza o fluxo de liberação, do código-fonte ao build, ao teste e à implantação |
| **AWS CodeDeploy** | Automatiza implantações em EC2, servidores locais, Lambda e ECS |
| **AWS X-Ray** | Rastreia requisições por uma aplicação distribuída para encontrar componentes lentos ou com falha |

### Computação para o usuário final

- O **Amazon WorkSpaces** oferece áreas de trabalho virtuais, Windows ou Linux, que os usuários acessam de quase qualquer dispositivo. Os dados ficam na AWS, não no dispositivo.
- A família WorkSpaces também inclui o streaming de aplicações, que transmite aplicações de desktop individuais para um navegador, e o **Amazon WorkSpaces Secure Browser**, um navegador gerenciado para acessar sites internos e aplicações SaaS a partir de dispositivos não gerenciados.

### Front end, mobile e IoT

- O **AWS Amplify** cria, hospeda e escala aplicações web, com banco de dados Postgres gerenciado e login de usuários conectados a serviços da AWS.
- O **AWS AppSync** oferece APIs GraphQL gerenciadas para aplicações.
- O **AWS IoT Core** conecta dispositivos à nuvem, permite que eles enviem e recebam mensagens de forma segura e roteia seus dados para outros serviços da AWS.

### Capacitação do cliente

A tarefa do exame também lista a capacitação do cliente, ou seja, o AWS Support. Ele é tratado na aula de suporte.

### Por que o desacoplamento importa para a confiabilidade

Em um projeto fortemente acoplado, cada chamada espera o próximo componente responder. Um armazém lento deixa lento o serviço de pedidos, e um armazém travado derruba o serviço de pedidos. Uma fila quebra essa cadeia. O serviço de pedidos só precisa que a fila aceite a mensagem, e o SQS é um serviço gerenciado e altamente disponível, então o serviço de pedidos continua funcionando durante a queda do armazém. Este é o princípio de projeto de desacoplar componentes do Well-Architected Framework, aplicado com um serviço gerenciado em vez de código próprio.

### Como as ferramentas de desenvolvedor se encaixam

Um fluxo típico de liberação começa quando um desenvolvedor faz merge do código. O CodePipeline detecta a mudança no repositório de código-fonte e inicia o pipeline. O CodeBuild compila o código e executa os testes unitários. Se os testes passam, o CodeDeploy ou outra ação de implantação libera a nova versão, geralmente primeiro para um estágio de teste e depois para produção, após uma aprovação. O X-Ray então mostra como a nova versão se comporta com tráfego real. Cada ferramenta faz um trabalho, e juntas substituem uma lista manual de liberação.

## Como funciona na prática


```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "Integração de aplicações AWS (SQS e SNS)",
  "title": "Desacople pedidos de checkout com Amazon SQS e distribua alertas de envio com Amazon SNS",
  "caption": "Amazon SQS armazena mensagens de pedidos para que um armazém lento não interrompa o checkout. Amazon SNS publica um evento de envio para vários assinantes.",
  "trademark": "Diagrama arquitetural original do OpenCert Academy, baseado na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "nodes": [
    {
      "id": "ord",
      "role": "Produtor",
      "label": "API de pedidos do checkout"
    },
    {
      "id": "sqs",
      "role": "Fila consumida por pull",
      "label": "Amazon SQS"
    },
    {
      "id": "wh",
      "role": "Consumidor",
      "label": "Worker do armazém"
    },
    {
      "id": "sns",
      "role": "Distribuição pub/sub",
      "label": "Tópico do Amazon SNS"
    },
    {
      "id": "sub",
      "role": "Assinantes",
      "label": "E-mail SES do cliente + análise"
    }
  ],
  "edges": [
    {
      "from": "ord",
      "to": "sqs",
      "label": "send-message"
    },
    {
      "from": "sqs",
      "to": "wh",
      "label": "consulta no próprio ritmo"
    },
    {
      "from": "wh",
      "to": "sns",
      "label": "publica envio"
    },
    {
      "from": "sns",
      "to": "sub",
      "label": "distribuição push"
    }
  ],
  "steps": [
    {
      "label": "1. Armazene pedidos de forma assíncrona (Amazon SQS)",
      "note": "O checkout coloca cada pedido no Amazon SQS e confirma o recebimento. A fila FIFO ordena mensagens dentro de um grupo e elimina envios duplicados no intervalo configurado de cinco minutos. Os consumidores ainda precisam tornar os efeitos do pedido idempotentes.",
      "activeNodes": [
        "ord",
        "sqs"
      ],
      "activeEdge": "ord->sqs",
      "states": {
        "sqs": "Pedidos armazenados na fila"
      },
      "badge": "Se o armazém parar, os pedidos aguardam no SQS em vez de interromper o checkout."
    },
    {
      "label": "2. Consuma e processe em um ritmo sustentável (worker do armazém)",
      "note": "Workers do armazém consultam o SQS, processam pedidos no próprio ritmo e excluem cada mensagem concluída. Se a mensagem não for excluída antes de expirar o visibility timeout, ela pode voltar a ser entregue; a aplicação deve tolerar a repetição.",
      "activeNodes": [
        "sqs",
        "wh"
      ],
      "activeEdge": "sqs->wh",
      "states": {
        "wh": "Consulta e exclusão de mensagens"
      },
      "badge": "SQS usa fila pull; SNS usa publicação e assinatura push."
    },
    {
      "label": "3. Distribua eventos de envio a vários consumidores (Amazon SNS)",
      "note": "Depois do envio, o armazém publica uma vez no tópico Amazon SNS. O tópico envia o evento ao fluxo de e-mail Amazon SES e à fila de análise sem exigir alteração no código do armazém.",
      "activeNodes": [
        "wh",
        "sns",
        "sub"
      ],
      "activeEdge": "sns->sub",
      "states": {
        "sns": "1 publicação -> N destinos"
      },
      "badge": "Use Amazon EventBridge para rotear eventos estruturados da AWS e de parceiros SaaS por regras."
    }
  ]
}
```

```bash
# Inspecione apenas contagens aproximadas. Isso não recebe nem exclui mensagens.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```


A equipe de plataforma responde aos cinco pedidos.

### Desacoplando o serviço de pedidos

Antes, o serviço de pedidos chamava a API do armazém e esperava. Agora ele grava uma mensagem em uma fila e confirma o pedido ao cliente de imediato.

O worker do armazém consulta a fila, processa cada pedido e apaga a mensagem:

Se o armazém ficar lento, as mensagens esperam na fila. O serviço de pedidos não trava mais, e nenhum pedido se perde.

### Distribuição com o SNS

Quando um pedido é enviado, o armazém publica uma mensagem em um tópico do SNS. O tópico tem dois assinantes: um endpoint de e-mail para o cliente e uma fila SQS para a análise. Uma publicação, duas entregas, e acrescentar um terceiro assinante depois não exige mudança de código no armazém.

### Encontrando a etapa lenta do checkout

Os desenvolvedores ativam o rastreamento do X-Ray na API de checkout e nas suas funções Lambda. O mapa de serviços do X-Ray mostra que 80 por cento do tempo do checkout é gasto esperando uma chamada de cálculo de imposto, que a equipe passa a armazenar em cache.

### Ler a saúde da fila sem consumir pedidos

`ApproximateNumberOfMessages` estima mensagens disponíveis para recebimento, `ApproximateNumberOfMessagesNotVisible` estima as que estão em processamento e `ApproximateNumberOfMessagesDelayed` estima as que ainda não estão disponíveis por atraso. Os valores são aproximados porque o SQS é distribuído; eles orientam tendências de backlog, mas não comprovam que existam exatamente 42 pedidos únicos nem que uma transação comercial foi concluída. Após os produtores pararem, a consistência das contagens pode demorar pelo menos um minuto. Compare observações ao longo do tempo e verifique a saúde dos consumidores e a taxa de processamento.

A consulta `get-queue-attributes` é somente leitura e não recebe nem exclui mensagens. Evite `receive-message` para “inspecionar” uma fila: mesmo sem excluir a mensagem, a leitura pode torná-la invisível durante o visibility timeout e interferir em um worker de produção. Também não conclua que todos os pedidos terminaram porque a fila parece vazia. Uma mensagem pode estar em processamento, atrasada ou em um serviço subsequente. Uma fila de dead-letter vazia tampouco prova sucesso. Verifique a configuração de redrive e mantenha efeitos idempotentes no consumidor.


:::brief Pacote de sprint para plataforma de e-commerce
O checkout não deve esperar uma resposta síncrona do armazém. O chamado também pede alertas de envio para clientes e análise, rastreamento da etapa lenta do checkout, eventos de parceiros SaaS e uma leitura segura do backlog. Escolha cada serviço pelo padrão de comunicação e não consuma mensagens de produção para inspecionar contagens.
:::

:::predict Preveja antes de conferir: desenvolvedores precisam descobrir qual etapa de microsserviço causa 80% da latência do checkout e rotear eventos de falha de pagamento de um provedor SaaS externo a uma função AWS Lambda usando regras de correspondência. Quais são os dois serviços?
Use **AWS X-Ray** para rastreamento distribuído e **Amazon EventBridge** para corresponder e rotear eventos por regras.
:::

:::warning Confusões comuns de integração e ferramentas
SQS armazena mensagens para consumidores pull; SNS publica para assinantes; EventBridge corresponde eventos a regras e destinos. CodeBuild compila e testa, CodePipeline orquestra etapas de entrega e X-Ray rastreia requisições. Contagem aproximada de fila não prova entrega exata.
:::

:::exam-lens Pontos de verificação do CLF-C02 para clf-3.8
Associe Connect a central de contato, SES a e-mail, WorkSpaces a desktops virtuais, Amplify a aplicações web e IoT Core a dispositivos. Escolha ferramentas de desenvolvedor conforme build, pipeline, implantação ou rastreamento.
:::

:::predict Escolha a família de serviços
Uma equipe precisa guardar eventos de pedido até que um consumidor os processe; outra quer publicar um aviso de envio para vários assinantes. Use SQS para armazenar o trabalho e SNS para distribuir a publicação.
:::

:::warning Atributos da fila não provam o estado exato da entrega
As contagens de mensagens SQS são aproximadas e podem levar tempo para refletir mudanças. Não use `receive-message` como leitura de inventário: ele altera a visibilidade temporária da mensagem.
:::

:::exam-lens Objetivo CLF-C02 clf-3.8: identificar famílias de serviços
FIFO oferece ordenação dentro de grupos e deduplicação de envios no intervalo configurado, mas não garante efeitos comerciais únicos. Use tratamento idempotente no consumidor e escolha EventBridge para correspondência de eventos estruturados.
:::

## Armadilhas comuns

- **Usar o SNS quando um consumidor precisa processar cada mensagem no seu próprio ritmo.** O SNS empurra; o SQS guarda até o consumidor puxar.
- **Usar o SQS para enviar uma mensagem a muitos receptores.** Use a distribuição do SNS para várias filas ou endpoints.
- **Confundir EventBridge com SQS.** O EventBridge roteia eventos por regras para destinos; o SQS armazena mensagens para um consumidor.
- **Escolher o WorkSpaces quando o usuário precisa de apenas uma aplicação ou de um navegador.** O streaming de aplicações ou o WorkSpaces Secure Browser podem servir melhor.
- **Achar que o X-Ray compila código.** O X-Ray rastreia requisições; o CodeBuild compila e o CodePipeline orquestra as liberações.

## Foco do exame

- Escolha SQS, SNS ou EventBridge para desacoplamento, distribuição ou roteamento de eventos.
- Reconheça o Amazon Connect para central de contato e o Amazon SES para e-mail.
- Associe CodeBuild, CodePipeline, CodeDeploy e X-Ray às suas funções.
- Identifique o WorkSpaces e o WorkSpaces Secure Browser para computação do usuário final.
- Saiba que o AWS Amplify serve para hospedar e escalar aplicações web com banco de dados gerenciado e login, e o AWS IoT Core para conectar dispositivos.

## Resumo

- O SQS coloca mensagens em fila para que os componentes trabalhem no seu próprio ritmo; o SNS envia uma mensagem a muitos assinantes.
- O EventBridge roteia eventos da AWS, das suas aplicações e de parceiros SaaS por meio de regras.
- O Amazon Connect é uma central de contato em nuvem; o Amazon SES envia e-mails em grande volume.
- O CodeBuild compila, o CodePipeline automatiza as liberações e o X-Ray rastreia requisições.
- O WorkSpaces oferece áreas de trabalho virtuais; o Amplify cria e hospeda aplicações web; o IoT Core conecta dispositivos.
