---
id: ghactions-l-014
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-2
lang: pt-br
title: Expandir âncoras e aliases YAML em fluxos de trabalho
summary: Siga as âncoras e os aliases YAML documentados nos fluxos de trabalho do GitHub Actions e revise seus efeitos em todos os trabalhos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - YAML anchors and aliases
  - repeats that content in another location
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow syntax
  - jobs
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
Uma equipe de plataforma herda um fluxo de trabalho que define um mapa de ambiente em um trabalho e faz referência a ele em outros dois trabalhos. Durante a análise de um incidente, um trabalho parece usar uma URL de produção, embora o valor esteja definido perto de um trabalho de teste. O revisor precisa seguir o alias YAML e confirmar o valor efetivo antes de decidir qual configuração o fluxo de trabalho apresenta a esse trabalho.
:::

## O que você precisa saber

### Âncoras e aliases reutilizam nós YAML

Uma âncora é introduzida com `&name` em um nó YAML. Um alias usa `*name` para fazer referência a esse nó. O GitHub documenta âncoras e aliases como uma forma de reduzir configurações repetidas em fluxos de trabalho. Por exemplo, um mapeamento de ambiente pode ser ancorado em um trabalho e reutilizado como o valor de `env` em outro trabalho. Os exemplos documentados de fluxo de trabalho do GitHub também mostram o mapeamento de um trabalho inteiro ancorado em um trabalho e reutilizado por outro.

Um alias faz referência ao mesmo valor YAML na estrutura do documento. Ele não é uma string literal como `"*shared"` e não chama outro fluxo de trabalho. Ao revisar um alias, localize a âncora correspondente e leia o valor completo que ela nomeia. Para um mapeamento, considere cada chave e valor desse mapeamento. Para um escalar, como um rótulo de executor, siga o alias até o texto escalar. O GitHub Actions oferece suporte ao uso documentado de âncoras e aliases em arquivos de fluxo de trabalho, mas você deve usar as formas descritas no GitHub Docs e também validar os campos específicos do fluxo de trabalho.

As âncoras são úteis quando valores repetidos devem permanecer idênticos. Se dois trabalhos precisam das mesmas variáveis de ambiente ou da mesma configuração de trabalho, um alias pode facilitar a manutenção da definição compartilhada. Quando os trabalhos precisam de valores diferentes, definições explícitas separadas podem ser mais claras do que tentar fazer um nó compartilhado servir a vários propósitos. Os revisores devem conseguir identificar a origem de um valor compartilhado sem depender de uma ferramenta separada de processamento YAML.

### Diferencie a sintaxe do fluxo de trabalho dos recursos gerais do YAML

YAML é um formato geral de serialização de dados, e as ferramentas podem implementar recursos adicionais de YAML ou convenções específicas de cada aplicação. O fato de um analisador YAML de uso geral aceitar um documento não comprova que o GitHub Actions aceite todas as construções desse documento como sintaxe de fluxo de trabalho. Em particular, não dependa da chave de mesclagem YAML `<<` para compor mapeamentos de trabalhos em um fluxo de trabalho do GitHub Actions. A documentação do GitHub sobre reutilização em fluxos de trabalho documenta âncoras e aliases, com exemplos de alias para um mapa de ambiente ou um trabalho inteiro. Ela não documenta a composição por chave de mesclagem como um padrão de fluxo de trabalho com suporte.

Esse limite é importante em revisões e exemplos de treinamento. Um fluxo de trabalho contendo `<<: *defaults` pode ser aceito por uma ferramenta YAML genérica, mas isso não é evidência suficiente de que o processador de fluxos de trabalho do GitHub Actions ofereça suporte à construção. Prefira os padrões de alias documentados. Se uma equipe precisar que uma configuração de trabalho varie, defina um mapeamento de trabalho distinto ou use um recurso documentado do fluxo de trabalho que atenda ao requisito. Se um repositório depender de sintaxe que o GitHub não documenta para fluxos de trabalho, substitua-a por campos explícitos ou por uma forma de alias documentada antes de considerar o fluxo de trabalho portátil.

Não confunda âncoras YAML com fluxos de trabalho reutilizáveis ou ações compostas. Uma âncora e um alias reutilizam um nó dentro de um único documento de fluxo de trabalho. Um fluxo de trabalho reutilizável é um arquivo de fluxo de trabalho separado, chamado por um trabalho com `uses`; ele tem regras de entrada, segredo, permissão e acesso. Uma ação composta reúne etapas em uma ação que uma etapa do trabalho invoca. Esses são limites de reutilização diferentes, com detalhes de execução e contratos de configuração distintos.

### Resolva valores no contexto do fluxo de trabalho

A resolução do alias YAML informa qual valor está presente na estrutura analisada. Por si só, ela não informa o valor final de cada expressão do GitHub dentro dessa estrutura. Expressões como `${{ secrets.DATABASE_URL }}` são avaliadas pelo GitHub no contexto em que o fluxo de trabalho ou o trabalho é executado. Revise permissões, contextos, segredos e proteção de ambiente separadamente da mecânica do alias.

Quando um trabalho recebe um mapeamento de ambiente com alias, inspecione as variáveis que ele recebe e determine se seus valores são literais ou expressões. Verifique qual contexto está disponível onde uma expressão aparece. Não copie valores secretos para um fluxo de trabalho versionado para fazer um exemplo parecer completo. Use uma referência a segredo quando apropriado e confirme que o trabalho tem as permissões de token e o acesso ao ambiente necessários. Um alias pode reduzir a duplicação do texto-fonte, mas não concede permissões nem disponibiliza a um trabalho um segredo ao qual ele não teria acesso de outra forma.

## Como funciona na prática

O exemplo segue o padrão documentado pelo GitHub para âncoras de ambiente. O segundo trabalho reutiliza o mapeamento ancorado conforme foi escrito. Ambos os trabalhos recebem as mesmas duas entradas de ambiente, sujeitas à avaliação normal de expressões do GitHub e às permissões de cada trabalho.

```yaml
name: Verify
on: [pull_request]
jobs:
  unit:
    runs-on: ubuntu-latest
    env: &test_env
      API_BASE: https://staging.example.invalid
      LOG_LEVEL: info
    steps:
      - run: ./test-unit.sh

  integration:
    runs-on: ubuntu-latest
    env: *test_env
    steps:
      - run: ./test-integration.sh
```

Para revisar `integration`, encontre a definição de `&test_env` e reproduza mentalmente o mapeamento ou anote-o durante a revisão. Seu `API_BASE` é a URL de homologação e seu `LOG_LEVEL` é `info`. O alias se aplica ao mapeamento inteiro. Ele não seleciona apenas a primeira entrada, não aguarda a chamada de um fluxo de trabalho reutilizável e não passa o texto do alias como valor de variável. Se a equipe precisar mais tarde de uma base de API diferente para integração, defina o valor necessário explicitamente usando a sintaxe de fluxo de trabalho compatível com o GitHub, em vez de presumir que um recurso geral de mesclagem YAML possa modificar o mapa com alias.

O GitHub também documenta a reutilização de um trabalho inteiro com uma âncora e um alias. Nesse caso, o revisor deve inspecionar todos os campos incluídos nesse nó de trabalho, incluindo `runs-on`, `timeout-minutes`, `env` e `steps`. Reutilizar um trabalho inteiro significa que ambas as definições de trabalho começam com a mesma configuração. Isso não combina o trabalho com um segundo mapeamento por meio de uma chave de mesclagem. Mantenha identificadores de trabalho distintos e considere se executar as mesmas etapas duas vezes é realmente o comportamento desejado.

Um registro prático de revisão pode listar a âncora de origem, cada local de alias e o valor recebido por cada trabalho. Por exemplo:

| Trabalho | Valor compartilhado | Revisão pertinente |
|---|---|---|
| `unit` | `API_BASE` é a URL de homologação | Confirme se o endpoint de teste é o pretendido |
| `integration` | Os mesmos `API_BASE` e `LOG_LEVEL` por meio de `*test_env` | Confirme se ambas as variáveis são adequadas para o trabalho de integração |

Quando uma âncora muda em uma solicitação de pull, pesquise o arquivo completo do fluxo de trabalho pelo nome da âncora e por cada alias. Inspecione a revisão do fluxo de trabalho no commit em análise, em vez de outra cópia da ramificação padrão. Em seguida, execute a validação de fluxo de trabalho do repositório e inspecione a execução resultante quando a alteração for exercitada. A análise sintática ajuda a detectar erros de sintaxe, enquanto a revisão dos valores efetivos estabelece o escopo e a intenção da alteração.

:::predict Evidência: um workflow usa uma âncora YAML para reutilizar um fragmento de job. O editor analisa o documento, mas uma pessoa revisora vê que o alias expandido coloca uma chave em um local inesperado do job. O que uma análise bem-sucedida comprova e o que deve ser verificado em seguida?
Resposta: uma análise bem-sucedida comprova sintaxe YAML válida, não a estrutura ou o comportamento corretos de um workflow do GitHub. Inspecione o mapeamento expandido em relação ao esquema do workflow e confirme a configuração resultante do job na validação do GitHub.
:::

:::warning Armadilhas comuns
- Tratar um alias como uma string literal. Siga `*name` até a `&name` correspondente e expanda o valor YAML referenciado.
- Presumir que um analisador YAML genérico comprova que o GitHub Actions oferece suporte a uma construção de fluxo de trabalho. Use os padrões documentados de âncoras e aliases e valide a sintaxe específica do GitHub.
- Usar `<<` como mecanismo de mesclagem de fluxo de trabalho. Não dependa do comportamento da chave de mesclagem para configurar fluxos de trabalho do GitHub Actions.
- Revisar apenas o trabalho em que uma âncora está definida. Pesquise todos os aliases, pois uma alteração compartilhada pode afetar vários trabalhos.
- Confundir âncoras com fluxos de trabalho reutilizáveis ou ações compostas. Identifique se a reutilização permanece em um único documento YAML, chama outro arquivo de fluxo de trabalho ou invoca uma ação.
- Presumir que um alias concede segredos ou permissões. Resolva o valor YAML e, em seguida, revise o contexto da expressão, as permissões do token e o acesso ao ambiente.
:::

:::exam-lens Foco no exame
- Identifique a definição da âncora e determine a qual nó um alias faz referência.
- Expanda os aliases documentados de mapas de ambiente e de trabalhos inteiros para descrever os valores reutilizados.
- Siga todos os aliases ao revisar uma alteração em uma âncora compartilhada.
- Diferencie os padrões de âncoras e aliases compatíveis com o GitHub Actions dos recursos genéricos de YAML que não são documentados como sintaxe de fluxo de trabalho.
- Diferencie a reutilização de nós YAML dos fluxos de trabalho reutilizáveis e das ações compostas.
:::

## Resumo

- `&name` define uma âncora, e `*name` cria um alias para o nó YAML ancorado.
- O GitHub documenta a reutilização por alias para mapeamentos de ambiente e configurações de trabalhos inteiros.
- O fato de um analisador YAML genérico aceitar uma construção não comprova que o GitHub Actions ofereça suporte a ela como sintaxe de fluxo de trabalho.
- Não dependa da chave de mesclagem YAML `<<` em fluxos de trabalho do GitHub Actions.
- Revise cada alias e, em seguida, valide os campos, as expressões, as permissões e o acesso a segredos efetivos no GitHub.
