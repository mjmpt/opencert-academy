---
id: saa-l-3.5b
exam: saa-c03
lang: pt-br
title: "Data lakes, transformação e análise: S3, Glue, Lake Formation, Athena, EMR e QuickSight"
summary: "Construa e proteja um data lake, transforme dados entre formatos e escolha os serviços de consulta e de visualização."
---

## Cenário

Uma rede de varejo quer um único lugar para os dados de vendas das lojas, do site e do seu CRM. Hoje os analistas copiam exportações em CSV para seus notebooks. Consultas sobre um ano de CSV no S3 levam minutos e custam caro. A equipe de conformidade quer que os dados financeiros sejam visíveis somente para o grupo financeiro, e o marketing não pode ver os e-mails dos clientes. Você deve projetar um data lake com camadas de transformação, de consulta e de visualização.

## O que você precisa saber

### Blocos de construção de um data lake

Um **data lake** armazena dados brutos e processados em seu formato nativo, em qualquer escala, normalmente no Amazon S3, e usa serviços separados para catalogação, transformação, governança, consulta e visualização. Zonas típicas: bruta (landing), limpa ou curada (formatos padronizados) e de consumo (agregados para relatórios). O S3 oferece durabilidade, baixo custo, classes de armazenamento e notificações de eventos. Particione os dados por colunas como data, por exemplo `s3://lake/sales/year=2026/month=11/`, para que as consultas leiam somente o que precisam.

### Formatos de dados

O formato muda o custo e a velocidade. **CSV** e **JSON** são orientados a linhas, legíveis e lentos para varredura. **Apache Parquet** e **ORC** são formatos **colunares** e comprimidos, que permitem que uma consulta leia somente as colunas necessárias, o que reduz os bytes varridos e o custo. Converter CSV para Parquet com compressão e particionamento é a otimização padrão. O Avro serve a fluxos baseados em linhas e à evolução de esquemas. Formatos de tabela como o Apache Iceberg acrescentam transações ACID, evolução de esquema e viagem no tempo sobre o S3.

### AWS Glue

O Glue é um serviço sem servidor de integração de dados. Componentes:

- **Glue Data Catalog**: um repositório central de metadados (bancos, tabelas, esquemas, partições) usado pelo Athena, pelo Redshift Spectrum, pelo EMR e pelo Lake Formation.
- **Crawlers**: examinam dados no S3 ou em bancos, inferem esquemas e criam ou atualizam tabelas no catálogo.
- **Jobs de ETL**: jobs Spark (Python ou Scala) ou shell Python que extraem, transformam e carregam. O Glue Studio e o Glue DataBrew oferecem preparação visual e sem código. Os marcadores de job (job bookmarks) acompanham os dados já processados, para que um job leia somente dados novos.
- **Fluxos de trabalho e gatilhos**, e regras do **Glue Data Quality**.

Use o Glue para ETL sem servidor e catalogação. Use o EMR para ter mais controle sobre os frameworks Spark, Hive e Presto e sobre clusters personalizados.

### Amazon Athena

O Athena executa SQL padrão diretamente sobre dados no S3, sem servidores, usando o Glue Data Catalog. Você paga pelos dados varridos, então Parquet, compressão e partições reduzem o custo de forma drástica. Ele suporta consultas federadas para outras fontes, grupos de trabalho para controle de custos e CTAS (create table as select) para converter formatos. Escolha o Athena para consultas ad hoc e ocasionais sobre um lake.

### Amazon Redshift

O Redshift é um data warehouse colunar e massivamente paralelo, para SQL complexo e rápido e muitos usuários simultâneos, com Redshift Serverless, **Spectrum** para consultar dados do S3 e visões materializadas. Escolha-o para análises e BI repetidos e sensíveis a desempenho. O Athena serve a consultas ad hoc e pouco frequentes, e o Redshift serve a relatórios pesados, frequentes e com alta concorrência.

### AWS Lake Formation

O Lake Formation cria e protege data lakes. Ele registra locais do S3 e oferece **permissões refinadas** (em nível de banco, tabela, coluna, linha e célula) por meio de um modelo central de concessões, em vez de escrever políticas do S3 e do IAM para cada equipe. Ele suporta controle de acesso baseado em tags e compartilhamento entre contas, e aplica as permissões ao Athena, ao Redshift Spectrum, ao EMR e ao Glue. Filtros de dados ocultam colunas sensíveis, como o e-mail do cliente, para o marketing.

### Amazon EMR

O EMR executa Spark, Hive, Presto e outros em escala, em clusters ou sem servidor. Escolha-o para processamento personalizado de grande porte, preparação para aprendizado de máquina e quando for preciso ajustar o framework. Clusters transitórios economizam custo.

### Visualização: Amazon Quick Suite e QuickSight

O Amazon Quick (nome usado no guia do exame; a capacidade de business intelligence dele evoluiu a partir do Amazon QuickSight) oferece painéis, análises incorporadas e consultas em linguagem natural, com dados do Athena, do Redshift, do S3, do RDS e de outros. O **SPICE** é o mecanismo em memória para painéis rápidos. A segurança em nível de linha restringe o que cada visualizador vê. Confira o nome e os recursos atuais na documentação ao preparar o material.

### Como escolher

| Necessidade | Serviço |
|---|---|
| Catálogo e ETL sem servidor | Glue |
| SQL ad hoc sobre o S3 | Athena |
| Consultas de BI pesadas e repetidas, junções, muitos usuários | Redshift |
| Spark, Hive e Presto personalizados e de grande porte | EMR |
| Permissões centrais em um data lake | Lake Formation |
| Painéis e relatórios | Quick (QuickSight) |
| Busca e análise de logs | OpenSearch Service |

## Como funciona na prática

Projeto para a rede de varejo:

1. Carregue o CSV bruto em `s3://retail-lake/raw/sales/` pelo Firehose, pelo DMS e pelo DataSync, com criptografia SSE-KMS e Block Public Access.
2. Execute um crawler do Glue para registrar a tabela bruta, depois um job de ETL do Glue que converte o CSV em Parquet particionado em `curated/sales/`.
3. Registre o local do S3 no Lake Formation. Conceda ao grupo financeiro acesso às tabelas financeiras, e dê ao marketing um filtro de dados que exclua a coluna `email`.
4. Os analistas consultam com o Athena por meio de um grupo de trabalho com limite de varredura por consulta. Os painéis executivos se conectam ao Athena ou ao Redshift Spectrum pelo Quick.
5. Use regras de ciclo de vida do S3 para mover os dados brutos para classes mais baratas após 90 dias.

CTAS para converter o formato com o Athena:

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

Verificação de custo: uma consulta sobre 1 TB de CSV varre 1 TB. Depois de converter para Parquet e selecionar três de vinte colunas para um mês de doze, ela pode varrer bem menos de 1% disso.

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## Armadilhas comuns

- **Deixar os dados em CSV.** Converta para Parquet comprimido e particionado.
- **Particionar em excesso.** Milhões de partições minúsculas deixam as consultas lentas. Particione pelas colunas que as consultas filtram.
- **Gerenciar o acesso com uma política de bucket por equipe.** Use o Lake Formation para controle por coluna e por linha.
- **Rodar um crawler em um bucket enorme a cada consulta.** Agende-o e use projeção de partições quando for adequado.
- **Usar o Redshift para consultas raras.** O Athena não custa nada quando está ocioso.
- **Esquecer de proteger o lake.** Criptografe, bloqueie o acesso público, registre os acessos e aplique o privilégio mínimo.

## Foco do exame

- Construa um data lake com S3, Glue Data Catalog, Lake Formation e Athena.
- Transforme dados entre formatos, como CSV para Parquet, com Glue ou com CTAS do Athena.
- Escolha Athena, Redshift, EMR ou Glue para o trabalho.
- Proteja o lake com permissões em nível de coluna e de linha.
- Escolha uma abordagem de visualização e proteja-a com segurança em nível de linha.

## Resumo

- Um data lake mantém dados brutos e curados no S3, com serviços separados para cada tarefa.
- Formatos colunares comprimidos e partições reduzem o custo e o tempo das consultas.
- O Glue cataloga e transforma. O Athena consulta o S3 sem servidores. O Redshift atende BI pesado.
- O Lake Formation centraliza as permissões refinadas.
- O EMR atende ao processamento personalizado de grande porte.
- O Quick (QuickSight) oferece painéis, com segurança em nível de linha para os visualizadores.
