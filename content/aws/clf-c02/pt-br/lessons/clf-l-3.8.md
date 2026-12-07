---
id: clf-l-3.8
exam: clf-c02
lang: pt-br
title: "Outros serviços no escopo: mensageria, aplicações de negócio, ferramentas de desenvolvedor, computação para o usuário final e IoT"
summary: "SQS, SNS e EventBridge para desacoplamento, Amazon Connect e Amazon SES para necessidades de negócio, CodeBuild, CodePipeline e X-Ray para desenvolvedores, WorkSpaces, Amplify e AWS IoT Core."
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

O SQS oferece **filas padrão**, com throughput muito alto, e **filas FIFO**, que mantêm a ordem e processam cada mensagem uma vez. A fila guarda as mensagens por um período de retenção que você define, então um consumidor lento alcança o atraso depois, em vez de perder trabalho.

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

A equipe de plataforma responde aos cinco pedidos.

```text
Pedido                         Serviço                   Observações
Serviço de pedidos trava       Fila Amazon SQS           Serviço de pedidos envia,
                                                         armazém consome
Notificações de pedido         Tópico Amazon SNS         E-mail do cliente mais fila
                                                         de análise
Central de contato em nuvem    Amazon Connect            Bot Lex para "onde está meu pedido"
E-mails de confirmação         Amazon SES                Domínio de envio verificado
Áreas de trabalho terceiros    Amazon WorkSpaces         Pacote Windows, imagem com
                                                         ferramentas da empresa
Builds e checkout lento        CodePipeline, CodeBuild,  Pipeline a cada merge;
                               AWS X-Ray                 rastros das requisições de checkout
```

### Desacoplando o serviço de pedidos

Antes, o serviço de pedidos chamava a API do armazém e esperava. Agora ele grava uma mensagem em uma fila e confirma o pedido ao cliente de imediato.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

O worker do armazém consulta a fila, processa cada pedido e apaga a mensagem:

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

Se o armazém ficar lento, as mensagens esperam na fila. O serviço de pedidos não trava mais, e nenhum pedido se perde.

### Distribuição com o SNS

Quando um pedido é enviado, o armazém publica uma mensagem em um tópico do SNS. O tópico tem dois assinantes: um endpoint de e-mail para o cliente e uma fila SQS para a análise. Uma publicação, duas entregas, e acrescentar um terceiro assinante depois não exige mudança de código no armazém.

### Encontrando a etapa lenta do checkout

Os desenvolvedores ativam o rastreamento do X-Ray na API de checkout e nas suas funções Lambda. O mapa de serviços do X-Ray mostra que 80 por cento do tempo do checkout é gasto esperando uma chamada de cálculo de imposto, que a equipe passa a armazenar em cache.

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
