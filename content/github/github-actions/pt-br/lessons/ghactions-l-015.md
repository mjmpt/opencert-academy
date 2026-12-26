---
id: ghactions-l-015
exam: github-actions
objective_ids:
- gha-consume-3
lang: pt-br
title: Leia expansões de jobs de matriz e compare variantes
summary: Associe cada job de matriz aos valores de suas variáveis, reconheça exclusões e adições e use novas execuções para isolar uma variante
  com falha.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - A job will run for each possible combination
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs
  title: Re-running workflows and jobs
  checked: '2026-12-13'
  expect:
  - Re-runs use the privileges of the actor who initially triggered the workflow
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Cenário
Uma equipe de software oferece suporte à sua ferramenta de linha de comando no Ubuntu e no Windows, em três versões de runtime. Um workflow mostra seis jobs, e um job do Windows falhou enquanto os outros cinco foram aprovados. O gerente de lançamento precisa identificar a combinação exata de runtime e sistema operacional e, em seguida, executar novamente apenas o job afetado após uma correção específica do runner.
:::

## O que você precisa saber

### Uma matriz expande uma definição de job

O arquivo de workflow contém um único job com um mapa `strategy.matrix`. O GitHub Actions cria uma execução de job para cada combinação de valores entre as variáveis da matriz. Se `os` tiver dois valores e `runtime` tiver três, a matriz inicial terá seis combinações. A página da execução as exibe como jobs separados, muitas vezes com rótulos derivados dos valores da matriz.

Leia a definição do job antes de tirar conclusões com base na lista de execuções. `runs-on: ${{ matrix.os }}` seleciona um runner para cada expansão. Uma etapa pode usar `${{ matrix.runtime }}` para selecionar uma versão da ferramenta. Os nomes dos jobs também podem incluir expressões da matriz, o que torna o valor visível no resumo da execução. Sem um nome personalizado, inspecione os detalhes e os logs do job para determinar a variante.

A ordem dos valores na matriz ajuda a explicar a ordem da expansão inicial, mas não use a ordem visual para identificar uma variante. Compare os valores exibidos com a configuração da matriz. Uma nova execução continua usando a configuração e os dados do evento daquela execução do workflow. Se um commit mais recente alterou a matriz, a execução antiga ainda representa sua própria versão do workflow.

### Conte e identifique as combinações

Para duas variáveis independentes, multiplique a quantidade de valores de cada uma. Uma matriz com sistemas operacionais `[ubuntu-latest, windows-latest]` e runtimes `[20, 22, 24]` tem seis combinações básicas. Com três eixos independentes de dois valores cada, há oito combinações antes de exclusões ou adições.

Esse cálculo oferece uma verificação útil em relação ao grafo do workflow. Um número menor pode ser explicado por `exclude`; um número maior pode ser explicado por entradas `include` que adicionam novas configurações. Se uma matriz for gerada a partir da saída de um job anterior, inspecione esse job produtor e sua saída. O workflow literal talvez não contenha a lista final de valores.

### Entenda include e exclude

Uma entrada `exclude` remove da matriz original as combinações correspondentes. Ela pode especificar alguns ou todos os valores dos eixos. Uma exclusão que lista `os: windows-latest` e `runtime: 20` remove esse par para todos os demais valores de eixos, a menos que outra condição restrinja a correspondência. Compare os campos excluídos com os eixos originais antes de presumir que um sistema operacional inteiro foi removido.

`include` pode adicionar campos a combinações existentes quando esses campos não sobrescrevem os valores dos eixos originais. Também pode adicionar uma nova combinação quando ela não puder ser mesclada a nenhuma combinação original sem substituir um valor original. Portanto, o conjunto final nem sempre é um produto cartesiano simples. Examine cada entrada include em relação às combinações originais e às inclusões anteriores.

Use a página da execução em Actions para associar nomes e status aos valores da matriz. Abra um job e inspecione suas etapas e seus logs. Um job pode falhar por causa do sistema operacional, de uma versão do runtime, de um defeito de teste compartilhado entre variantes ou de uma dependência externa. Textos de falha semelhantes em várias variantes apontam para código ou configuração compartilhados. Uma falha isolada sugere uma causa específica da variante, mas os logs é que determinam isso.

### Execute novamente no escopo adequado

O GitHub oferece controles para executar novamente um workflow e para executar novamente jobs com falha. Executar novamente um job com falha é útil quando apenas uma expansão da matriz precisa de outra tentativa. A nova execução usa o contexto original, incluindo o commit, o evento e a configuração do workflow. Ela não testa silenciosamente o conteúdo mais recente do branch. Para validar uma correção confirmada depois, crie uma nova execução do workflow a partir desse commit.

Executar novamente um job pode repetir seus efeitos colaterais. Antes de escolher essa opção, considere se o job implanta, publica um pacote, altera um sistema externo ou consome um recurso de uso único. Em geral, é seguro executar novamente um job de testes que falhou. Um job de implantação pode exigir que um operador verifique se a tentativa anterior foi parcialmente bem-sucedida antes de tentar outra vez.

| Evidência da execução | Interpretação provável | Próxima ação |
|---|---|---|
| Uma combinação de sistema operacional e runtime falha | Comportamento específico da variante ou diferença do runner | Abra a etapa com falha desse job e compare os detalhes do ambiente |
| Todas as combinações falham na mesma etapa | Problema compartilhado do workflow, da dependência ou do código | Inspecione a etapa comum e as alterações compartilhadas recentes |
| Menos jobs do que o produto dos eixos | Exclusões ou valores gerados dinamicamente | Leia `exclude` e o job que produz a matriz |
| Mais jobs do que o esperado | Combinações `include` adicionais | Associe as entradas include aos eixos originais |
| A correção existe apenas em um commit posterior | A execução existente ainda testa o conteúdo antigo | Inicie uma nova execução para o commit da correção |

## Como funciona na prática

Suponha que um repositório teste Node.js 20, 22 e 24 no Ubuntu e no Windows. O workflow define:

```yaml
jobs:
  test:
    name: Test ${{ matrix.node }} on ${{ matrix.os }}
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, windows-latest]
        node: [20, 22, 24]
        exclude:
          - os: windows-latest
            node: 20
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.node }}
      - run: npm test
```

Das seis combinações básicas, `windows-latest` com Node.js 20 são removidas, restando cinco jobs. O nome personalizado fornece os valores dos dois eixos na lista de execuções. Se o job do Windows com Node.js 24 falhar, selecione esse job pelo nome e inspecione a primeira etapa com falha. Verifique se a configuração foi concluída e se a saída dos testes identifica um caminho específico da plataforma ou uma suposição sobre comandos.

Depois de corrigir um comando de teste em um commit, execute novamente o workflow a partir desse commit para validar a correção. Executar novamente um job com falha na execução anterior apenas repete o commit antigo. Se a falha foi causada por um problema transitório do runner ou da dependência e nenhum código foi alterado, pode ser adequado executar novamente apenas o job com falha. Se a mesma asserção determinística falhar de novo, preserve os logs e corrija o teste ou a implementação subjacente.

Antes de executar novamente um job com efeitos colaterais, inspecione suas etapas. Um job de build que envia um artefato se comporta de modo diferente de um job de implantação que atualiza a produção. Confirme se uma tentativa anterior chegou à etapa que produz efeitos colaterais. O nome do job da matriz ajuda a identificar o alvo, mas as permissões e etapas do job determinam o impacto operacional.

Use o resumo da execução para comparar os jobs correspondentes. Se Ubuntu e Windows falharem em `npm test` com Node.js 24 e apresentarem a mesma asserção, investigue o código compartilhado. Se apenas o Windows falhar antes do início dos testes, inspecione a configuração do runner, o tratamento de caminhos, o comportamento do shell ou uma dependência específica da plataforma. Evite concluir que um eixo da matriz é responsável apenas porque uma variante falhou. A etapa com falha e as evidências dos logs devem sustentar esse diagnóstico.

### Diagnóstico guiado: identificar a variante da matriz com falha

Na matriz de exemplo, os cinco jobs exibidos resultam de seis combinações-base menos o par excluído Windows e Node.js 20. Uma falha em Windows com Node.js 24 não significa que todos os jobs de Windows estejam quebrados, e a ordem na tela não identifica uma variante com segurança. Associe o nome do job aos dois valores dos eixos e inspecione a primeira etapa com falha. Se setup-node foi concluído e npm test informa uma asserção de caminho, a saída do teste é mais relevante do que o rótulo do runner.

Agora compare o job com falha com seus equivalentes. Se Ubuntu e Windows com Node.js 24 falharem na mesma asserção, investigue o código compartilhado ou as suposições do teste. Se só Windows falhar e a configuração ou o tratamento de caminhos falhar antes do início dos testes, inspecione o comportamento de comandos específico da plataforma. Diferencie diagnóstico de validação: reexecutar o job com falha sem alteração de código repete a configuração e o commit originais do workflow. Para testar uma correção enviada depois, inicie uma nova execução a partir desse commit.

:::predict Evidência: a execução da matriz tem cinco jobs porque Windows com Node.js 20 foi excluído. Windows com Node.js 24 falha em npm test, enquanto os outros quatro jobs passam. Uma correção do comando de teste foi enviada após a execução. O operador deve reexecutar somente o job com falha da execução antiga para validar essa correção?
Não. Uma reexecução de job com falha usa o contexto e o commit da execução original, portanto testa o conteúdo antigo do workflow. Inicie uma nova execução do workflow a partir do commit da correção. Primeiro associe a falha à variante Windows e Node.js 24; depois use a primeira etapa com falha e os resultados das outras variantes para decidir se o problema é específico da plataforma ou compartilhado.
:::

:::warning Armadilhas comuns
- Contar apenas um eixo ignora a expansão cartesiana. Multiplique a quantidade de valores entre os eixos antes de aplicar exclusões.
- Tratar `include` como um simples acréscimo pode levar a uma leitura incorreta das entradas que adicionam campos a combinações existentes. Verifique se há conflitos com os valores dos eixos originais.
- Usar a posição de um job no grafo como sua identificação não é confiável. Use valores explícitos da matriz no nome do job ou inspecione os detalhes do job.
- Executar novamente um job antigo após uma correção mais recente não valida essa correção. Inicie uma nova execução para o commit que contém a alteração.
- Repetir uma implantação sem verificar efeitos parciais pode publicar duas vezes ou alterar um ambiente ativo. Inspecione primeiro as etapas concluídas e o estado da implantação.
- Presumir que uma única variante com falha prova um defeito do runner ignora os logs da aplicação. Compare a saída das etapas e as evidências do ambiente antes de atribuir uma causa.
:::

:::exam-lens Foco do exame
- Calcule a quantidade de jobs da matriz com base nos valores dos eixos e depois considere `include` e `exclude`.
- Associe um job com falha ao sistema operacional, ao runtime ou a outros valores da matriz.
- Diferencie uma falha de uma única variante de uma falha compartilhada entre expansões.
- Selecione a opção para executar novamente jobs com falha quando for adequado repetir apenas a expansão com falha.
- Reconheça que uma nova execução usa o commit e o contexto da execução original.
:::

## Resumo

- Uma matriz transforma uma definição de job em execuções separadas para combinações de valores.
- O grafo da execução e os nomes dos jobs mostram as variantes individuais.
- As exclusões removem combinações básicas correspondentes; as inclusões podem enriquecer ou adicionar combinações.
- Os logs revelam se uma falha é compartilhada ou isolada em uma variante.
- Uma nova execução repete o contexto da execução original, enquanto um novo commit precisa de uma nova execução.
- Verifique os efeitos colaterais antes de repetir um job que implanta ou publica.
