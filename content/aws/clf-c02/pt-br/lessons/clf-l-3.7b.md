---
id: clf-l-3.7b
exam: clf-c02
lang: pt-br
title: "Serviços de análise na AWS: Kinesis, Glue, Athena, Redshift, EMR e Amazon Quick"
summary: "A cadeia de análise, da coleta de dados em streaming ao catálogo, à consulta, ao data warehouse e aos painéis, e como escolher entre Athena, Redshift, EMR e OpenSearch."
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

O líder de análise desenha o projeto.

```text
Caminho em lote (arquivos de sinistros)
  Bucket S3 claims-lake/raw/        CSV e Parquet, 6 anos
  Crawler do Glue                   cria tabelas no Data Catalog
  Job ETL do Glue (noturno)         CSV para Parquet, particionado por ano/mês
  Athena                            SQL para analistas e gerentes
  Amazon Quick                      painel financeiro, atualizado diariamente

Caminho de streaming (telemática dos carros)
  Dispositivos                      gravam leituras no Kinesis Data Streams
  Consumidor Lambda                 sinaliza frenagem brusca em segundos
  Amazon Data Firehose              entrega todas as leituras ao S3 para o histórico
```

### Primeira consulta no Athena

Depois que o crawler roda, a tabela `claims` aparece no Data Catalog. Um analista abre o console do Athena e executa:

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

O Athena lê apenas a partição de 2026, então a consulta varre uma pequena parte dos dados e custa pouco. Os gerentes agora recebem respostas no mesmo dia.

### Por que não usar o Redshift no primeiro dia

O Redshift atenderia bem relatórios pesados e diários de muitos usuários. Hoje a empresa roda algumas dezenas de consultas por dia, então o modelo de pagamento por consulta do Athena é mais barato e não exige planejamento de capacidade. O líder registra um gatilho para reavaliar: se o volume ou a complexidade das consultas crescer a ponto de prejudicar o desempenho, carregar os dados curados no Redshift Serverless.

### O painel financeiro

No Amazon Quick, o analista financeiro se conecta ao Athena como fonte de dados, escolhe a tabela curada de sinistros e cria um mapa do custo por região e uma linha de tendência mensal. O painel é compartilhado com os gerentes financeiros, que o veem no navegador sem acesso aos dados brutos.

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
