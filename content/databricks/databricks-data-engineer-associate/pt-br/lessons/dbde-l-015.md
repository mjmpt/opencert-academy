---
id: dbde-l-015
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-6
lang: pt-br
title: Escolha o tipo certo de conjunto de dados Gold
summary: Escolha o tipo certo de conjunto de dados Gold.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ldp/concepts
  title: Lakeflow pipeline concepts
  checked: '2026-12-13'
  expect:
  - A materialized view
- url: https://docs.databricks.com/aws/en/ldp/concepts/materialized-views
  title: Materialized views
  checked: '2026-12-13'
  expect:
  - materialized views cache the results and refresh them on a specified interval
  - Incremental refresh requires serverless compute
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
Uma equipe de operações de varejo publica um painel sobre vendas e devoluções limpas. Os gerentes de loja precisam de resumos horários atualizados, os analistas usam cálculos intermediários durante o desenvolvimento e vários relatórios downstream consultam repetidamente o mesmo agregado com junções. O responsável pelo pipeline deve selecionar os tipos de conjunto de dados com base na atualidade, persistência e semântica de atualização, em vez de tratar cada objeto como o mesmo tipo de tabela.
:::

## O que você precisa saber

### Tabelas e exibições têm funções diferentes
Uma tabela armazena dados como um objeto gerenciado ou externo, com propriedade e ciclo de vida próprios. Uma exibição regular armazena uma definição de consulta e a avalia quando é consultada. Em um pipeline do Lakeflow, uma exibição temporária tem escopo limitado ao pipeline e não é persistida como um conjunto de dados. Ela é útil para nomear uma transformação intermediária, verificar a lógica e evitar o armazenamento de dados que os usuários downstream não precisam de forma independente.

Uma exibição materializada é definida por consulta, mas tem resultados armazenados. Ela pode ser consultada como uma tabela, enquanto o Databricks mantém os resultados durante as atualizações do pipeline. Isso é útil para junções e agregações repetidas consumidas por vários relatórios. Ela requer armazenamento e trabalho de atualização, e a atualidade dos dados depende da agenda de atualização e da execução do pipeline. Não é um mecanismo de atendimento com latência de milissegundos. Algumas alterações podem exigir um recálculo completo. A atualização incremental requer computação serverless; em computação clássica, as exibições materializadas são recalculadas por completo a cada atualização, de acordo com a documentação do produto citada.

Uma tabela de streaming é uma tabela gerenciada que serve como destino para fluxos de streaming. Ela é adequada a fontes que crescem continuamente ou são orientadas a acréscimos, bem como ao processamento incremental. Não a selecione apenas porque a palavra “streaming” parece indicar maior velocidade. Se as linhas da fonte puderem ser atualizadas ou excluídas e a saída precisar refletir o estado atual da fonte, uma exibição materializada ou um padrão CDC apropriado pode ser mais adequado. Os pipelines do Lakeflow também podem definir fluxos AUTO CDC para eventos de alteração, com semântica distinta da simples adição de cada registro recebido.

### A seleção depende da atualidade e dos consumidores
Faça quatro perguntas. A saída precisa ser persistida? Quem a consome, incluindo consumidores fora do pipeline? Qual deve ser a atualidade dos dados? Os dados upstream podem ser corrigidos ou excluídos? Um cálculo intermediário sem leitores próprios geralmente deve ser uma exibição. Um destino de eventos com muitos acréscimos, que processa novos registros incrementalmente, deve ser uma tabela de streaming. Um agregado de alto custo usado por muitos leitores deve ser uma exibição materializada se o modelo de atualização atender à necessidade de atualidade. Uma tabela convencional é apropriada quando um processo grava um resultado durável cujo ciclo de vida e método de atualização são gerenciados diretamente.

Uma exibição materializada pode ser armazenada no Unity Catalog e consultada por consumidores além do pipeline que a define. Uma exibição de pipeline não é materializada e permanece dentro desse pipeline. Essa distinção afeta tanto a reutilização quanto o planejamento de acesso. Evite criar um objeto persistente para cada expressão intermediária, pois cada objeto materializado traz questões de atualização, armazenamento, permissões e propriedade. Por outro lado, não oculte um contrato compartilhado em uma exibição temporária quando vários trabalhos precisarem de um resultado publicado estável.

### Comportamento de pipeline declarativo
Os pipelines do Lakeflow definem conjuntos de dados e dependências de forma declarativa. O pipeline analisa as dependências e orquestra a ordem de execução. Você descreve a consulta e o tipo de destino; a plataforma gerencia o fluxo que atualiza o conjunto de dados. Isso difere de agendar manualmente um notebook que grava uma tabela, caso em que o código e a configuração do trabalho precisam controlar explicitamente a execução. A escolha do tipo de conjunto de dados ainda determina a semântica; a orquestração do pipeline não transforma uma exibição em saída persistida nem faz com que um destino de streaming somente de acréscimos processe automaticamente correções arbitrárias.

As exibições materializadas acompanham as alterações upstream e podem processá-las incrementalmente. O sistema pode escolher um recálculo completo quando necessário para preservar a correção. Portanto, estime o custo de atualização com base na consulta e no tamanho da fonte e, em seguida, inspecione o histórico de atualizações em vez de presumir que toda execução é incremental. Tanto uma tabela quanto uma exibição materializada podem ser lidas com SQL, mas esse padrão de acesso compartilhado não torna idênticos seus modelos de manutenção. Uma exibição também pode parecer consultável em um notebook e ainda assim não estar disponível como saída de pipeline publicada de forma independente.

Para o painel de varejo, a equipe pode manter uma tabela de streaming para os eventos de vendas recebidos, somente de acréscimos, definir uma exibição materializada para resumos diários com junções e usar exibições temporárias para expressões reutilizáveis locais ao pipeline. Devoluções que alteram transações anteriores precisam de processamento que considere correções, e não de acréscimos ingênuos. O responsável pelo painel deve declarar o intervalo de atualidade aceitável e validar se a atualização da exibição materializada o atende. Os analistas podem testar saídas intermediárias durante o desenvolvimento sem persistir cada etapa. Publique apenas o conjunto de dados cujo contrato os consumidores downstream realmente precisam.

## Como funciona na prática

Para a carga de trabalho do varejo, associe cada conjunto de dados a um contrato de consumidor. Uma expressão limpa local ao pipeline pode ser uma exibição. Eventos de vendas recebidos, somente de acréscimos, podem ser gravados em uma tabela de streaming. Um resumo diário com junções, compartilhado por consultas do painel, pode ser uma exibição materializada quando seu intervalo de atualização atender à meta de atualidade do negócio. Uma tabela de instantâneo gerenciada diretamente continua sendo apropriada quando uma tarefa upstream grava intencionalmente uma extração fixa e é responsável pela política de substituição.

```sql
CREATE OR REFRESH MATERIALIZED VIEW gold.daily_store_sales AS
SELECT business_date, store_id,
       SUM(quantity * unit_price) AS gross_sales,
       COUNT(*) AS sale_events
FROM silver.unique_sales
GROUP BY business_date, store_id;
```

A declaração exata do pipeline e a sintaxe compatível dependem da interface de criação e do runtime, portanto valide a definição escolhida na referência atual do pipeline. A decisão operacional independe da sintaxe: o resultado é persistido e atualizado como uma exibição materializada. Teste uma correção tardia em uma transação de origem e verifique o valor Gold resultante após uma atualização do pipeline. Confirme também se as identidades downstream previstas podem consultar a exibição e se os requisitos de recursos de atualização são compatíveis com o projeto do workspace.

| Tipo de conjunto de dados | Resultado armazenado | Uso típico | Principal consideração operacional |
|---|---|---|---|
| Exibição | Não, avaliada sob demanda | Lógica intermediária do pipeline | Escopo do pipeline e computação repetida |
| Exibição materializada | Sim, atualizada a partir da consulta | Agregações e junções compartilhadas | Latência de atualização, custo de recálculo, armazenamento |
| Tabela de streaming | Sim, destino de streaming | Fluxos incrementais de acréscimo ou CDC | Semântica da fonte e das atualizações |
| Tabela | Sim, dados gerenciados diretamente | Saída durável com ciclo de vida de gravação explícito | O gravador é responsável pela substituição e consistência |

Meça a atualidade desde a chegada da fonte até a atualização bem-sucedida do pipeline, e não apenas pela duração da consulta do painel. A manutenção de uma exibição materializada pode levar segundos ou minutos, enquanto uma exibição regular reflete suas fontes quando é consultada. Se um processo de negócio exigir visibilidade imediata dos eventos, um agregado materializado pode não atender a essa necessidade. Se muitas consultas consumirem um resultado, recalcular uma junção complexa em cada consulta pode ser ineficiente. Registre essas compensações no contrato do conjunto de dados e revise-as quando o comportamento da fonte mudar.

:::predict O painel lê uma agregação cara centenas de vezes por dia. Ele aceita resultados atualizados de hora em hora. O que o responsável deve comparar com uma consulta ao vivo?
Avalie uma agregação mantida na granularidade do relatório. Inclua o tempo de atualização, o armazenamento, o custo das consultas repetidas e a idade máxima dos dados vistos pelos usuários. Verifique como uma correção tardia chega à próxima atualização.
:::

:::warning Armadilhas comuns
- **Usar uma tabela de streaming para dados de fonte mutáveis sem um plano de correção.** Combine a semântica do destino com as atualizações e exclusões da fonte.
- **Presumir que uma exibição materializada sempre é atualizada de forma incremental.** Verifique os requisitos de computação e o histórico de atualizações.
- **Publicar uma exibição de pipeline para um consumidor externo.** Confirme se a saída é persistida e visível fora do pipeline que a define.
- **Materializar todas as expressões intermediárias.** Persista apenas conjuntos de dados com necessidade de consumidor ou de ciclo de vida.
- **Esperar que uma exibição materializada ofereça atualidade de milissegundos.** Compare a cadência e a latência de atualização com o contrato do consumidor.
- **Tratar o acesso de leitura por SQL como prova de comportamento de manutenção idêntico.** Uma tabela, exibição, tabela de streaming e exibição materializada têm semânticas de gravação distintas.
:::

:::exam-lens Foco na prova
- Compare o comportamento de armazenamento e avaliação de exibições e conjuntos de dados persistidos.
- Selecione uma tabela de streaming para fontes incrementais adequadas e uma exibição materializada para resultados de consulta mantidos.
- Considere os consumidores downstream dentro e fora de um pipeline.
- Reconheça que a atualização de exibições materializadas pode ser incremental ou exigir recálculo.
- Associe a semântica do conjunto de dados às mutações da fonte e ao intervalo de atualidade prometido.
:::

## Resumo

- Uma exibição é avaliada quando consultada, enquanto os tipos de conjunto de dados persistidos retêm resultados gerenciados.
- Tabelas de streaming dão suporte ao processamento incremental para fontes de streaming adequadas.
- Exibições materializadas mantêm resultados de consulta e podem ser atualizadas incrementalmente ou recalculadas.
- Escolha com base na atualidade, nos padrões de mutação e em quem consome os dados.
- Confirme os limites do pipeline e o comportamento de atualização antes de publicar um conjunto de dados Gold.
