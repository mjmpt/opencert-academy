---
id: cdl-l-2.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.3]
lang: pt-br
title: "Analytics inteligente e streaming: Looker, BigQuery, Pub/Sub, Dataflow e Managed Service for Apache Spark"
summary: "Como o Looker leva dados governados a todas as equipes, por que o streaming em tempo real importa e quais produtos do Google Cloud constroem pipelines de dados modernos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker", "LookML"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Pub/Sub", "asynchronous"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apache Beam", "streaming"]
  - url: https://cloud.google.com/dataproc/docs/concepts/overview
    title: "Managed Service for Apache Spark on clusters overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["managed service for apache spark"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Picos de tarifa dinâmica e três semanas de fila no BI
Uma empresa de transporte por aplicativo recebe reclamações nas noites de sexta. Motoristas correm para zonas de tarifa dinâmica que deixaram de existir horas antes, pois os painéis de demanda são reconstruídos apenas de madrugada a partir de uma exportação em lote do dia anterior. Gerentes regionais também enviam pedidos de planilhas ad hoc à equipe central de dados, criando uma fila de três semanas. A diretoria de Operações pede duas melhorias: inteligência de demanda atualizada em minutos e autosserviço para gestores, sem divergência nas definições de métricas.
:::

## Looker e analytics de autosserviço governado

O **Looker** é a plataforma moderna de business intelligence (BI) e dados do Google Cloud. Sua base distintiva é uma **camada semântica** central definida em **LookML**. Engenheiros de dados estabelecem definições canônicas de negócio uma vez, como a fórmula exata de "passageiro ativo", "corrida concluída" ou "receita líquida". O Looker então gera SQL consistente contra os dados disponíveis.

Isso **democratiza os dados** com controles. Gestores não técnicos podem explorar recortes, filtrar cidades e agendar alertas sem escrever SQL ou abrir um chamado para analistas. Todas as equipes usam as mesmas definições, pois cada painel consulta o mesmo modelo LookML governado. Ligado ao **BigQuery**, o Looker consulta tabelas do warehouse em vez de espalhar cópias CSV desatualizadas em laptops. Isso permite:

- **Painéis em tempo real**: visibilidade operacional e executiva conforme os eventos chegam.
- **Exploração de autosserviço governada**: apoio às áreas de negócio mantendo uma fonte consistente dos indicadores.
- **Integração a fluxos de trabalho**: alertas de limite por Slack, e-mail ou webhook, briefings PDF agendados e analytics incorporado a portais.

## Streaming em tempo real versus pipelines batch

O processamento **batch** acumula transações e as transforma periodicamente, por exemplo de hora em hora ou à noite. Ele serve para fechamento mensal, resumos de folha e retreino agendado de ML. **Streaming analytics** processa eventos continuamente. É importante quando a informação perde valor rápido: tarifa dinâmica, bloqueio de fraude de cartão antes da liquidação, manutenção preditiva com sensores ou personalização enquanto a pessoa navega.

A pergunta de arquitetura é: **em quanto tempo a resposta perde valor para o negócio?** Se poucos minutos fazem diferença, streaming pode ser adequado. Se o dia seguinte basta, batch costuma reduzir custo e complexidade operacional.

| Produto de pipeline | Responsabilidade principal | Quando escolher |
|---|---|---|
| **Pub/Sub** | Ingestão e mensageria assíncrona de eventos | Desacoplar muitos produtores de consumidores a jusante |
| **Dataflow** | Processamento batch e streaming gerenciado com **Apache Beam** | Unificar transformações sem operar clusters |
| **Managed Service for Apache Spark** | Ecossistema Apache Spark e Hadoop gerenciado | Migrar código Spark existente e preservar competências da equipe |
| **BigQuery** | Data warehouse empresarial serverless | Armazenar e consultar grandes conjuntos recentes com SQL |
| **Looker** | Camada semântica de BI, painéis e alertas | Relatórios de autosserviço com definições compartilhadas |

```oca-walkthrough
{
  "id": "cdl-2-3-streaming-pipeline-flow",
  "mode": "flow",
  "title": "Pipeline de analytics em tempo real para mobilidade",
  "caption": "Acompanhe eventos saindo dos apps móveis por ingestão assíncrona, processamento streaming, warehouse serverless e BI governado.",
  "trademark": "Pipeline ilustrativo de analytics inteligente no Google Cloud. Google Cloud, Pub/Sub, Dataflow, BigQuery e Looker são marcas comerciais de Google LLC. OpenCert Academy não é afiliada ao Google.",
  "nodes": [
    { "id": "pubsub", "label": "Pub/Sub (Ingestão)" },
    { "id": "dataflow", "label": "Dataflow (Transforma)" },
    { "id": "bq", "label": "BigQuery (Analisa)" },
    { "id": "looker", "label": "Looker (Ativa BI)" }
  ],
  "steps": [
    {
      "label": "1. Captura assíncrona",
      "note": "Apps publicam eventos trip_requested e GPS em um tópico Pub/Sub sem travar esperando o analytics.",
      "activeNodes": ["pubsub"],
      "badge": "Decoupled"
    },
    {
      "label": "2. Janelas em streaming",
      "note": "Dataflow (Apache Beam) limpa erros, mapeia bairros e agrega oferta/demanda em janelas de 1 minuto automaticamente.",
      "activeNodes": ["pubsub", "dataflow"],
      "activeEdge": "pubsub->dataflow",
      "badge": "Autoscaling"
    },
    {
      "label": "3. Carga contínua no warehouse",
      "note": "Resumos limpos entram em tempo real nas tabelas do BigQuery prontos para SQL junto ao histórico.",
      "activeNodes": ["dataflow", "bq"],
      "activeEdge": "dataflow->bq",
      "badge": "Fresh data"
    },
    {
      "label": "4. BI governado e alertas",
      "note": "Looker consulta o BigQuery via LookML, atualiza painéis e dispara alertas quando a razão de demanda passa de 2.0.",
      "activeNodes": ["bq", "looker"],
      "activeEdge": "bq->looker",
      "badge": "LookML"
    }
  ]
}
```

## Preservando investimentos existentes em Spark junto ao streaming

Nem todo job de analytics precisa ser reescrito em Apache Beam. A empresa de transporte também tem um job Spark semanal e maduro que calcula avaliações de motoristas. Migrá-lo para **Managed Service for Apache Spark** preserva bibliotecas de código aberto e as competências existentes, enquanto o Google Cloud assume o provisionamento, o escalonamento e a manutenção do cluster. Use Dataflow para pipelines adequados ao modelo Apache Beam; preserve Spark quando a reutilização do trabalho existente trouxer valor.

## Quem opera cada camada em uma equipe moderna de analytics

Responsabilidades claras mantêm a plataforma útil depois do lançamento. **Engenheiros de dados** mantêm tópicos Pub/Sub, jobs Dataflow e workloads Spark. **Engenheiros de analytics** escrevem definições LookML e controlam versões no Git. **Analistas e gestores de cidade** exploram painéis governados e disparam alertas operacionais. **Executivos** consultam os mesmos KPIs durante as reuniões semanais. Essa divisão reduz pedidos repetidos à equipe de dados e deixa claro quem recebe cada incidente.

## Por que Apache Beam e SQL abertos protegem a agilidade

O **Dataflow**, baseado no padrão aberto **Apache Beam**, oferece um modelo de programação comum para lógica **batch e streaming**. Usar as mesmas transformações reduz a chance de duas pipelines divergirem em arredondamento ou fusos horários. O processamento por **janelas** agrega eventos em intervalos de um minuto, cinco minutos ou uma hora. Ele também pode lidar com dados atrasados quando um celular perde sinal e envia eventos depois.

Consultar o **BigQuery** diretamente no **Looker** reduz extratos antigos em pastas compartilhadas e anexos de e-mail. Quando marketing, finanças e operações consultam a mesma camada LookML, a conversa pode mudar de "qual planilha está certa?" para decisões sobre cobertura de motoristas na noite de sexta.

## Monitorando custo e frescor em analytics inteligente

Pipelines de streaming funcionam continuamente, então precisam de controle de custo. Configure alertas no **Cloud Monitoring** para idade do backlog Pub/Sub, limites de escalonamento de workers Dataflow e bytes ou slots usados no BigQuery. Uma onda de retries a montante não deve aumentar a fatura sem chamar atenção.

Ajuste a frescura ao objetivo de negócio. Latência abaixo de um segundo pode justificar streaming para bloquear fraude. Um micro-batch por hora pode oferecer informação quase igual para um painel executivo por um custo menor. Documente **contratos de dados** entre produtores e consumidores: nomes de campos JSON, tipos e tratamento de valores nulos. Assim, uma atualização do aplicativo não quebra silenciosamente parsers Dataflow ou painéis Looker durante um pico.

## Conectando insights de streaming aos fluxos operacionais

O valor aparece quando o painel deixa de depender de uma atualização manual. Com **Looker** conectado às tabelas vivas do **BigQuery**, a equipe pode enviar alertas a canais de incidentes, acionar ajustes de preço aprovados via webhook e distribuir resumos aos diretores regionais. Tópicos de mensagens mortas no **Pub/Sub** e políticas de retry no **Dataflow** isolam mensagens malformadas para inspeção, enquanto os eventos válidos continuam fluindo.

## Equilibrando governança e latência conforme as equipes crescem

Quando mais áreas consomem dashboards e datasets, documente SLAs de pipeline: frescor esperado, janela de aviso sobre mudanças de esquema e contatos para escalonamento. Por exemplo, métricas de tarifa podem exigir atraso de um minuto, enquanto resumos financeiros aceitam atualização diária. Acompanhe latência, erros e custo de consulta em conjunto. Faça testes de recuperação periodicamente e mantenha um dono para cada contrato, assim os gestores recebem respostas rápidas sem reconstruir planilhas a cada sexta-feira.

:::predict Uma líder de produto pergunta se deve gravar pings brutos de localização de motoristas apenas no BigQuery ou encaminhá-los primeiro por Pub/Sub e Dataflow. Por que Pub/Sub com Dataflow é um padrão melhor?
**Pub/Sub desacopla os produtores** de picos de analytics para que os aplicativos móveis não percam solicitações em uma onda de shows. **Dataflow** valida, enriquece e agrega eventos durante o processamento antes de gravar resumos limpos de um minuto no **BigQuery**.
:::

:::warning Não crie cópias em planilhas nem confunda Pub/Sub com processamento
**Pub/Sub** transporta e armazena mensagens em buffer; não faz junções, janelas ou limpeza de esquema. Essa é a função do **Dataflow**. Exportar tabelas BigQuery para vários extratos no desktop volta a criar indicadores conflitantes entre áreas.
:::

:::exam-lens O que o Cloud Digital Leader avalia em cdl-2.3
Explique como **Looker e LookML** permitem dados governados sem divergência de métricas. Compare **batch e streaming** e associe **Pub/Sub** (mensageria e ingestão), **Dataflow** (processamento Apache Beam batch e streaming), **Managed Service for Apache Spark** (workloads Spark/Hadoop existentes), **BigQuery** (warehouse) e **Looker** (BI) aos seus papéis.
:::
