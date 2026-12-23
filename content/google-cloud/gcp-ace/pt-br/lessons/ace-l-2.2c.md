---
id: ace-l-2.2c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: pt-br
title: "Pub/Sub e Dataflow: movendo e processando dados"
summary: "Planeje mensageria com tópicos e assinaturas do Pub/Sub e processamento em lote ou por streaming com Dataflow e BigQuery."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub", "subscription"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["dataflow", "apache beam"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cenário operacional
O varejista quer que os eventos de pedidos cheguem a três consumidores ao mesmo tempo: o sistema do armazém, um serviço de e-mail e um pipeline de análise. Os picos de pedidos durante as promoções não podem fazer eventos se perderem, e a equipe de análise quer os eventos no BigQuery em até um minuto. Um job noturno separado precisa limpar um arquivo grande no Cloud Storage e carregá-lo no BigQuery. Você desenha o fluxo com serviços gerenciados.
:::

## Mensageria Pub/Sub e pipelines Dataflow

### Pub/Sub

O **Pub/Sub** é um serviço de mensageria global e gerenciado. Os publicadores enviam **mensagens** a um **tópico**. Cada **assinatura** ligada ao tópico recebe a sua própria cópia de cada mensagem, então adicionar um consumidor não afeta os outros. O Pub/Sub desacopla quem envia de quem recebe e absorve picos de carga.

Tipos de assinatura:

| Tipo | Entrega | Uso |
|---|---|---|
| Pull | O assinante pede as mensagens | Workers que controlam o próprio ritmo |
| Push | O Pub/Sub envia para um endpoint HTTPS | Serviços e funções do Cloud Run |
| Assinatura do BigQuery | Grava diretamente em uma tabela | Streaming para análise sem código |
| Assinatura do Cloud Storage | Grava lotes de mensagens em arquivos | Arquivamento |

Comportamentos-chave:

- A entrega é **pelo menos uma vez** por padrão. Uma mensagem pode chegar mais de uma vez, então os consumidores precisam ser idempotentes. A entrega exatamente uma vez está disponível para assinaturas pull, como opção.
- Um assinante precisa **confirmar** (acknowledge) uma mensagem dentro do **prazo de confirmação**, senão o Pub/Sub a reenvia.
- Um **tópico de mensagens mortas (dead-letter)** reúne as mensagens que falham após um número definido de tentativas, para que uma mensagem envenenada não bloqueie o fluxo.
- A ordenação é opcional: defina uma **chave de ordenação** se as mensagens de uma mesma chave precisarem chegar em ordem.
- As mensagens ficam retidas para as assinaturas que ainda não as receberam por um período configurável (o padrão para a retenção de assinatura é de sete dias).

### Dataflow

O **Dataflow** é um serviço gerenciado que executa pipelines do **Apache Beam** para dados em lote e em streaming. Você escreve o pipeline uma vez, e o Dataflow provisiona os workers, os escalona automaticamente e cuida das novas tentativas. Ele lê de fontes como o Pub/Sub, o Cloud Storage e o BigQuery, transforma os dados (interpretar, filtrar, janelar, agregar) e grava em destinos. Os **templates fornecidos pelo Google** cobrem trabalhos comuns, por exemplo, do Pub/Sub para o BigQuery ou de texto do Cloud Storage para o BigQuery, para que você possa executá-los sem escrever código.

### Outros serviços de processamento

| Serviço | Quando escolher |
|---|---|
| Dataflow | Pipelines personalizados ou com template, de streaming e em lote, sem servidor |
| Dataproc | Jobs Spark e Hadoop existentes, clusters gerenciados |
| Consultas agendadas e SQL do BigQuery | Transformações que o SQL consegue expressar |
| Cloud Composer | Orquestrar muitas tarefas com Apache Airflow |
| Cloud Run functions | Processamento leve por mensagem |

## Conectar uma ingestão orientada a eventos

Crie o tópico e três assinaturas, uma por consumidor. A assinatura de análise grava diretamente no BigQuery:

```bash
gcloud pubsub topics create orders

gcloud pubsub subscriptions create orders-warehouse --topic=orders \
  --ack-deadline=60 --dead-letter-topic=orders-dlq --max-delivery-attempts=5

gcloud pubsub subscriptions create orders-email --topic=orders \
  --push-endpoint=https://email-svc-abc123-ez.a.run.app/events \
  --push-auth-service-account=pubsub-push-sa@ecom-web-dev-4822.iam.gserviceaccount.com

gcloud pubsub subscriptions create orders-analytics --topic=orders \
  --bigquery-table=ecom-data-dev-4823:clickstream.orders --use-topic-schema
```

O tópico de mensagens mortas precisa existir primeiro, e o agente de serviço do Pub/Sub precisa de permissão para publicar nele e para confirmar mensagens na assinatura de origem. Uma assinatura do BigQuery exige que o agente de serviço tenha o papel BigQuery Data Editor no conjunto de dados.

Publique uma mensagem de teste e puxe-a da assinatura do armazém:

```bash
gcloud pubsub topics publish orders --message='{"order_id":"A1001","total":59.90}' --attribute=region=eu
gcloud pubsub subscriptions pull orders-warehouse --auto-ack --limit=1
```

Para a limpeza noturna dos arquivos, use um template do Dataflow fornecido pelo Google. Este exemplo carrega texto do Cloud Storage para o BigQuery usando uma função em JavaScript para a limpeza:

```bash
gcloud dataflow jobs run nightly-clean \
  --gcs-location=gs://dataflow-templates-europe-west4/latest/GCS_Text_to_BigQuery \
  --region=europe-west4 \
  --parameters=inputFilePattern=gs://retail-landing/nightly/*.csv,\
JSONPath=gs://retail-landing/schema.json,\
outputTable=ecom-data-dev-4823:clickstream.clean,\
bigQueryLoadingTemporaryDirectory=gs://retail-landing/tmp,\
javascriptTextTransformGcsPath=gs://retail-landing/clean.js,\
javascriptTextTransformFunctionName=transform
```

O job roda como uma conta de serviço de worker. Dê a essa conta acesso de leitura ao bucket e acesso de gravação ao conjunto de dados, e evite usar a conta padrão do Compute Engine.

Para verificar a saúde do streaming, acompanhe a métrica **idade da mensagem mais antiga não confirmada** de cada assinatura no Cloud Monitoring. Se ela crescer, os consumidores estão mais lentos que os publicadores.

### Juntando tudo

```
Order service --publish--> Pub/Sub topic "orders"
                               |-- pull sub --> warehouse workers
                               |-- push sub --> email Cloud Run service
                               |-- BigQuery sub --> clickstream.orders
```

Os tópicos de mensagens mortas e o monitoramento completam o desenho. Esse padrão é integração orientada a eventos, que escala sem nenhuma mudança no serviço de pedidos quando um quarto consumidor é adicionado.

### Desenhando o pipeline de pedidos de ponta a ponta

Percorra o que acontece durante uma promoção. Dez mil pedidos chegam em um minuto. O serviço de pedidos publica cada evento e responde rápido, porque publicar é barato e não espera pelos consumidores. Os workers do armazém puxam as mensagens no próprio ritmo. Se eles ficarem para trás, as mensagens esperam no backlog da assinatura, até o período de retenção, e nada se perde. O serviço de e-mail é um endpoint push no Cloud Run, que escala as instâncias conforme a taxa de envio, e o Pub/Sub desacelera a entrega quando o endpoint devolve erros. A assinatura de análise grava as linhas no BigQuery sem nenhum código para manter.

Agora considere as falhas. Uma mensagem de pedido malformada faz o worker do armazém travar em todas as tentativas. Após cinco tentativas, a mensagem vai para o tópico de mensagens mortas, onde um alerta dispara e um engenheiro a inspeciona depois. Se o esquema da tabela do BigQuery mudar, a assinatura do BigQuery começa a falhar, e as mensagens ficam na assinatura até que o problema seja corrigido ou até que expirem. O reprocessamento é possível: o Pub/Sub pode fazer um **seek** em uma assinatura para um carimbo de tempo ou um snapshot, para reenviar mensagens depois da correção de um bug, desde que as mensagens estejam dentro da retenção.

Compare com as alternativas. Uma chamada direta do serviço de pedidos para cada consumidor os acopla e falha quando qualquer um deles está lento. Uma fila do Cloud Tasks é melhor quando você precisa controlar a taxa e as novas tentativas para um único destino. O Workflows orquestra uma sequência de etapas com estado. Escolha o Pub/Sub quando muitos consumidores independentes precisam do mesmo evento.

Custo e localização também importam. O Pub/Sub é cobrado pelo volume de dados publicados e entregues, e as mensagens ficam na rede do Google. Você pode restringir onde as mensagens são armazenadas para atender às regras de residência. O Dataflow cobra pelos recursos de worker usados por segundo, então jobs de streaming que rodam o dia inteiro precisam de workers bem dimensionados e de limites de autoscaling.

## Pontos de atenção operacionais

- **Presumir entrega exatamente uma vez por padrão.** Planeje para duplicatas com handlers idempotentes ou IDs de mensagem.
- **Não definir um tópico de mensagens mortas.** Uma mensagem malformada pode ser tentada para sempre.
- **Prazo de confirmação curto demais.** As mensagens são reenviadas enquanto ainda estão sendo processadas. Aumente o prazo ou confirme apenas ao terminar.
- **Usar push para um endpoint que devolve erros durante uma implantação.** O Pub/Sub tenta de novo com intervalos crescentes, então torne o endpoint resiliente.
- **Escrever um pipeline personalizado quando já existe um template.** Use os templates primeiro.
- **Ignorar o backlog da assinatura.** Crie alertas para a idade da mensagem mais antiga não confirmada.

:::warning O Pub/Sub garante entrega pelo menos uma vez
Durante novas tentativas ou reinicializações de workers, os assinantes downstream podem receber a mesma mensagem Pub/Sub mais de uma vez. Projete handlers do Cloud Run e pipelines do **Dataflow** para serem **idempotentes**, por exemplo, usando um event ID exclusivo ou uma chave de upsert, para que entregas duplicadas nunca cobrem duas vezes nem insiram linhas repetidas.
:::

:::predict Um serviço de relatórios espera que cada evento publicado acione, de forma independente, tanto um pipeline de arquivamento no BigQuery quanto um serviço de alertas em tempo real no Slack. Como estruturar o Pub/Sub?
Associe **duas subscriptions separadas** ao mesmo **tópico Pub/Sub**: uma para o pipeline de arquivamento e outra para o handler de alertas. Cada subscription recebe sua própria cópia independente de toda mensagem publicada no tópico.
:::

:::exam-lens O que o exame testa
- Escolha o Pub/Sub para mensageria desacoplada, assíncrona e de distribuição em vários consumidores.
- Escolha pull ou push conforme quem controla o ritmo.
- Reconheça o Dataflow como o serviço gerenciado de Beam para lote e streaming.
- Escolha uma assinatura do BigQuery ou um template do Dataflow para levar streams ao BigQuery.
- Leia as métricas de backlog e de idade para diagnosticar consumidores lentos.
:::
