---
id: dbde-l-032
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-3
lang: pt-br
title: Restringir linhas e valores com filtros e máscaras
summary: Revise os controles de segurança do Unity Catalog para o objetivo de governança selecionado.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/filters-and-masks/
  title: Row filters and column masks
  checked: '2026-12-13'
  expect:
  - row filters and column masks
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/filters-and-masks/manually-apply
  title: Manually apply row filters and column masks
  checked: '2026-12-13'
  expect:
  - Each table can have only one row filter
  - The SQL UDF is what you apply as the row filter or column mask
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
Um grupo de análise de varejo compartilha uma tabela de clientes com gerentes regionais e analistas de suporte. Os gerentes devem ver as linhas da região que lhes foi atribuída, enquanto o suporte deve ver os IDs dos clientes, mas nunca os endereços de e-mail sem mascaramento. O proprietário da tabela precisa aplicar essas regras durante as consultas e decidir se controles no nível da tabela ou uma política centralizada são apropriados.
:::

## O que você precisa saber

### Filtros de linha restringem registros

Um filtro de linha do Unity Catalog é uma função definida pelo usuário (UDF) em SQL que avalia cada linha no momento da consulta. As linhas para as quais a função retorna `FALSE` são excluídas dos resultados. Um filtro pode usar valores da linha e o contexto de identidade para implementar regras como o acesso regional. O chamador ainda precisa dos privilégios básicos no objeto para ler a tabela. Um filtro de linha restringe os dados retornados; ele não concede acesso à tabela.

Para uma única tabela com uma regra exclusiva, o proprietário pode aplicar um filtro de linha diretamente. Isso associa a restrição à tabela e facilita a visualização do escopo. Os controles diretos da tabela não constituem automaticamente uma regra reutilizável em toda a organização. Se a mesma política precisar abranger muitas tabelas, as atribuições tabela por tabela criam um risco de manutenção: uma tabela recém-criada pode não ter recebido o controle.

### Máscaras de coluna transformam valores

Uma máscara de coluna é uma UDF em SQL aplicada a uma coluna no momento da consulta. Ela retorna o valor original ou um valor mascarado, e o resultado deve corresponder ao tipo da coluna ou poder ser convertido para ele. Cada coluna pode ter uma máscara no nível da tabela. A função pode usar outras colunas como entradas quando a decisão de mascaramento depender do contexto ou de atributos relacionados.

O mascaramento é diferente de remover uma coluna ou conceder acesso a uma exibição separada. A coluna continua fazendo parte do esquema da tabela, enquanto os resultados da consulta apresentam um valor controlado de acordo com a função. Teste o tipo retornado e o comportamento para usuários autorizados e restritos. Não aplique uma máscara de string de forma irrefletida a uma coluna de inteiro se os consumidores downstream precisarem realizar operações numéricas.

Filtros de linha e máscaras de coluna acrescentam restrições aos privilégios do objeto. Uma consulta pode falhar porque a entidade não tem `SELECT`, mesmo que exista uma função de filtro. Da mesma forma, uma concessão de acesso à tabela bem-sucedida não significa que o usuário verá todas as linhas ou os valores originais das colunas. Diagnostique as duas camadas separadamente: primeiro o acesso básico, depois o comportamento da política no momento da consulta.

### Escolha o escopo deliberadamente

Os controles no nível da tabela são adequados para um pequeno número de tabelas estáveis com lógica específica para cada uma. O proprietário da tabela ou uma entidade com `MANAGE` pode aplicá-los. As políticas ABAC foram projetadas para controles reutilizáveis em catálogos, esquemas ou tabelas correspondentes por meio de tags governadas. Essa abordagem centralizada é útil quando os administradores de dados classificam colunas e os autores de políticas mantêm regras comuns. Uma exibição dinâmica é outra opção quando a equipe precisa remodelar ou combinar dados em uma interface curada, especialmente se os consumidores não devem receber acesso direto às tabelas de origem.

Nem todos os caminhos de consulta oferecem suporte a todos os controles granulares. A Databricks documenta limitações para operações de tabela e runtimes. Em particular, não presuma que o acesso a arquivos baseado em caminho ou as APIs do Delta Lake aplicam as mesmas políticas no nível da tabela que o acesso governado por consultas. Confirme o caminho de acesso com suporte documentado para a carga de trabalho. Um controle que funciona apenas por meio da execução de consultas compatível não pode proteger uma cópia exportada por uma rota não governada.

Uma UDF usada por um filtro ou máscara faz parte do limite de segurança. Restrinja quem pode alterá-la, revise sua lógica e teste-a com identidades representativas. Valide as conversões de tipo e o comportamento de valores nulos. Se uma função depender da associação a grupos, verifique a função de identidade e a origem dos grupos com suporte no ambiente de destino. Prefira um resultado claro que negue o acesso por padrão quando os dados de identidade estiverem ausentes, em vez de retornar linhas sem restrições.

### Tabela de comparação

| Mecanismo | Escopo | Mais adequado para | Verificação operacional |
|---|---|---|---|
| Filtro de linha da tabela | Uma tabela | Regra de linha distinta para uma tabela estável | Testar as linhas permitidas e excluídas |
| Máscara de coluna da tabela | Uma coluna de uma tabela | Redação de valores específica da tabela | Confirmar o tipo de retorno e a saída autorizada |
| Política ABAC de linha ou máscara | Objetos correspondentes a tags em um escopo | Reutilização em um ambiente em expansão | Governar a atribuição de tags e inspecionar as correspondências de políticas |
| Exibição dinâmica | Uma exibição sobre uma ou mais fontes | Compartilhamento curado ou remodelado | Garantir que os consumidores não tenham acesso indesejado às tabelas de base |

## Como funciona na prática

O proprietário começa com uma tabela de teste de escopo restrito em um esquema de desenvolvimento. Em um exemplo regional simples, os membros de `regional-admins` podem ver todas as linhas, enquanto outros analistas autorizados veem apenas as linhas marcadas como `US`. Essa regra usa uma função de grupo da conta documentada e tem sintaxe válida de UDF em SQL. Um mapeamento de produção pode usar uma tabela de controle de acesso revisada quando cada usuário tiver uma região atribuída diferente.

```sql
CREATE FUNCTION governance.region_filter(region STRING)
RETURN IF(IS_ACCOUNT_GROUP_MEMBER('regional-admins'), true, region = 'US');

CREATE FUNCTION governance.mask_email(value STRING)
RETURN IF(IS_ACCOUNT_GROUP_MEMBER('support'), 'REDACTED', value);
```

Os nomes de grupos são exemplos e devem corresponder aos grupos da conta configurados para o workspace. Teste o comportamento da associação com as identidades pretendidas antes da implantação. Para um mapeamento de região por usuário, siga o padrão documentado pelo fabricante para tabelas de mapeamento e proteja essa tabela como uma lista de controle de acesso.

Para controles no nível da tabela, o proprietário associa as funções aprovadas ao objeto. Um formato típico é:

```sql
ALTER TABLE retail.gold.customer_orders
SET ROW FILTER governance.region_filter ON (sales_region);

ALTER TABLE retail.gold.customer_orders
ALTER COLUMN email SET MASK governance.mask_email;
```

Antes de aplicar essas instruções em produção, compare a assinatura da função com os tipos das colunas de destino e verifique se a entidade que está executando a ação é proprietária da tabela ou tem `MANAGE`. Crie e teste primeiro a UDF. Faça consultas como um gerente regional autorizado, um gerente de outra região e um analista de suporte. Verifique uma linha de cada região e inclua valores nulos ou malformados, se a origem permitir. Confirme que apenas a coluna de e-mail pretendida é alterada e que os campos não relacionados permanecem estáveis.

Registre os resultados esperados no chamado de alteração sem copiar dados de clientes. Em seguida, execute um teste negativo para confirmar que a função de suporte não consegue recuperar o e-mail sem mascaramento usando outra forma de consulta compatível. Verifique se o consumidor tem acesso direto aos arquivos subjacentes ou a uma tabela alternativa. Se o controle precisar abranger dezenas de tabelas, pare de ampliar as atribuições diretas e crie uma política ABAC governada por tags.

Durante um incidente, identifique se o sintoma é uma falha de autorização, um filtro que retorna menos linhas ou uma máscara que altera um valor. Inspecione as concessões e as definições dos filtros e máscaras associados. Para ABAC, inspecione as políticas efetivas e as atribuições de tags. Um relato de “dados ausentes” pode ser o resultado esperado da segurança em nível de linha; não remova um filtro até que o proprietário dos dados confirme que o escopo do usuário deve mudar.

:::predict Um analista tem `SELECT` em `retail.gold.customer_orders`, mas vê apenas linhas `US` e valores de e-mail `REDACTED`. O filtro de linhas retorna falso para outras regiões, e a máscara de coluna se aplica a usuários de suporte. Isso comprova falha na concessão da tabela?
Não. A concessão permite a consulta, enquanto o filtro de linhas e a máscara restringem os resultados durante a consulta. Confirme a identidade e a associação do analista a grupos, inspecione as funções vinculadas e seus tipos e compare linhas e valores esperados com a política aprovada. Não remova os controles sem aprovação do responsável pelos dados.
:::

:::warning Erros comuns
- **Presumir que filtros concedem acesso de leitura.** Conceda os privilégios básicos `USE` e `SELECT` separadamente.
- **Aplicar repetidamente o mesmo controle no nível da tabela sem um processo de cobertura.** Escolha ABAC quando tags e regras compartilhadas forem o modelo adequado.
- **Ignorar os tipos das funções.** Verifique os tipos dos parâmetros e o tipo de retorno da máscara em relação ao esquema de destino.
- **Testar apenas como proprietário da tabela.** Os resultados do proprietário podem não representar a experiência do usuário restrito.
- **Tratar colunas ocultas como dados protegidos.** Verifique todos os caminhos de consulta compatíveis e restrinja o acesso direto aos arquivos.
- **Interpretar menos linhas como um defeito no pipeline.** Primeiro verifique o filtro efetivo e o contexto de identidade do usuário.
:::

:::exam-lens Foco no exame
- Explique como um filtro de linha exclui linhas e como uma máscara transforma valores.
- Reconheça que ambos os mecanismos acrescentam restrições às concessões de acesso ao objeto.
- Escolha controles no nível da tabela para objetos específicos e ABAC para regras reutilizáveis orientadas por tags.
- Identifique o requisito de proprietário ou `MANAGE` para alterações no nível da tabela.
- Valide argumentos de UDF, tipos de saída, comportamento de identidade e caminhos de acesso compatíveis.
:::

## Resumo

- Filtros de linha avaliam registros no momento da consulta e removem as linhas que não atendem ao predicado.
- Máscaras de coluna retornam valores controlados e preservam a coluna nos resultados da consulta.
- Nenhum dos mecanismos concede o privilégio básico necessário para consultar o objeto protegível.
- Controles no nível da tabela são adequados para lógica por tabela; ABAC é adequado para correspondências de tags gerenciadas centralmente.
- Teste com várias identidades e proteja todas as rotas até os dados subjacentes.
