---
id: dbde-l-022
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-2
lang: pt-br
title: Configure variáveis de bundle e substituições de destino com segurança
summary: Configure variáveis de bundle e substituições de destino com segurança.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/variables
  title: Substitutions and variables in Declarative Automation Bundles
  checked: '2026-12-13'
  expect:
  - --var
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/settings
  title: Declarative Automation Bundles configuration
  checked: '2026-12-13'
  expect:
  - targets
  - target deployment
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
Uma empresa regional de supermercados mantém um Lakeflow Job que carrega dados diários de vendas em um catálogo governado. A mesma definição deve ser executada em um workspace de desenvolvimento, um workspace de qualidade e em produção, cada um com um catálogo e um warehouse diferentes. Uma revisão de versão descobriu que um desenvolvedor havia inserido diretamente o catálogo de produção em uma tarefa. A equipe da plataforma de dados precisa de valores específicos por ambiente com um caminho de resolução previsível e uma forma segura de inspecionar a configuração efetiva antes da implantação.
:::

## O que você precisa saber

### Mantenha a definição compartilhada portátil

Declarative Automation Bundles usam uma configuração YAML, normalmente `databricks.yml`, para descrever recursos e destinos de implantação. Um destino representa um contexto de implantação, incluindo configurações do workspace e detalhes específicos dos recursos do destino. Coloque a estrutura estável dos recursos na configuração compartilhada. Coloque os valores que variam legitimamente por ambiente nas configurações de destino ou em variáveis. Essa separação permite usar uma única definição de job revisada em vários workspaces sem copiar configurações inteiras e deixá-las divergir.

Uma variável personalizada é declarada no mapeamento de nível superior `variables` e referenciada com `${var.name}`. Uma variável pode ter uma descrição e um valor padrão. Defina um valor padrão útil para ambientes que não sejam de produção somente quando for seguro para um operador que se esqueça de selecionar um destino. Se um valor precisar sempre ser fornecido, omita o valor padrão para que a validação ou a implantação revele a entrada ausente. Nunca use um catálogo de produção como alternativa automática para um destino não especificado.

As variáveis de bundle são resolvidas no momento da implantação. Elas são apropriadas para diferenças como o nome de um catálogo, o ID de um warehouse existente ou um caminho específico do ambiente. Elas não se tornam automaticamente substituições por execução. Se um pipeline precisar usar uma data comercial diferente em cada execução, modele isso como um parâmetro do job em vez de incorporá-la como variável de implantação. Essa distinção evita uma surpresa operacional comum: alterar uma variável de bundle em tempo de execução não reescreve a configuração do recurso já implantado.

### Entenda a ordem de resolução

O Databricks CLI resolve uma variável a partir da primeira fonte em que a encontra. Os valores de `--var` da linha de comando têm a precedência mais alta, seguidos pelas variáveis de ambiente prefixadas com `BUNDLE_VAR_`, por um arquivo `variable-overrides.json` específico do destino, pelos mapeamentos de variáveis do destino e, por fim, pelo valor padrão de nível superior. Portanto, um sistema de versão pode mascarar acidentalmente o valor registrado em `databricks.yml` se uma variável de ambiente antiga permanecer no ambiente do executor.

Trate a precedência como parte do projeto de versão. Para cada variável, registre quem é responsável por ela. Um pipeline não deve combinar silenciosamente uma variável antiga do executor, um arquivo de substituições local e um mapeamento de destino sem que ninguém saiba qual deles prevalece. Prefira um mecanismo deliberado para a configuração rotineira do ambiente. Use valores de linha de comando para substituições explícitas e de curta duração, não como substituto não documentado da configuração de destino versionada.

O caminho do arquivo de substituições é `.databricks/bundle/<target>/variable-overrides.json`. Ele pode conter valores sem alterar os arquivos principais do bundle, o que é útil para a configuração local, mas também significa que pode não estar rastreado ou ser específico de uma máquina. Não dependa do arquivo privado de um operador para um valor necessário à CI. Mantenha os segredos em um mecanismo aprovado e use variáveis sensíveis de bundle somente para campos sensíveis compatíveis. Não registre credenciais como valores comuns de variáveis.

### Use substituições para o contexto de implantação

Alguns valores não precisam de variáveis personalizadas. As substituições do bundle expõem contexto como `${bundle.name}`, `${bundle.target}`, `${workspace.host}` e `${workspace.current_user.userName}`. Um caminho raiz do workspace pode incluir o nome do bundle e o destino para que as implantações tenham locais distintos. Isso reduz a sobreposição acidental entre uma implantação de desenvolvimento e uma implantação de produção do mesmo bundle.

Substituições e variáveis resolvem problemas relacionados, mas diferentes. Uma substituição obtém o contexto conhecido da implantação ou um campo de recurso. Uma variável personalizada fornece uma entrada escolhida para a implantação. Use o próprio nome do destino quando ele for o identificador significativo do ambiente. Não crie uma variável personalizada que duplique uma substituição integrada sem um motivo claro, pois dois valores que parecem significar a mesma coisa podem divergir.

## Como funciona na prática

Uma equipe de dados define um job comum e escolhe os valores do catálogo e do warehouse por destino. O fragmento a seguir é intencionalmente limitado à estrutura da configuração. Os hosts e IDs dos workspaces devem corresponder aos workspaces reais aprovados pela equipe.

```yaml
bundle:
  name: sales_ingestion

variables:
  destination_catalog:
    description: Catalog receiving this environment's sales tables
    default: sales_dev
  warehouse_id:
    description: Existing SQL warehouse for this deployment

targets:
  dev:
    default: true
    variables:
      destination_catalog: sales_dev
      warehouse_id: 1111111111111111
  prod:
    variables:
      destination_catalog: sales
      warehouse_id: 2222222222222222
```

Um recurso de job pode então referenciar `${var.destination_catalog}` em vez de nomear diretamente um catálogo de produção. Primeiro, a equipe valida o destino pretendido e verifica o destino e a identidade do workspace informados. Ela pode fornecer um valor ausente pelo mapeamento do destino ou explicitamente em um comando. Por exemplo, `databricks bundle validate -t prod` seleciona o destino de produção, enquanto `databricks bundle validate -t prod --var="warehouse_id=2222222222222222"` fornece um valor para um único comando. Se ambos estiverem presentes, prevalece o valor da linha de comando.

O operador deve testar o caminho exato de resolução usado pela implantação. Se a CI depender de `BUNDLE_VAR_destination_catalog`, a mesma variável deve ser definida na etapa de implantação, e o executor não deve herdar um valor desatualizado de um job anterior. Se um arquivo de substituições local for usado, verifique se ele faz parte do repositório e decida se essa é a fonte de verdade pretendida pela equipe. Uma validação bem-sucedida em um ambiente não diz nada sobre outro destino que não foi selecionado.

Antes de promover a alteração, revise o mapeamento do destino e confirme que o recurso usa a variável na propriedade pretendida. Uma variável declarada, mas nunca referenciada, não tem efeito operacional. Uma referência com o nome digitado incorretamente pode falhar na validação. Uma variável que define o catálogo errado pode passar pelas verificações de sintaxe e ainda direcionar gravações para o local governado incorreto. A validação da configuração é uma verificação estrutural útil, mas não substitui a conferência da identidade, do acesso e da semântica do destino.

| Mecanismo de configuração | Melhor uso | Ponto de atenção na revisão |
|---|---|---|
| Valor padrão de nível superior | Alternativa segura comum ou local | Não deve apontar acidentalmente para produção |
| Mapeamento de variáveis do destino | Valores versionados de desenvolvimento, teste ou produção | Verifique a seleção do destino e as referências dos recursos |
| Opção `--var` | Substituição explícita e de curta duração | A precedência mais alta pode mascarar valores registrados |
| Variável de ambiente `BUNDLE_VAR_` | Entrada de implantação fornecida pela CI | Inspecione o ambiente do executor e o tratamento de segredos |
| JSON de substituição do destino | Arquivo de substituições local ou no escopo do destino | Pode estar ausente do controle de versão e da CI |
| Substituição do bundle | Contexto como destino do bundle ou host do workspace | Evite duplicar o contexto como entrada personalizada |

:::predict O mapeamento de lançamento define `destination_catalog` como `sales`, mas o executor ainda exporta `BUNDLE_VAR_destination_catalog=sales_dev`; `databricks bundle validate -t prod` resolve para `sales_dev`. Qual origem prevalece e o que deve ser corrigido antes da implantação?
A variável de ambiente tem precedência sobre o mapeamento do destino. Remova ou atualize deliberadamente o valor desatualizado do executor, valide `prod` novamente e confirme o catálogo e o workspace efetivos. Não implante enquanto o destino resolvido divergir do destino de produção aprovado.
:::

:::warning Armadilhas comuns
- **Tratar uma variável de bundle como parâmetro de execução do job.** As variáveis são resolvidas durante a implantação. Use um parâmetro do job para valores que mudam a cada execução.
- **Presumir que o mapeamento do destino sempre prevalece.** Os valores da linha de comando e do ambiente têm precedência mais alta. Inspecione todo o ambiente de execução.
- **Usar produção como valor padrão.** Escolha um valor padrão seguro ou exija um valor explícito para que um destino omitido não grave em produção sem ser percebido.
- **Depender de um arquivo de substituições não rastreado na CI.** Coloque os valores de ambiente necessários em uma fonte de configuração controlada e reproduzível.
- **Presumir que a validação comprova que o destino está correto.** Confirme separadamente o destino selecionado, a identidade do workspace, o catálogo e as permissões.
- **Armazenar credenciais em variáveis comuns.** Use o tratamento de segredos compatível com a plataforma e restrinja quem pode acessar as credenciais de implantação.
:::

:::exam-lens Foco no exame
- Selecione variáveis de bundle para valores que diferem por ambiente de implantação.
- Reconheça que as variáveis são resolvidas durante a implantação, enquanto os parâmetros do job podem variar em tempo de execução.
- Aplique a ordem de precedência quando várias fontes definirem a mesma variável.
- Diferencie variáveis personalizadas de substituições integradas, como `${bundle.target}`.
- Diagnostique por que uma implantação de CI resolve um valor diferente do mapeamento de destino registrado.
:::

## Resumo

- Mantenha a estrutura compartilhada dos recursos no bundle e os valores específicos do ambiente na configuração de destino.
- O CLI verifica valores da linha de comando, variáveis de ambiente, JSON de substituição do destino, mapeamentos do destino e valores padrão, nessa ordem.
- Variáveis de bundle são entradas de implantação, não parâmetros automáticos de job por execução.
- Valide o destino selecionado e os valores efetivos antes da implantação.
- Mantenha os segredos fora do YAML comum e confirme de forma independente o workspace e o destino.
