---
id: dbde-l-001
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-plat-1
lang: pt-br
title: Rastreie uma tabela Delta governada desde o armazenamento até o SQL
summary: Relacione o armazenamento do lakehouse, as transações do Delta Lake e as permissões do Unity Catalog durante uma alteração de acesso
  em produção.
origin: ai-draft
sources:
- url: https://docs.databricks.com/en/lakehouse/index.html
  title: What is a data lakehouse?
  checked: '2026-12-13'
  expect:
  - combines the benefits of data lakes
- url: https://docs.databricks.com/en/delta/index.html
  title: What is Delta Lake in Databricks?
  checked: '2026-12-13'
  expect:
  - optimized storage layer
- url: https://docs.databricks.com/en/data-governance/unity-catalog/index.html
  title: What is Unity Catalog?
  checked: '2026-12-13'
  expect:
  - unified governance layer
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
Uma equipe regional de análise de saúde transferiu extrações de atendimentos de uma coleção de notebooks para um lakehouse compartilhado. Um analista de relatórios consegue consultar uma tabela, mas recebe um erro de acesso em outra tabela do mesmo catálogo. O operador da plataforma precisa explicar qual camada armazena os registros, qual camada governa o acesso às tabelas e o que deve ser inspecionado antes de alterar as concessões.
:::

## O que você precisa saber

### O lakehouse combina armazenamento e acesso analítico

Um lakehouse de dados oferece suporte a dados armazenados em formatos de arquivo abertos e acrescenta recursos esperados de bancos de dados analíticos. No Databricks, os arquivos no armazenamento de objetos na nuvem continuam sendo a camada de dados durável. Tabelas, notebooks, SQL warehouses e tarefas de engenharia de dados oferecem diferentes maneiras de trabalhar com esses dados. Separar armazenamento de computação permite que um mecanismo de consulta SQL leia tabelas governadas sem transformar um cluster de notebook no local permanente dos registros.

Essa distinção é útil operacionalmente. Se um cluster de tarefa agendada for encerrado após gravar uma tabela, os dados da tabela poderão permanecer no armazenamento. Outro recurso de computação autorizado poderá consultá-los depois. Portanto, o ciclo de vida da tabela não é igual ao ciclo de vida do cluster que a processou. Os operadores devem evitar tratar um cluster interrompido como evidência de que os dados foram excluídos, ou tratar o caminho de um notebook como a única identidade dos dados.

### O Delta Lake fornece transações para tabelas

O Delta Lake é a camada de armazenamento usada para tabelas do Databricks. Ele adiciona um log de transações junto aos arquivos de dados. O log registra alterações na tabela e permite que os leitores identifiquem uma versão consistente da tabela enquanto ocorrem gravações. Isso é diferente de colocar arquivos Parquet arbitrários em uma pasta e presumir que somente a pasta fornece semântica de transação para tabelas. As tabelas Delta ainda armazenam arquivos de dados no armazenamento de objetos na nuvem, mas o log coordena o estado da tabela.

Uma gravação na tabela pode criar uma nova versão, e as operações compatíveis podem disponibilizar versões anteriores para viagem no tempo ou recuperação. Esses recursos têm limites de retenção e configuração. Não prometa que todas as versões históricas permanecerão consultáveis para sempre. Trate as configurações de retenção, o comportamento de vacuum e os requisitos de backup como decisões operacionais separadas. O ponto principal da arquitetura é que o Delta Lake gerencia o estado e as transações da tabela sobre arquivos, enquanto o Unity Catalog gerencia a identidade e as permissões dos objetos governados.

### O Unity Catalog fornece um namespace de governança

O Unity Catalog é a camada unificada de governança do Databricks para ativos de dados e IA. Um nome de tabela comum tem a forma de três partes `catalog.schema.table`. O catálogo e o esquema fornecem o namespace; a tabela é o objeto. Em geral, um usuário precisa de privilégios nos níveis relevantes e `USE CATALOG` e `USE SCHEMA` para resolver e usar um objeto, além de uma permissão como `SELECT` na tabela. Ter acesso à computação, por si só, não concede acesso aos dados.

As permissões podem ser concedidas a usuários, grupos ou entidades de serviço. Em geral, as equipes gerenciam o acesso por meio de grupos, para que mudanças na equipe não exijam a edição da concessão de cada objeto. O resultado efetivo também depende da atribuição ao workspace, da identidade, da propriedade do objeto e das políticas aplicáveis. Quando uma consulta falha, inspecione a entidade exata e o nome totalmente qualificado, depois rastreie os privilégios de uso do namespace e os privilégios do objeto. Não resolva um erro de acesso concedendo acesso amplo no nível do metastore ou do catálogo sem determinar qual privilégio está faltando.

### Mantenha as camadas separadas durante o diagnóstico

As camadas respondem a perguntas diferentes. O armazenamento na nuvem responde onde os bytes estão. O Delta Lake responde como as versões e transações de uma tabela são representadas. O Unity Catalog responde como um objeto governado é nomeado e quem pode operar nele. A computação responde quais recursos executam uma consulta ou transformação. A solução de problemas fica mais rápida quando cada camada é verificada de forma independente.

| Camada | Responsabilidade principal | Exemplo de pergunta para diagnóstico |
|---|---|---|
| Armazenamento de objetos na nuvem | Arquivos duráveis e arquivos de log de transações | O local de armazenamento configurado existe e continua acessível? |
| Delta Lake | Versões da tabela e leituras e gravações transacionais | O objeto é uma tabela Delta e seu histórico de transações está íntegro? |
| Unity Catalog | Nomes, propriedade, concessões e governança | Esta entidade pode usar o catálogo, o esquema e a tabela? |
| Computação | Executa SQL, notebooks ou tarefas | O warehouse ou cluster escolhido está disponível para esta carga de trabalho? |

## Como funciona na prática

O operador recebe um chamado informando que o grupo `claims_readers` precisa de acesso de leitura a `main.clinical.encounters`. Primeiro, confirme o nome totalmente qualificado da tabela consultada e a identidade usada pela sessão SQL. Em seguida, inspecione os privilégios de uso do catálogo e do esquema, além da concessão de select da tabela. Uma concessão com escopo restrito poderia ser semelhante a esta, quando o operador tem autoridade e os nomes correspondem ao workspace:

```sql
GRANT USE CATALOG ON CATALOG main TO `claims_readers`;
GRANT USE SCHEMA ON SCHEMA main.clinical TO `claims_readers`;
GRANT SELECT ON TABLE main.clinical.encounters TO `claims_readers`;
```

A ordem dessas instruções não substitui o controle de mudanças. Primeiro, o operador deve confirmar se o grupo é a entidade pretendida, se a tabela é gerenciada pelo Unity Catalog e se o acesso ao conjunto de dados sensíveis foi aprovado. A concessão deve ser registrada no chamado. Valide o resultado usando uma identidade de teste autorizada e consultando uma amostra limitada e aprovada. Uma inspeção bem-sucedida de `SHOW GRANTS` pode ajudar a confirmar a configuração, mas não demonstra que todas as consultas subsequentes são permitidas sob filtros de linha ou máscaras de coluna.

Ao investigar uma tabela, identifique separadamente o objeto do catálogo e a representação no armazenamento. Uma tabela do Unity Catalog pode ser gerenciada ou externa, o que afeta a relação entre o ciclo de vida da tabela e os arquivos subjacentes. Não edite manualmente um log de transações Delta nem exclua arquivos para corrigir um erro de permissão. As permissões são resolvidas pela camada de governança, enquanto a exclusão de arquivos pode corromper o estado da tabela ou remover dados. Se uma tabela estiver ausente, verifique o namespace e a existência do objeto antes de inspecionar os caminhos de armazenamento.

Um registro de revisão útil inclui a entidade, o nome completo do objeto, a ação solicitada, as concessões relevantes e o recurso de computação usado no teste. Evite copiar linhas de pacientes ou clientes para um chamado. Uma consulta de metadados ou um erro com dados ocultados geralmente basta para mostrar se a falha ocorre durante a resolução do nome, a autorização ou a execução. Isso fornece aos responsáveis pela plataforma e pelos dados um histórico compartilhado de evidências sem expor os registros subjacentes.

:::predict Uma listagem de armazenamento inclui arquivos de uma correção anterior. O resultado atual de SQL omite as linhas substituídas. Que evidência deve esclarecer a divergência?
Identifique a tabela registrada e o instantâneo Delta usado pela consulta. Compare os arquivos ativos dessa versão com o histórico da correção. Um diretório pode conter arquivos fora do instantâneo atual.
:::

:::warning Erros comuns
- **Confundir permissão de computação com permissão de tabela.** Um usuário pode ter permissão para iniciar um warehouse, mas não ter `SELECT` em uma tabela.
- **Presumir que o cluster é proprietário dos dados.** Clusters executam tarefas; os dados duráveis das tabelas são armazenados separadamente.
- **Tratar uma pasta de arquivos Parquet como equivalente a uma tabela Delta governada.** Verifique o formato da tabela e seu registro no catálogo.
- **Conceder acesso em um escopo mais amplo do que o necessário.** Identifique o privilégio ausente e use o menor escopo de objeto aprovado.
- **Excluir arquivos do armazenamento para corrigir um problema de acesso.** Resolva as concessões do catálogo e a identidade do objeto antes de mexer nos dados.
- **Prometer recuperação histórica ilimitada.** Verifique a retenção e os requisitos operacionais de recuperação antes de depender de versões antigas.
:::

:::exam-lens Foco no exame
- Diferencie a camada de armazenamento do lakehouse, os recursos de tabela do Delta Lake, a governança do Unity Catalog e a computação.
- Interprete um nome de tabela de três partes e identifique o catálogo, o esquema e a tabela.
- Reconheça por que tanto os privilégios de uso do namespace quanto os privilégios do objeto são importantes.
- Escolha uma camada adequada para solucionar problemas com base na falha observada.
:::

## Resumo

- O lakehouse combina armazenamento de objetos na nuvem com serviços analíticos.
- O Delta Lake adiciona um estado transacional para tabelas sobre os arquivos armazenados.
- O Unity Catalog governa nomes, propriedade e acesso a objetos de dados.
- A computação executa tarefas, mas não concede privilégios de tabela por si só.
- Diagnostique separadamente a entidade, o namespace, as concessões do objeto, o armazenamento e a computação.
- Limite as concessões e as alegações de recuperação ao que o projeto aprovado oferece.
