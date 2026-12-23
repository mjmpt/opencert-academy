---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: pt-br
title: "Data lakes, transformação e análise: S3, Glue, Lake Formation, Athena, EMR e AWS Quick Sight"
summary: "Transforme um conjunto de teste no Athena, compare resultados de consultas e verifique o que diferentes usuários de análise podem ler."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Marketing precisa dos totais de vendas sem os endereços de e-mail dos clientes
Uma varejista armazena transações das lojas e da web no S3. Analistas examinam um ano de arquivos CSV para produzir um painel diário. O marketing precisa de totais por loja. O financeiro precisa dos detalhes de transações para conciliação. O chamado de mudança pede reduzir os dados varridos, preservar as importações originais e provar que o marketing não consegue ler detalhes desnecessários dos clientes nos caminhos de dados compartilhados.
:::

## Defina os dados de entrada retidos e a saída analítica

Use um local S3 bruto para os arquivos recebidos. Adicione um local curado para registros padronizados e uma camada de consumo separada para agregados ou views restritas. A cópia bruta permite reprocessar os dados depois de um problema no schema ou de uma transformação com falha. Restrinja seu uso às pessoas e aos jobs apropriados. Registre o schema da origem, o local e as partições no AWS Glue Data Catalog. Um crawler pode inferir definições, mas a equipe deve testar mudanças de schema com os tipos esperados. Por exemplo, um identificador com zeros à esquerda pode ser inferido incorretamente como numérico. Verifique se valores representativos sobrevivem à conversão.

Um formato colunar como Parquet agrupa valores por coluna. Dependendo do formato e do layout de armazenamento, consultas que usam apenas parte das colunas podem ler menos dados do que em um CSV orientado a linhas. Particionar por dia pode permitir que uma consulta ignore dados de outros dias, se ela filtrar pela chave de partição. Quem pedir o ano inteiro ainda precisará ler um volume maior. Evite criar um arquivo separado para cada transação. Muitos objetos muito pequenos podem adicionar overhead de planejamento e acesso a arquivos. Meça o desempenho com tamanhos de arquivo realistas e predicados de consulta comuns.

| Trabalho de análise | Opção AWS | O que conferir |
|---|---|---|
| Catalogar arquivos S3 e criar transformações repetíveis | AWS Glue Data Catalog e jobs do AWS Glue | Schema, registro de partições, resultados do job e validação da saída |
| Executar SQL ocasional diretamente nos dados do S3 | Amazon Athena | Bytes varridos, filtros de partição, workgroup e resultados da consulta |
| Executar relatórios analíticos concorrentes e frequentes | Amazon Redshift ou Redshift Serverless | Desempenho de consultas, concorrência de carga de trabalho e custo da configuração escolhida |
| Executar uma transformação Spark ou Hive personalizada | Amazon EMR ou EMR Serverless | Runtime compatível, uso de recursos e correção da saída |
| Controlar acesso aos dados do lake catalogados | AWS Lake Formation quando compatível | Acesso de cada identidade, colunas, linhas e locais S3 subjacentes |
| Apresentar um dashboard de análise | AWS Quick Sight | Permissões do dataset, acesso de visualizadores e horário de atualização |

## Adapte o exemplo de formato CTAS do Athena do fornecedor

O [exemplo de formato e compressão CTAS do guia do Athena](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html) grava uma tabela derivada como Parquet com compressão Snappy. Esta adaptação seleciona um dia de uma tabela hipotética de vendas brutas e projeta um subconjunto dos dados para uma exportação de treinamento. O schema de origem usa `sale_day` como coluna de partição string e `gross_amount` como decimal. O database de treinamento `curated` e a tabela bruta `raw.sales_csv` precisam existir antes de executar a consulta. Use um workgroup do Athena e uma identidade de teste com as permissões adequadas em um sandbox real. O comando cria uma nova tabela no catálogo e grava os dados derivados no S3.

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

O exemplo não inclui `external_location` porque pressupõe um workgroup que impõe um local para os resultados das consultas. O Athena deriva o local da tabela nova do local de resultados configurado. Quando o workgroup permite que o chamador especifique o destino CTAS, use um prefixo vazio. O Athena não sobrescreve dados em um `external_location` existente e não vazio. Uma operação com falha pode deixar arquivos para trás. Revise o destino ou faça uma nova tentativa com uma tabela dedicada e um caminho limpo. Mantenha a saída separada dos arquivos brutos e confirme que o próprio local de resultados segue as regras de acesso e retenção da equipe.

Compare as contagens e os totais brutos com o mesmo filtro. Use uma amostra de entrada conhecida com um pedido de valor zero e uma transação corrigida. Verifique os valores decimais exatos na comparação. As consultas SELECT a seguir são somente leitura e podem ser adaptadas depois que o CTAS tiver êxito.

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

Registre os bytes varridos e o tempo decorrido pelo Athena para consultas equivalentes antes e depois da conversão. Não use como única evidência de melhoria de formato uma comparação entre uma varredura bruta de um ano inteiro e uma consulta curada de um único dia. Primeiro compare filtros de dados e colunas projetadas equivalentes; depois meça o efeito adicional da eliminação de partições. Um dashboard pode ler totais de vendas pré-agregados, o que altera tanto o trabalho da consulta quanto a atualidade dos dados exibidos. Registre quando o agregado é atualizado e o que acontece se uma entrada chega depois do horário limite de processamento.

Suponha que uma amostra de treinamento tenha duas transações da loja S-05 que totalizam 125,00, uma terceira corrigida para 0,00 e uma transação da loja S-09. Um total combinado das duas lojas pode parecer certo mesmo que uma transação esteja atribuída à loja errada. Compare contagens e somas decimais por loja, verifique um ID conhecido de pedido e inspecione o registro de mudança de schema. Se faltar um arquivo na origem, registre essa divergência separadamente de um erro de transformação. Assim, o analista pode decidir de forma reproduzível se publica o relatório ou aguarda os dados ausentes.

## Aplique controles de acesso onde os dados podem ser lidos

O Lake Formation pode aplicar permissões refinadas aos serviços e caminhos de acesso compatíveis, usando metadados do Glue Data Catalog. Registre as origens conforme necessário e conceda somente o acesso necessário à tabela, às colunas ou ao filtro de dados. Confira o hybrid access mode se a equipe estiver migrando uma configuração IAM existente. As permissões no local S3 bruto e no bucket de resultados das consultas Athena também precisam ser revisadas; caso contrário, um usuário pode ler arquivos fora do caminho de consulta governado que se pretendia usar.

Para a verificação de financeiro e marketing, use identidades de teste distintas com os papéis reais das equipes. A identidade do financeiro pode consultar os dados de transações necessários. A identidade do marketing pode consultar os totais curados e deve receber uma resposta de acesso negado ao tentar uma operação fora do acesso aprovado. Verifique se uma consulta bruta negada não deixou uma nova saída acessível à identidade de teste. Use registros sintéticos de clientes e mantenha as colunas protegidas fora da exportação de treinamento. Documente o que a identidade consegue consultar na camada semântica e quais prefixos S3 pode acessar diretamente.

O AWS Quick Sight é o recurso de business intelligence do AWS Quick. Material anterior usa o nome Amazon QuickSight. Para um dashboard, configure as permissões de dataset e de visualizadores, e verifique os controles de acesso compatíveis com o compartilhamento e a configuração de dados escolhidos. Confira as linhas exibidas a um visualizador autorizado do financeiro e a um do marketing, e confirme que as origens do dashboard seguem os mesmos limites de dados. Ao usar um dataset importado, meça o atraso de atualização separadamente do desempenho da consulta na origem.

Mantenha a operação de leitura pretendida pelo analista no registro de aceitação. Por exemplo, o financeiro pode confirmar um ID de pedido e comparar o total diário bruto, enquanto o marketing compara a quantidade de vendas por loja. Registre o horário de atualização do dashboard junto com o tempo de execução do Athena. Assim, os consumidores podem vincular o número a um snapshot de dados aprovado específico.

:::exam-lens Associe cada serviço ao seu papel no lake
Use Glue para catalogar e transformar dados, Athena para SQL sobre fontes de dados compatíveis e Redshift quando a carga analítica justificar um data warehouse. O Lake Formation pode aplicar permissões aos caminhos de dados catalogados compatíveis. Compare o custo das consultas e os resultados de acesso antes de considerar concluída a mudança no data lake.
:::
