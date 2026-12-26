---
id: dbde-l-003
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-1
lang: pt-br
title: Ingerir arquivos em alteração sem reproduzir cegamente a origem
summary: Escolha entre Auto Loader e COPY INTO para ingestão incremental de arquivos na nuvem, com pontos de verificação e controles de esquema.
origin: ai-draft
sources:
- url: https://docs.databricks.com/en/ingestion/cloud-object-storage/auto-loader/index.html
  title: What is Auto Loader?
  checked: '2026-12-13'
  expect:
  - What is Auto Loader?
- url: https://docs.databricks.com/en/ingestion/cloud-object-storage/copy-into/index.html
  title: Get started using COPY INTO to load data
  checked: '2026-12-13'
  expect:
  - COPY INTO
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Cenário
Uma equipe de logística recebe arquivos de entrega de transportadoras no armazenamento de objetos na nuvem ao longo do dia. O notebook atual lista o diretório inteiro e recarrega todos os arquivos a cada execução, criando registros duplicados e longos tempos de execução. O operador precisa selecionar um padrão de ingestão incremental, preservar o estado de reinicialização e decidir como tratar novas colunas antes de os dados entrarem em uma tabela Bronze governada.
:::

## O que você precisa saber

### Separe a descoberta de arquivos das gravações na tabela

Um projeto de ingestão precisa responder como os novos arquivos são descobertos, como os arquivos processados são lembrados, como os registros são gravados e o que acontece quando o esquema da origem muda. Ler um caminho repetidamente sem estado pode causar a reprodução dos dados. Um pipeline robusto usa um mecanismo incremental compatível e um destino explícito. Ele também torna as novas tentativas suficientemente seguras para o comportamento de entrega esperado.

O Databricks oferece o Auto Loader para ingestão incremental de arquivos e `COPY INTO` para carregamento idempotente de arquivos em tabelas Delta. Eles atendem a necessidades relacionadas com modelos operacionais diferentes. O Auto Loader é uma fonte de dados do Spark projetada para descoberta escalável de arquivos e ingestão em fluxo. `COPY INTO` é um comando SQL que carrega novos arquivos de um caminho para uma tabela Delta e mantém o controle dos arquivos já carregados. O volume de arquivos, a taxa de chegada, o modo de processamento, o comportamento do esquema e a interface desejada para o pipeline orientam a escolha.

### O Auto Loader mantém o progresso da descoberta

O Auto Loader usa o formato de origem `cloudFiles`. Uma consulta de fluxo lê arquivos do armazenamento na nuvem e grava linhas em um destino. Seu ponto de verificação registra o progresso e dá suporte à recuperação após uma reinicialização. O ponto de verificação deve ser armazenado em um local durável e exclusivo para essa consulta de fluxo. Excluí-lo ou reutilizá-lo sem cuidado pode fazer com que os arquivos sejam descobertos novamente ou que o estado de processamento se torne inconsistente. Mantenha os caminhos dos pontos de verificação separados entre fluxos independentes e proteja-os contra limpezas ad hoc.

O Auto Loader pode usar modos de listagem de diretório ou de notificação de arquivos, com configurações e pré-requisitos específicos da nuvem. A listagem é simples em muitos casos, enquanto as notificações podem reduzir o trabalho repetido de listagem em maior escala quando configuradas corretamente. Não escolha um modo apenas com base na escala teórica. Verifique as permissões, a infraestrutura de eventos, os padrões de chegada dos arquivos e a responsabilidade operacional. Um pipeline deve ser testado com arquivos que chegam com atraso, novas tentativas e uma reinicialização controlada.

A inferência e a evolução do esquema também são decisões explícitas. O Auto Loader pode inferir um esquema inicial e capturar novas colunas observadas em um local de esquema. Dependendo do modo de evolução configurado, uma coluna adicionada pode atualizar o esquema e reiniciar o fluxo ou afetá-lo de outra maneira. Os pipelines de produção devem definir o comportamento esperado e o que acontece quando o tipo de um campo muda ou chegam dados malformados. A evolução do esquema não substitui a validação da qualidade dos dados.

### COPY INTO é um carregamento incremental orientado a SQL

`COPY INTO` carrega arquivos do armazenamento na nuvem para uma tabela Delta e pode evitar o recarregamento de arquivos que já processou. Muitas vezes, é conveniente para um carregamento em lote agendado ou iniciado manualmente. Como o comando registra o histórico de carregamento junto à tabela de destino, executá-lo novamente no mesmo local de origem pode processar arquivos recém-chegados sem uma varredura personalizada do diretório. A tabela e o acesso à origem ainda exigem permissões e configurações corretas.

A seleção de arquivos pode ser restringida por caminho de origem, formato de arquivo, opções e padrões. Uma execução de produção deve usar uma convenção de origem estável e validar se os arquivos selecionados correspondem ao lote pretendido. Se os arquivos de origem forem sobrescritos no mesmo local, movidos ou representados por cópias duplicadas com novos nomes, o comportamento de idempotência esperado pode não corresponder ao significado comercial de um registro. A deduplicação da ingestão por identidade do arquivo não elimina automaticamente eventos comerciais repetidos em arquivos diferentes.

### Lote e fluxo são modos operacionais, não garantias de qualidade dos dados

A ingestão em lote é executada em intervalos escolhidos e processa um conjunto limitado de arquivos disponíveis. A ingestão em fluxo processa as chegadas continuamente ou de forma incremental, usando estado persistido. Ambos podem ser projetados para evitar a releitura de arquivos já processados. Um lote agendado pode ser mais simples quando uma origem entrega uma partição diária. Um fluxo pode reduzir a latência quando as chegadas são contínuas e os consumidores downstream precisam de dados atualizados.

Em qualquer modo, preserve os campos da origem bruta sempre que possível e adicione metadados de ingestão, como o arquivo de origem e o horário de processamento, de acordo com o projeto dos dados. Grave em uma camada Bronze e, em seguida, valide e padronize os dados em transformações downstream. Uma leitura de arquivo bem-sucedida não comprova que os registros atendem às regras comerciais. Monitore as contagens de linhas, os registros corrompidos, as mudanças de esquema e os atrasos da origem.

| Necessidade | Auto Loader | COPY INTO |
|---|---|---|
| Interface do pipeline | Fluxo do Spark ou modos em lote disponíveis | Comando SQL, geralmente em lote agendado |
| Estado de progresso | Ponto de verificação do fluxo e local do esquema, conforme configurado | Rastreamento de carregamento associado à tabela de destino |
| Descoberta de arquivos | Listagem ou modos de notificação compatíveis | Examina o caminho de origem especificado e seleciona arquivos não processados |
| Tratamento do esquema | Inferência e comportamento de evolução configurável | Esquema explícito e opções SQL determinam a interpretação do carregamento |
| Adequado para | Fluxo contínuo e escalável de chegadas com processamento por pontos de verificação | Ingestão repetível de arquivos em Delta baseada em SQL |

## Como funciona na prática

A equipe de logística recebe arquivos JSON delimitados por nova linha continuamente. Ela decide usar o Auto Loader porque a latência de chegada é importante e o pipeline já é executado como um pipeline do Lakeflow. O destino é uma tabela Delta Bronze. O local do esquema e o ponto de verificação são caminhos duráveis dedicados a esse pipeline. Um padrão PySpark simplificado é:

```python
from pyspark.sql.functions import current_timestamp, input_file_name

source = (spark.readStream
    .format("cloudFiles")
    .option("cloudFiles.format", "json")
    .option("cloudFiles.schemaLocation", "s3://company-state/bronze/carrier/schema")
    .load("s3://company-landing/carrier/"))

bronze = (source
    .withColumn("_ingested_at", current_timestamp())
    .withColumn("_source_file", input_file_name()))

(bronze.writeStream
    .option("checkpointLocation", "s3://company-state/bronze/carrier/checkpoint")
    .toTable("main.logistics.bronze_carrier_events"))
```

Os caminhos ilustram locais de armazenamento de objetos. Em um workspace real, use o padrão de acesso ao armazenamento aprovado e verifique se a identidade do pipeline tem os privilégios necessários. A equipe valida o formato, o local do esquema, a exclusividade do ponto de verificação e a tabela de destino antes de habilitar o agendamento de produção. Ela testa um arquivo novo, uma reinicialização, um arquivo atrasado e um arquivo com um campo opcional adicional em um destino que não seja de produção. Em seguida, confirma as contagens e o comportamento do esquema.

Se a mesma equipe receber, em vez disso, uma exportação diária de um parceiro e precisar apenas de um carregamento agendado, uma tarefa SQL poderá usar `COPY INTO`:

```sql
COPY INTO main.logistics.bronze_carrier_events
FROM 's3://company-landing/carrier/daily/'
FILEFORMAT = JSON
FORMAT_OPTIONS ('multiLine' = 'false');
```

O operador deve confirmar se a plataforma aceita as opções de formato escolhidas para os dados específicos e se a estrutura de colunas da tabela corresponde aos registros recebidos. Teste a execução repetida e um arquivo adicional para que a equipe entenda como o histórico de carregamento se comporta. Se um parceiro reenviar um arquivo corrigido com um novo nome, o trabalho poderá ingeri-lo como um arquivo novo. Essa política de correção pertence ao modelo de dados downstream, não a uma suposição sobre o rastreamento de arquivos.

:::predict A origem publica um arquivo corrigido com o nome antigo. Os registros de ontem já chegaram ao destino. O que um plano de recuperação precisa identificar antes de redefinir o estado da ingestão?
Identifique a entrega corrigida, as chaves de negócio afetadas e as gravações anteriores. Decida como as linhas corrigidas substituirão as versões anteriores. Reprocessar um diretório pode repetir histórico sem relação com a correção.
:::

:::warning Erros comuns
- **Reler todo o caminho de origem a cada execução.** Use um mecanismo incremental com estado de progresso durável.
- **Reutilizar ou excluir um ponto de verificação sem cuidado.** Trate os locais do ponto de verificação e do esquema como estado do pipeline, com responsabilidade definida.
- **Supor que a idempotência de arquivos equivale à deduplicação de eventos comerciais.** Arquivos diferentes podem conter o mesmo evento lógico.
- **Permitir mudanças de esquema sem uma resposta definida.** Configure o comportamento de evolução e valide as mudanças de tipo.
- **Escolher notificações sem assumir a responsabilidade pelos pré-requisitos da nuvem.** Verifique permissões, configuração e responsabilidades de manutenção.
- **Supor que uma ingestão bem-sucedida significa dados válidos.** Monitore contagens, registros malformados, atualização dos dados e verificações de qualidade downstream.
:::

:::exam-lens Foco do exame
- Selecione Auto Loader ou `COPY INTO` com base no padrão de chegada e na interface do pipeline.
- Explique como os pontos de verificação ou o rastreamento de carregamento dão suporte ao processamento incremental.
- Identifique a inferência e a evolução do esquema como escolhas explícitas de configuração.
- Diferencie o rastreamento no nível do arquivo da deduplicação no nível comercial.
:::

## Resumo

- A ingestão incremental precisa de comportamento explícito para descoberta, progresso, esquema e novas tentativas.
- O Auto Loader usa `cloudFiles` e processamento por pontos de verificação para arquivos que chegam.
- `COPY INTO` é um carregamento incremental orientado a SQL para uma tabela Delta.
- Os locais do ponto de verificação e do esquema são estados duráveis e devem ser exclusivos para cada fluxo.
- A evolução do esquema exige uma resposta operacional definida.
- Valide o conteúdo dos arquivos e a semântica comercial depois que a transferência for concluída.
