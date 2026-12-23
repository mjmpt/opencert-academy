---
id: dva3-l-1.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: pt-br
title: 'Padrões de aplicação na AWS: acoplamento, estado e síncrono versus assíncrono'
summary: Como escolher entre monólito, microsserviços, orientado a eventos, coreografia e orquestração, e por que projetos stateless, pouco acoplados e assíncronos resistem melhor a falhas.
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain1.html
  title: DVA-C03 exam guide, Domain 1 (AWS)
  checked: 2026-12-13
  expect:
  - tightly coupled
  - loosely coupled
  - AI-assisted development tools
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions (AWS Lambda)
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What is Amazon EventBridge?
  checked: 2026-12-13
  expect:
  - event bus
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is Step Functions?
  checked: 2026-12-13
  expect:
  - state machine
---

:::brief O checkout de pedidos trava por acoplamento síncrono
Uma pequena loja vende pela web e roda toda a aplicação como um único grande programa em um único servidor. O código dos pedidos, o gerador de PDF da nota fiscal e o envio de e-mails ficam no mesmo processo. Na Black Friday o gerador de PDF fica lento, as threads da web ficam esperando por ele e os clientes veem timeouts no checkout, mesmo com o pagamento já aprovado. Seu gestor pede um projeto em que uma etapa lenta da nota fiscal não consiga travar um pedido. Para isso você precisa do vocabulário do primeiro domínio da prova para desenvolvedores: padrões de arquitetura, estado, acoplamento e chamadas síncronas versus assíncronas.
:::

## Escolher acoplamento, estado e limites síncronos versus assíncronos

### Monolito e microsserviços

Uma aplicação **monolítica** é entregue como uma única unidade. Uma implantação contém tudo. No começo isso é simples de construir e testar, mas uma mudança em uma funcionalidade exige reimplantar tudo, e um componente lento pode deixar o resto sem recursos.

Um projeto de **microsserviços** divide a aplicação em serviços pequenos, cada um responsável por uma tarefa e pelos próprios dados, conversando entre si por APIs ou mensagens. As equipes implantam os serviços no próprio ritmo. O preço é ter mais partes móveis: chamadas de rede falham, as versões precisam continuar compatíveis e você precisa de rastreamento para acompanhar uma requisição por vários serviços. Na AWS, os serviços costumam ser construídos com funções do AWS Lambda, contêineres no Amazon ECS ou no Amazon EKS, ou uma combinação dessas opções.

### Com estado e sem estado

Um componente **com estado** (stateful) guarda informações sobre um cliente entre requisições, dentro da própria memória ou do próprio disco. Um exemplo é uma sessão de login guardada na memória RAM do servidor web. Se esse servidor cair, ou se o balanceador de carga mandar a próxima requisição para outro servidor, o estado se perde.

Um componente **sem estado** (stateless) não guarda nada entre requisições. Qualquer instância pode atender qualquer requisição, porque tudo o que ela precisa chega junto com a requisição ou está em um armazenamento compartilhado. Componentes sem estado escalam adicionando cópias e se recuperam substituindo uma cópia. O AWS Lambda é construído com essa ideia: cada invocação pode rodar em um ambiente de execução diferente, então você não deve depender da memória local nem que o diretório `/tmp` sobreviva. Coloque o estado compartilhado em um serviço feito para isso: Amazon DynamoDB para registros, Amazon ElastiCache para dados de sessão de acesso rápido, Amazon S3 para arquivos.

### Acoplamento forte e fraco

Dois componentes estão **fortemente acoplados** quando um precisa que o outro esteja no ar, em um endereço conhecido, usando um formato exato e respondendo rápido. Se o código dos pedidos chama o gerador de notas fiscais diretamente, o código dos pedidos está fortemente acoplado a ele.

Dois componentes estão **fracamente acoplados** quando existe algo no meio, como uma fila, um tópico ou um barramento de eventos. O remetente entrega a mensagem e segue em frente. O receptor pode estar lento, ficar fora do ar por alguns minutos, ser substituído ou escalado sem que o remetente perceba. O baixo acoplamento é a principal ferramenta de tolerância a falhas na AWS.

### Síncrono e assíncrono

Em uma chamada **síncrona**, quem chama espera pela resposta. Um navegador que chama uma API e aguarda o JSON de resposta faz uma chamada síncrona. É simples de entender, mas quem chama herda a latência e as falhas de quem foi chamado.

Em uma chamada **assíncrona**, quem chama envia a requisição e não espera pelo resultado. O trabalho é colocado em uma fila ou entregue a um serviço que o processa depois. O AWS Lambda suporta os dois: com o tipo de invocação `RequestResponse`, quem chama espera; com `Event`, o serviço aceita a requisição, responde rapidamente e executa a função em segundo plano, com novas tentativas em caso de falha.

### Projeto orientado a eventos, coreografia e orquestração

Em uma arquitetura **orientada a eventos**, os componentes reagem a eventos, que são registros de que algo aconteceu ("pedido criado", "arquivo enviado"). Quem produz o evento não sabe quem vai consumi-lo. O Amazon EventBridge roteia eventos de um **barramento de eventos** para destinos por meio de regras, o Amazon S3 pode emitir eventos quando objetos mudam, e o Amazon DynamoDB Streams emite as mudanças dos itens.

Quando vários serviços participam de um mesmo processo de negócio, existem dois estilos de coordenação:

- **Coreografia**: não há controlador central. Cada serviço reage a eventos e emite novos eventos. O acoplamento é muito baixo, mas o fluxo geral só é visível lendo todas as regras, o que dificulta a depuração.
- **Orquestração**: um coordenador central chama cada etapa em ordem, trata os erros e mantém o estado do processo. O AWS Step Functions é o orquestrador: você define uma **máquina de estados** e ela executa, refaz tentativas e faz desvios. O fluxo fica visível em um único lugar, mas o coordenador é mais um componente para projetar.

**Fanout** significa que uma mensagem vai para muitos consumidores. O Amazon SNS publica uma mensagem em todas as filas, funções ou endpoints inscritos. O Amazon EventBridge pode enviar um evento para vários destinos por meio de regras que combinam com ele.

### Comparação

| Escolha | Prefira quando | Cuidado com |
|---|---|---|
| Monolito | Equipe pequena, produto no início, implantações simples | Uma parte lenta prejudica tudo |
| Microsserviços | Equipes independentes, necessidades de escala diferentes | Falhas de rede, versionamento, rastreamento |
| Chamada síncrona | Quem chama precisa da resposta agora (login, consulta de preço) | Latência e falhas se propagam para quem chama |
| Chamada assíncrona | O trabalho pode terminar depois (e-mail, PDF, miniaturas) | Você precisa tratar novas tentativas, duplicatas e status |
| Coreografia | Poucos serviços, reações simples | Fluxo escondido, difícil de acompanhar |
| Orquestração | Processo de várias etapas com erros e compensação | Definição central para manter |

## Desacoplar tarefas lentas sem perder visibilidade das requisições

Voltando à loja. O objetivo: o pedido precisa ser salvo e confirmado rapidamente, e a nota fiscal precisa seguir sem bloquear nada.

1. O serviço de pedidos grava o pedido no DynamoDB e publica um evento `OrderCreated`. Ele devolve `201` para o cliente imediatamente.
2. Uma regra do EventBridge reconhece esse evento e o envia para uma fila do Amazon SQS chamada `invoice-jobs`.
3. Uma função Lambda lê a fila, gera o PDF e o armazena no S3.
4. Se a função falhar, a mensagem volta para a fila e é reprocessada. Depois de um número definido de falhas, ela vai para uma fila de mensagens mortas (dead-letter queue) para uma pessoa analisar.

Uma regra do EventBridge que faz o passo 2 pode ser criada com a AWS CLI v2:

```bash
aws events put-rule \
  --name order-created-to-invoice \
  --event-pattern '{"source":["shop.orders"],"detail-type":["OrderCreated"]}'

aws events put-targets \
  --rule order-created-to-invoice \
  --targets 'Id=invoice-queue,Arn=arn:aws:sqs:eu-west-1:111122223333:invoice-jobs'
```

O código do produtor publica o evento com o SDK. Este exemplo em Python (boto3) mostra a entrega assíncrona:

```python
import json
import boto3

events = boto3.client("events")

def publish_order_created(order_id: str, total: str) -> None:
    events.put_events(
        Entries=[{
            "Source": "shop.orders",
            "DetailType": "OrderCreated",
            "Detail": json.dumps({"orderId": order_id, "total": total}),
            "EventBusName": "default",
        }]
    )
```

Agora o pico da Black Friday não causa dano: a fila cresce, os consumidores da nota fiscal escalam ou recuperam o atraso depois, e a latência do checkout deixa de depender da etapa do PDF. O projeto também ficou sem estado: qualquer cópia do serviço de pedidos pode atender qualquer requisição, porque o pedido vive no DynamoDB, e não na memória.

Se o processo ganhar mais etapas (reservar estoque, cobrar o cartão, enviar a nota fiscal e desfazer as etapas anteriores quando uma falhar), um orquestrador como o Step Functions combina melhor do que uma cadeia de eventos, porque o caminho de falha ("estornar e liberar o estoque") fica escrito em uma única máquina de estados.

:::predict Uma API de checkout aguarda a geração do PDF da fatura antes de responder ao navegador. O que melhora a resposta sem perder tarefas?
Enfileire a solicitação da fatura de forma assíncrona (por exemplo com SQS) e retorne imediatamente uma referência de pedido aceito.
:::

:::warning Evitar encadear chamadas síncronas entre serviços instáveis
- **Guardar o estado da sessão na instância.** O usuário faz login em um servidor, a próxima requisição cai em outro e a sessão se perde. Guarde as sessões no ElastiCache ou no DynamoDB, ou use tokens assinados que o cliente carrega.
- **Chamar todas as dependências de forma síncrona.** Um serviço downstream lento prende todas as suas threads ou toda a concorrência do Lambda. Use uma fila ou um evento para tudo o que o usuário não precisa receber imediatamente.
- **Presumir entrega exatamente uma vez.** Filas e barramentos de eventos podem entregar a mesma mensagem mais de uma vez. Os consumidores precisam ser idempotentes, ou seja, processar a mesma mensagem duas vezes precisa ter o mesmo efeito que processá-la uma vez.
- **Coreografia sem observabilidade.** Com muitos serviços reagindo aos eventos uns dos outros, ninguém enxerga o fluxo completo. Adicione rastreamento e IDs de correlação, ou mova o processo para um orquestrador.
- **Tratar o `/tmp` ou as variáveis globais do Lambda como duráveis.** Eles podem sobreviver entre invocações em um ambiente já aquecido, mas isso não é garantido. Nunca dependa deles para a correção do sistema.
- **Misturar os dois termos.** Baixo acoplamento trata das dependências entre componentes. Assíncrono trata de esperar ou não pela resposta. Uma chamada síncrona por API ainda pode ser fracamente acoplada, e uma chamada assíncrona para um endpoint fixo no código ainda pode ser fortemente acoplada.
:::

:::exam-lens Escolher integração síncrona ou assíncrona conforme os requisitos
- Escolha o padrão que elimina o problema de falha ou de escala em um cenário curto: fila entre produtor e consumidor, orquestração para fluxos de várias etapas com compensação.
- Reconheça o projeto sem estado e diga onde o estado compartilhado deve ficar quando você escalar horizontalmente.
- Diferencie fanout (SNS, regras do EventBridge) de filas ponto a ponto (SQS).
- Decida entre invocação síncrona e assíncrona com base em precisar ou não do resultado.
- Saiba que o Step Functions orquestra, que o EventBridge roteia eventos e que projetos assíncronos exigem consumidores idempotentes.

Pontos principais:

- Monolitos são simples; microsserviços escalam e são implantados de forma independente, mas adicionam modos de falha de rede.
- Componentes sem estado não guardam nada entre requisições, então qualquer cópia pode atender qualquer requisição.
- O baixo acoplamento, por meio de filas, tópicos e barramentos de eventos, isola falhas e absorve picos.
- Chamadas síncronas esperam pela resposta; chamadas assíncronas entregam o trabalho e seguem em frente.
- A coreografia reage a eventos; a orquestração (Step Functions) controla um fluxo de trabalho visível.
- Presuma entrega pelo menos uma vez e escreva consumidores idempotentes.
:::
