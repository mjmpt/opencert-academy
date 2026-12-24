---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: pt-br
title: "Serviços de análise na AWS: Kinesis, Glue, Athena, Redshift, EMR e Amazon Quick"
summary: "A cadeia de análise, da coleta de dados em streaming ao catálogo, à consulta, ao data warehouse e aos painéis, e como escolher entre Athena, Redshift, EMR e OpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Cenário

A mesma seguradora tem anos de dados de sinistros armazenados como arquivos CSV e Parquet no Amazon S3. Ninguém fora da equipe de desenvolvimento consegue consultá-los, então os gerentes esperam uma semana por cada relatório. A equipe de telemática também coleta dados de direção de dispositivos em 40.000 carros segurados, cerca de uma leitura por carro a cada poucos segundos, e quer identificar direção perigosa em menos de um minuto. A equipe financeira quer um painel mensal do custo de sinistros por região. O líder de análise recebe um chamado: "Tornar os dados do S3 consultáveis com SQL, tratar os dados dos carros em tempo real e entregar um painel para o financeiro, sem comprar um datacenter."

## O que você precisa saber

### A cadeia de análise

A maioria dos projetos de análise segue os mesmos passos. Cada serviço da AWS cobre um ou dois deles.

| Etapa | Pergunta | Serviços |
|---|---|---|
| **Coletar** | Como os dados chegam, em lotes ou como fluxo contínuo? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **Armazenar** | Onde os dados ficam? | Amazon S3 (data lake), Amazon Redshift |
| **Catalogar e transformar** | O que há nos dados, e como os limpamos? | AWS Glue |
| **Consultar e processar** | Como fazemos perguntas sobre eles? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **Visualizar** | Como as pessoas veem as respostas? | Amazon Quick |

### Amazon Kinesis

O **Amazon Kinesis Data Streams** coleta e processa grandes fluxos de registros de dados em tempo real. Os produtores, como os dispositivos dos carros, gravam registros em um fluxo. Os consumidores, como uma função Lambda ou uma aplicação de análise, leem e agem sobre eles em segundos. O **Amazon Data Firehose** (antes Kinesis Data Firehose) carrega dados em fluxo para destinos como S3, Redshift ou OpenSearch com pouca configuração. Use o Kinesis quando os dados precisam ser tratados à medida que chegam, e não horas depois.

### AWS Glue

O **AWS Glue** é um serviço serverless de integração de dados. Suas partes:

- **Crawlers** varrem dados no S3 e em outros armazenamentos e inferem o esquema.
- O **AWS Glue Data Catalog** guarda as definições de tabelas para que outros serviços, como Athena e Redshift, saibam o que os arquivos contêm.
- **Jobs de ETL** extraem, transformam e carregam dados, por exemplo convertendo CSV para Parquet ou juntando duas fontes.

O Glue costuma ser a primeira etapa que torna um data lake utilizável.

### Amazon Athena

O **Amazon Athena** é um serviço serverless de consultas interativas que executa SQL padrão diretamente sobre dados no Amazon S3. Não há nada para carregar e nenhum servidor para gerenciar. Você paga pelos dados que cada consulta lê, então formatos colunares compactados, como Parquet, e dados particionados reduzem o custo. O Athena se encaixa em perguntas ad hoc sobre um data lake.

### Amazon Redshift

O **Amazon Redshift** é um data warehouse gerenciado, em escala de petabytes. Ele armazena dados em formato colunar otimizado para consultas analíticas complexas sobre grandes conjuntos de dados, e muitos usuários podem rodar relatórios ao mesmo tempo. O **Redshift Serverless** elimina a necessidade de dimensionar clusters. Escolha o Redshift para relatórios frequentes e complexos sobre dados estruturados, nos casos em que o desempenho importa.

### Amazon EMR e Amazon OpenSearch Service

- O **Amazon EMR** roda frameworks de big data como Apache Spark e Apache Hadoop como serviço gerenciado, para processamento em grande escala e preparação de dados para aprendizado de máquina.
- O **Amazon OpenSearch Service** oferece busca e análise de logs, muitas vezes usado para logs de aplicações e busca de texto completo.

### Amazon Quick

O **Amazon Quick** (antes Amazon QuickSight) oferece painéis de business intelligence e análises com IA. Os usuários se conectam a fontes como Athena, Redshift ou S3, criam visualizações e compartilham painéis no navegador. É assim que o financeiro vê o custo de sinistros sem escrever SQL.

### Escolhendo um serviço de consulta

| Necessidade | Escolha | Por quê |
|---|---|---|
| SQL ocasional sobre arquivos no S3 | Athena | Serverless, pagamento por consulta, sem carregamento |
| Relatórios frequentes e complexos sobre grandes dados estruturados | Redshift | Data warehouse feito para desempenho analítico |
| Processamento personalizado com Spark ou Hadoop | EMR | Frameworks open source gerenciados |
| Busca e análise de logs | OpenSearch Service | Busca de texto completo e painéis de logs |
| Reagir a dados em segundos | Kinesis Data Streams | Streaming em tempo real |

## Como funciona na prática


```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "Pipeline de análise e streaming serverless da AWS",
  "title": "Da telemetria de veículos e data lakes S3 a consultas SQL e painéis AWS Quick Sight",
  "caption": "Kinesis e Data Firehose ingerem streams em tempo real no S3, AWS Glue cataloga e transforma CSV em Parquet, Amazon Athena executa SQL serverless no S3 e AWS Quick Sight exibe painéis executivos.",
  "trademark": "Diagrama arquitetural original do OpenCert Academy, baseado na documentação da AWS. Amazon Web Services e AWS são marcas comerciais da Amazon.com, Inc. ou de suas afiliadas. OpenCert Academy não é afiliada nem endossada pela Amazon Web Services.",
  "nodes": [
    {
      "id": "kin",
      "role": "Stream em tempo real",
      "label": "Kinesis e Data Firehose"
    },
    {
      "id": "s3",
      "role": "Data lake",
      "label": "Amazon S3"
    },
    {
      "id": "glue",
      "role": "Catálogo e ETL",
      "label": "AWS Glue"
    },
    {
      "id": "ath",
      "role": "SQL serverless",
      "label": "Amazon Athena"
    },
    {
      "id": "qs",
      "role": "Painéis de BI",
      "label": "AWS Quick Sight"
    }
  ],
  "edges": [
    {
      "from": "kin",
      "to": "s3",
      "label": "entrega do stream"
    },
    {
      "from": "s3",
      "to": "glue",
      "label": "crawler e conversão para Parquet"
    },
    {
      "from": "glue",
      "to": "ath",
      "label": "tabelas do Data Catalog"
    },
    {
      "from": "ath",
      "to": "qs",
      "label": "relatórios visuais"
    }
  ],
  "steps": [
    {
      "label": "1. Colete e reaja a streams em tempo real (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams ingere leituras ao vivo de 40.000 veículos para que o Lambda sinalize frenagens bruscas em segundos, enquanto Amazon Data Firehose entrega continuamente os streams brutos ao Amazon S3.",
      "activeNodes": [
        "kin",
        "s3"
      ],
      "activeEdge": "kin->s3",
      "states": {
        "kin": "Alertas em menos de um minuto",
        "s3": "Data lake bruto armazenado"
      },
      "badge": "Use Kinesis quando os dados precisarem ser processados em tempo real, à medida que chegam."
    },
    {
      "label": "2. Descubra esquemas e converta para Parquet (AWS Glue)",
      "note": "AWS Glue Crawlers serverless inferem esquemas no Glue Data Catalog, e jobs noturnos de Glue ETL convertem arquivos CSV grandes em arquivos Parquet compactados e particionados.",
      "activeNodes": [
        "s3",
        "glue"
      ],
      "activeEdge": "s3->glue",
      "states": {
        "glue": "CSV -> Parquet particionado"
      },
      "badge": "Parquet e particionamento reduzem bastante o custo de leitura SQL subsequente."
    },
    {
      "label": "3. Execute SQL por consulta diretamente no S3 (Amazon Athena)",
      "note": "Amazon Athena executa SQL padrão diretamente no S3 usando o Glue Data Catalog, sem servidores para gerenciar nem dados para carregar. A cobrança é por volume de dados lidos.",
      "activeNodes": [
        "glue",
        "ath"
      ],
      "activeEdge": "glue->ath",
      "states": {
        "ath": "SQL cobrado por consulta"
      },
      "badge": "Considere Amazon Redshift quando BI concorrente e intenso justificar um data warehouse em clusters."
    },
    {
      "label": "4. Compartilhe painéis de BI no navegador (AWS Quick Sight)",
      "note": "AWS Quick Sight conecta-se diretamente ao Athena, Redshift ou S3 para que a equipe financeira consulte mapas de custos regionais sem escrever SQL nem acessar buckets brutos.",
      "activeNodes": [
        "ath",
        "qs"
      ],
      "activeEdge": "ath->qs",
      "states": {
        "qs": "Painel financeiro ativo"
      },
      "badge": "Visualize resultados sem mover os dados brutos para planilhas."
    }
  ]
}
```

```sql
-- Consulta serverless do Amazon Athena que lê somente a partição Parquet de 2026 no S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

```bash
# Leia metadados de uma consulta de treinamento já concluída. Isso não executa SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```


O líder de análise desenha o projeto.

### Primeira consulta no Athena

Depois que o crawler roda, a tabela `claims` aparece no Data Catalog. Um analista abre o console do Athena e executa:

O Athena lê apenas a partição de 2026, então a consulta varre uma pequena parte dos dados e custa pouco. Os gerentes agora recebem respostas no mesmo dia.

### Por que não usar o Redshift no primeiro dia

O Redshift atenderia bem relatórios pesados e diários de muitos usuários. Hoje a empresa roda algumas dezenas de consultas por dia, então o modelo de pagamento por consulta do Athena é mais barato e não exige planejamento de capacidade. O líder registra um gatilho para reavaliar: se o volume ou a complexidade das consultas crescer a ponto de prejudicar o desempenho, carregar os dados curados no Redshift Serverless.

### O painel financeiro

No Amazon Quick, o analista financeiro se conecta ao Athena como fonte de dados, escolhe a tabela curada de sinistros e cria um mapa do custo por região e uma linha de tendência mensal. O painel é compartilhado com os gerentes financeiros, que o veem no navegador sem acesso aos dados brutos.

### Inspecionar uma execução sem iniciar outra consulta

O comando `get-query-execution` consulta metadados de uma execução Athena já identificada. O ID de fixture é sintético e a resposta não executa SQL. Confira o estado, os bytes lidos, o local de saída e o workgroup; registre se a execução terminou e compare `DataScannedInBytes` com o particionamento previsto. Uma consulta SQL pode incorrer em cobrança por dados lidos, enquanto esta leitura de metadados não é uma nova execução da consulta. Se a execução estiver em estado FAILED, examine o motivo e o local de saída antes de mudar a tabela ou ampliar permissões. Não use `start-query-execution` como verificação: isso inicia trabalho real e pode gerar cobrança.

A cadeia tem responsabilidades distintas. Kinesis Data Streams permite ingerir e processar eventos enquanto chegam; Data Firehose entrega streams a destinos como S3. Glue Crawlers inferem esquemas e populam o Data Catalog, e jobs ETL transformam dados. Athena consulta objetos em S3 por SQL, com custo relacionado ao volume lido. Redshift é um warehouse para cargas analíticas concorrentes e persistentes; EMR executa frameworks distribuídos; OpenSearch atende busca e análise de logs. O painel Amazon Quick apresenta resultados, mas não substitui a camada de armazenamento nem a consulta.


:::brief Pipeline de data lake e telemetria
Uma seguradora recebe streams de telemetria de veículos e também mantém arquivos de sinistros no S3. Analistas querem consultar partições Parquet sem administrar servidores; a equipe financeira precisa de painéis e a operação precisa acompanhar o estado de uma consulta existente sem iniciar outra. Separe ingestão, catálogo, transformação, consulta e visualização.
:::

:::predict Preveja antes de conferir: uma analista precisa executar dez consultas SQL ad hoc por semana em arquivos Parquet já armazenados no Amazon S3, sem gerenciar servidores. Outra equipe executa relatórios pesados e concorrentes todos os dias em 50 TB de tabelas estruturadas de warehouse. Associe cada equipe ao serviço AWS adequado.
Use **Amazon Athena** para consultar arquivos S3 sob demanda e **Amazon Redshift** para o warehouse com relatórios concorrentes e persistentes.
:::

:::warning Armadilhas comuns de análise
Kinesis processa streams à medida que chegam; Athena consulta dados armazenados. Glue mantém catálogo e pode transformar dados; não é o mecanismo SQL de consulta. Redshift é um warehouse, enquanto Quick Sight visualiza dados de fontes conectadas.
:::

:::exam-lens Pontos de verificação de análise do CLF-C02 para clf-3.7
Reconheça Kinesis e Data Firehose para ingestão, Glue para catálogo e ETL, Athena para SQL no S3, Redshift para warehouse, EMR para frameworks distribuídos, OpenSearch para busca e logs e Amazon Quick para painéis.
:::

:::predict Um painel mensal está lento, e a equipe precisa verificar se uma consulta Athena anterior terminou e quantos bytes leu. Qual comando consulta somente os metadados, e o que poderia gerar custo de leitura de consulta?
Use `aws athena get-query-execution` com o ID de execução existente para ler o estado e os bytes lidos. Uma nova consulta SQL iniciada no Athena pode gerar cobrança pelos dados examinados.
:::

:::warning Não confunda inspeção de metadados com teste de consulta
`get-query-execution` lê uma execução existente. `start-query-execution` inicia trabalho. Não use a segunda operação apenas para verificar se um resultado anterior está disponível.
:::

:::exam-lens Reconhecimento de análise para o objetivo clf-3.7
Use `State`, `DataScannedInBytes`, `OutputLocation` e `WorkGroup` para revisar uma execução concluída. A leitura de metadados não executa de novo o SQL.
:::

## Armadilhas comuns

- **Usar o Redshift para poucas consultas ad hoc sobre arquivos do S3.** O Athena é mais simples e mais barato para isso.
- **Usar o Athena para alertas em tempo real.** O Athena consulta dados armazenados; o Kinesis trata os fluxos à medida que chegam.
- **Esquecer o Data Catalog.** O Athena precisa das definições de tabelas, que os crawlers do Glue criam.
- **Varrer CSV bruto a cada vez.** Converta para Parquet e particione para reduzir o custo e o tempo das consultas.
- **Confundir o Amazon Quick com um banco de dados.** Ele visualiza dados das fontes; não substitui o data warehouse.

## Foco do exame

- Associe uma necessidade ao Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service ou Amazon Quick.
- Saiba que o Athena executa SQL diretamente sobre dados do S3 e cobra por consulta.
- Reconheça o Glue como o serviço serverless de ETL e de catálogo de dados.
- Diferencie o streaming em tempo real (Kinesis) da análise em lote (Athena, Redshift).
- Identifique o Amazon Quick, antes QuickSight, como o serviço de business intelligence e painéis.

## Resumo

- A análise na AWS segue as etapas de coletar, armazenar, catalogar, consultar e visualizar.
- O Kinesis coleta e processa dados em streaming em tempo real; o Firehose entrega os fluxos ao armazenamento.
- O Glue faz crawl, cataloga e transforma dados; o Athena consulta o S3 com SQL sem carregar nada.
- O Redshift é o data warehouse para relatórios analíticos pesados; o EMR roda Spark e Hadoop.
- O Amazon Quick transforma resultados de consultas em painéis compartilhados.
