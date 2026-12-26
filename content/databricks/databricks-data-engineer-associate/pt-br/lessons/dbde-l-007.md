---
id: dbde-l-007
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-ing-5
lang: pt-br
title: Conectar notebooks a bancos de dados externos com JDBC governado
summary: Use conexões JDBC do Unity Catalog para ler e gravar dados de bancos de dados externos compatíveis a partir de cargas de trabalho do
  Databricks.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/connect/jdbc-connection
  title: JDBC connection (Databricks)
  checked: '2026-12-13'
  expect:
  - A JDBC connection is a securable object in Unity Catalog
- url: https://docs.databricks.com/aws/en/connect/spark-data-sources
  title: Spark data sources (Databricks)
  checked: '2026-12-13'
  expect:
  - The Spark Data Source API lets you read from and write to external databases directly from Databricks
- url: https://docs.databricks.com/api/workspace/
  title: Databricks REST API reference
  checked: '2026-12-13'
  expect:
  - This reference contains information about the Databricks workspace-level application programming interfaces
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
Uma equipe financeira recebe diariamente uma tabela de liquidações de um sistema PostgreSQL externo. O notebook do Databricks precisa gravar registros selecionados em uma tabela Delta governada, enquanto as senhas do banco de dados devem ficar fora do código do notebook e os leitores do notebook não devem obter automaticamente acesso a todas as credenciais de origem. O administrador da plataforma de dados está avaliando o acesso JDBC direto e precisa de um padrão de conexão repetível e limitado.
:::

## O que você precisa saber

### JDBC no fluxo de dados do Databricks

Java Database Connectivity (JDBC) é uma interface de driver para conexões com bancos de dados. O Databricks pode usar JDBC com o Spark para ler e gravar dados em bancos de dados externos. Uma conexão JDBC do Unity Catalog reúne o driver, a URL, as credenciais e as opções de consulta permitidas em um objeto protegível. Os usuários que consultam por meio dessa conexão não precisam ver as credenciais armazenadas. A conexão pode ser reutilizada em tipos de computação compatíveis com o Unity Catalog, o que reduz a quantidade de segredos por notebook e centraliza mais a revisão de acesso.

Esse fluxo move dados por meio de uma carga de trabalho do Spark. O banco de dados externo executa a consulta de origem, e a computação do Databricks recebe as linhas para processamento pelo Spark. Em seguida, um notebook pode validar, transformar e persistir o resultado em uma tabela Delta. Isso é diferente de consultar um catálogo externo por meio de federação, em que o acesso somente leitura pode evitar a cópia de dados para o lakehouse. Escolha de acordo com a tarefa: o objetivo aqui é gravar os dados, portanto a transferência e a gravação fazem parte do projeto.

### Propriedade e permissões da conexão

Uma conexão é um recurso governado, não uma string a ser copiada entre notebooks. Um administrador a cria com a URL do banco de dados, as dependências do driver, as credenciais e uma lista de permissões de opções que os usuários podem passar no momento da consulta. As concessões do Unity Catalog controlam quem pode usar a conexão. Os JARs do driver armazenados em um volume do Unity Catalog também precisam de permissões de leitura apropriadas para o usuário da conexão. Ao usar coordenadas Maven, especifique a versão do driver, pois, se ela for omitida, poderá ser selecionada a versão disponível no momento da instalação.

O acesso ao notebook e o acesso ao banco de dados continuam sendo questões separadas. Um usuário pode ter permissão para executar um notebook, mas não para alterar a conexão, inspecionar suas credenciais ou conceder acesso a outras entidades. As permissões no lado da origem ainda limitam o que a conta do banco de dados pode ler ou gravar. Use uma identidade de banco de dados com privilégios mínimos e prefira uma identidade somente leitura para trabalhos de extração que não precisem modificar a origem. Armazene os dados de destino no catálogo e no esquema pretendidos do Unity Catalog e conceda acesso aos consumidores nesse local, em vez de distribuir credenciais da origem.

### Comportamento de leitura, pushdown e limites

A API Spark Data Source pode ler uma tabela e mapear o esquema do banco de dados para tipos SQL do Spark. Uma opção de consulta pode executar SQL na origem externa, de modo que a filtragem e a agregação ocorram nela. Isso pode reduzir as linhas transferidas, mas também significa que a sintaxe SQL e o comportamento da carga dependem do banco de dados de origem. Limite as consultas, inspecione os planos no lado da origem com ferramentas de banco de dados quando necessário e agende a extração para que ela não concorra com cargas de trabalho transacionais.

A documentação do Databricks distingue conexões JDBC usadas com a API Spark Data Source e a API SQL Remote Query. A API Spark não aceita uma URL e um host incorporados no código da aplicação quando uma conexão governada é usada. O código identifica a conexão pelo nome, e as opções passadas no momento da consulta são restritas às incluídas na lista de permissões de opções externas. A origem JDBC do Spark não oferece suporte a DML arbitrário em nível de linha, como `UPDATE` e `DELETE`, no banco de dados externo. Suas operações de gravação seguem padrões de acréscimo ou substituição em nível de tabela. Trate essa interface como um meio de movimentação de dados em lote, não como substituta de um cliente de transações da aplicação.

### Clientes REST e feeds de API

Algumas origens expõem registros por meio de uma API REST, em vez de um driver de banco de dados. Um notebook pode chamar essa API com um cliente aprovado, normalizar as páginas retornadas em um DataFrame do Spark e gravá-las em um destino Delta governado. O engenheiro precisa gerenciar a paginação, as respostas de limite de taxa, o comportamento de novas tentativas, a persistência de cursores e o tratamento de credenciais. Não trate uma resposta HTTP bem-sucedida como prova de que todas as páginas foram carregadas. Persista um cursor da origem somente após a gravação correspondente no destino ser concluída com êxito e garanta que as novas tentativas sejam seguras quando o serviço retornar páginas sobrepostas. Para operações no workspace do Databricks, use a semântica e a autenticação documentadas da API REST do Databricks, em vez de reaproveitar uma chamada de API de fonte de dados.

### Escolha de uma interface cliente

A mesma plataforma oferece drivers JDBC e ODBC para aplicações externas que se conectam ao Databricks, além de APIs do Spark para notebooks que se conectam a fontes externas. A direção importa. Uma ferramenta de BI para desktop pode usar o driver ODBC do Databricks para consultar um warehouse do Databricks SQL. Um notebook pode usar uma conexão JDBC para ler dados de uma origem PostgreSQL. Ambos envolvem conectividade com bancos de dados, mas atendem a lados opostos do fluxo de movimentação. APIs REST são apropriadas para operações no workspace ou serviços sem interfaces de banco de dados, mas não substituem automaticamente um projeto de extração de banco de dados.

| Interface | Chamador e direção típicos | Decisão principal |
|---|---|---|
| Conexão JDBC do Unity Catalog com Spark | Notebook ou trabalho do Spark lê ou grava em banco de dados externo | Governar credenciais e reutilizar a configuração do driver |
| Driver ODBC ou JDBC do Databricks | Aplicação externa se conecta à computação do Databricks | Compatibilizar o driver com o ecossistema do cliente |
| API REST | Aplicação chama uma operação do workspace do Databricks | Usar a semântica, a autenticação e os limites de taxa da API do recurso |
| Lakehouse Federation | O Databricks consulta dados externos compatíveis no local | Preferir quando o acesso somente leitura sem ingestão atende à necessidade |

## Como funciona na prática

Para o feed de liquidações, o administrador provisiona uma conexão do Unity Catalog para PostgreSQL, escolhe um driver compatível de um volume aprovado ou de uma coordenada Maven e define uma lista de permissões para as opções permitidas. O proprietário da conexão testa a acessibilidade da rede e as concessões no banco de dados. Um leitor do notebook recebe somente as permissões necessárias para usar essa conexão e gravar no esquema de destino. O notebook lê um intervalo de datas limitado, verifica a contagem de linhas e os campos obrigatórios e, em seguida, acrescenta o lote validado ao destino.

Uma leitura representativa do Spark identifica a conexão governada, em vez de incorporar o segredo ou os detalhes do host:

```python
settlement = (spark.read.format("jdbc")
    .option("databricks.connection", "finance_source")
    .option("dbtable", "public.settlement")
    .load())

filtered = settlement.where("settlement_date >= '2026-12-12'")
(filtered.write.format("delta")
    .mode("append")
    .saveAsTable("finance.bronze.settlement"))
```

As opções exatas da conexão dependem da lista de permissões e do driver de origem. Antes de usar o notebook, teste com um intervalo de datas pequeno e compare as contagens com as da origem. Se o limite de memória do driver for atingido, a documentação do Databricks especifica um limite de memória de 400 MiB para o driver JDBC e sugere considerar um `fetchSize` menor. Um tamanho de busca menor reduz cada lote de recuperação, mas pode aumentar o número de viagens de ida e volta. É uma escolha de ajuste operacional, não uma solução para uma extração sem limites.

Em produção, torne a carga executável novamente com segurança. Defina uma janela de extração estável ou um marcador de progresso, registre o último intervalo confirmado com sucesso e garanta que o tratamento do destino seja seguro para novas tentativas. Uma tarefa pode falhar depois da leitura, mas antes do registro da conclusão. Se uma nova execução acrescentar os mesmos dados duas vezes, a lógica de gravação precisa de uma chave de deduplicação ou de uma estratégia de mesclagem posterior. Não resolva isso excluindo linhas da origem. Preserve a extração bruta ou um registro de auditoria da origem quando a política de retenção permitir e registre as contagens de linhas e os registros rejeitados nos logs do trabalho.

### Revisão operacional

Antes de aprovar a conexão, revise seu proprietário, a identidade da origem, as concessões, a versão do driver, a rota de rede, o namespace de destino e a lista de permissões de opções. Confirme se o trabalho deve ler ou gravar externamente. Em um trabalho de leitura, evite conceder privilégios de alteração no banco de dados apenas porque o mesmo conector também pode oferecer suporte a gravações. Verifique se o notebook não imprime propriedades da conexão, credenciais ou registros brutos com dados pessoais. Ocultar as credenciais dentro da conexão não impede que um notebook registre os dados que lê.

Teste falhas em várias camadas. Um problema ao carregar o driver aponta para a instalação de dependências ou o acesso ao volume. Um tempo limite de conexão aponta para roteamento, DNS, firewall ou disponibilidade da origem. Um erro de autenticação aponta para credenciais ou concessões na origem. Um erro de mapeamento de esquema aponta para tipos incompatíveis na origem ou suposições do notebook. Distinguir essas camadas ajuda o engenheiro de plantão a agir sem ampliar permissões como primeira resposta. Registre o nome da conexão, a execução da tarefa, a janela da consulta de origem e a categoria da falha, mas mantenha os segredos fora do chamado de incidente.

:::predict Um notebook se conecta com sucesso para seu autor, mas falha em um job agendado. Qual identidade o administrador deve verificar?
Compare a identidade de execução do job com as permissões do autor na conexão governada e no banco de dados externo. Verifique separadamente a conectividade de rede a partir da computação do job. Não coloque credenciais pessoais no notebook.
:::

:::warning Erros comuns
- **Colocar credenciais em valores literais do notebook.** Use uma conexão governada para que a revisão de acesso não dependa da verificação de cada notebook.
- **Confundir a direção da conexão.** Os drivers JDBC e ODBC do Databricks atendem clientes que se conectam ao Databricks; o JDBC do Spark pode se conectar a um banco de dados externo.
- **Supor que a origem JDBC oferece suporte a atualizações em nível de linha.** Use o comportamento documentado de leitura e gravação em nível de tabela ou um caminho de aplicação específico da origem para DML transacional.
- **Permitir opções de consulta arbitrárias.** Restrinja as opções pela lista de permissões da conexão e conceda seu uso de forma restrita.
- **Extrair uma tabela transacional inteira em cada execução.** Use predicados ou marcadores de progresso com limites e valide o impacto na origem.
- **Tratar uma leitura bem-sucedida do Spark como governança completa.** Revise separadamente as concessões na origem, as permissões do Unity Catalog, as concessões no destino e os logs do notebook.
:::

:::exam-lens Foco no exame
- Diferencie o acesso JDBC do notebook à origem da conexão de um cliente externo ao Databricks.
- Explique como uma conexão do Unity Catalog governa os detalhes do driver e as credenciais.
- Reconheça o comportamento e os limites de gravação em nível de tabela da API JDBC do Spark.
- Selecione um projeto de ingestão direta quando a tarefa exigir materializar dados externos no Delta.
:::

## Resumo

- As conexões JDBC do Unity Catalog centralizam as configurações de bancos de dados externos e o acesso às credenciais.
- O Spark pode ler e gravar dados de bancos de dados externos compatíveis por meio de JDBC.
- Use identidades de origem com privilégios mínimos e governe as tabelas de destino separadamente.
- Leituras limitadas, gravações seguras para novas tentativas e logs cuidadosos fazem parte de um projeto de ingestão em produção.
- Use drivers ODBC ou JDBC do Databricks quando uma aplicação externa se conectar ao próprio Databricks.
