---
id: ghactions-l-007
exam: github-actions
objective_ids:
- gha-author-7
lang: pt-br
title: Leia o contexto do fluxo de trabalho e fixe suas dependências
summary: Use os metadados de execução na etapa correta do fluxo de trabalho e torne estáveis as referências às ações.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The github context contains information about the workflow run and the event that triggered the run
  - You can use most contexts at any point in your workflow
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Pin actions to a full-length commit SHA
  - Pin references to actions to a commit SHA in your workflow files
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
Uma varejista regional executa um fluxo de trabalho de implantação após envios de alterações e solicitações de pull. Um registro de lançamento deve identificar o commit e a ramificação que acionaram a execução, inclusive quando uma solicitação de pull é mesclada. Uma análise de segurança também constatou que as ações eram referenciadas por etiquetas de versão que podem ser movidas, portanto a equipe precisa de metadados confiáveis e controles de dependências antes da implantação em produção.
:::

## O que você precisa saber

### Os contextos descrevem a execução

Os contextos do GitHub Actions são objetos estruturados que contêm dados de execução, evento, executor, trabalho, etapa e configuração. Uma expressão acessa uma propriedade com uma sintaxe como `${{ github.ref }}` ou `${{ github.sha }}`. O contexto `github` descreve a execução do fluxo de trabalho e o evento que a iniciou. Outros contextos têm significados mais específicos. Por exemplo, `runner.os` identifica o sistema operacional do executor, enquanto `steps.build.outputs.digest` se refere a uma saída de uma etapa com aquele identificador.

O contexto `github` não é intercambiável com variáveis de ambiente. O GitHub disponibiliza muitas variáveis padrão para o executor quando uma etapa é executada. Os valores de contexto também podem ser avaliados enquanto o GitHub prepara um trabalho, antes de um executor ser iniciado. Isso importa para condições no nível do trabalho: uma condição pode determinar se um trabalho será iniciado com base em um valor de contexto, enquanto um comando de shell só é executado depois que o trabalho chega a um executor. A tabela de disponibilidade de contextos na referência de fluxos de trabalho documenta quais contextos são permitidos para cada chave do fluxo de trabalho. Não suponha que todo contexto possa ser usado em qualquer chave.

### Interprete ref e SHA de acordo com a semântica do evento

`github.ref` é uma referência completa de ramificação ou etiqueta, mas seu valor depende do evento. Um envio de alterações para uma ramificação usa uma referência de ramificação como `refs/heads/main`. Um envio de etiqueta usa `refs/tags/v2.4.0`. Para um evento `pull_request` que ainda não foi mesclado, a referência é a ramificação de mesclagem da solicitação de pull. Para `pull_request_target`, é a referência da ramificação base. Essa diferença pode afetar as condições de implantação e os registros de auditoria. Uma verificação de `refs/heads/main` tem um significado específico; um teste pelo nome curto da ramificação pode não distinguir ramificações de etiquetas.

`github.sha` é o SHA do commit associado ao evento que iniciou a execução, e o commit exato depende desse evento. Portanto, um fluxo de trabalho de solicitação de pull pode informar um commit de mesclagem em vez do commit principal do colaborador. Se o registro precisar de ambos, use os dados relevantes do evento e documente a interpretação pretendida. `github.run_id` permanece estável nas novas execuções de uma mesma execução do fluxo de trabalho, enquanto `github.run_attempt` é incrementado a cada tentativa de nova execução. Registrar o ID e a tentativa da execução ajuda um operador a encontrar a tentativa correta sem tratar esses dados como a revisão de origem.

O contexto completo `github` inclui `github.token`. Despejar o objeto inteiro para depuração pode expor valores sensíveis à segurança ou dados do evento. Prefira uma lista de permissões pequena de campos. Trate nomes de ramificações, títulos, mensagens de commit e outros valores derivados de eventos como não confiáveis quando forem usados em scripts, comandos de shell ou arquivos gerados.

### Fixe as referências das ações deliberadamente

Uma referência de ação em um fluxo de trabalho costuma usar `owner/repository@ref`. Uma etiqueta de versão principal é legível, e os responsáveis pela manutenção podem movê-la para um commit mais recente. Uma referência de ramificação é ainda mais claramente mutável. Um SHA de commit completo fixa a origem da ação a um objeto Git específico. O GitHub documenta a fixação por SHA como a opção mais forte para repositórios que não podem usar um arquivo de bloqueio de dependências do fluxo de trabalho e recomenda verificar se o SHA pertence ao repositório da ação pretendida, e não a uma bifurcação.

A fixação torna a revisão de código reproduzível. Ela não comprova que o código selecionado é seguro. Analise o código-fonte da ação, as permissões, o comportamento de rede e o histórico de lançamentos. Mantenha um processo para atualizar as fixações após analisar os lançamentos upstream. O recurso de arquivo de bloqueio de dependências de fluxo de trabalho do GitHub pode registrar dependências de ações, inclusive dependências transitivas de ações. O escopo documentado tem limites, e chamadas a fluxos de trabalho reutilizáveis ainda precisam de suas próprias referências por SHA completo. Siga os controles disponíveis para o repositório e a versão da plataforma em uso.

| Estilo de referência | O que informa ao revisor | Compromisso operacional |
|---|---|---|
| Etiqueta `@v4` | Uma família de lançamentos legível | O responsável pela manutenção pode mover a etiqueta |
| Ramificação `@main` | Acompanhar o conteúdo atual da ramificação | O conteúdo pode mudar a qualquer momento |
| SHA de commit completo | Revisão exata da ação | As atualizações exigem alterações de fixação revisadas |

## Como funciona na prática

O fluxo de trabalho da varejista deve decidir a elegibilidade para implantação usando metadados que considerem o evento e, em seguida, registrar uma identidade mínima da execução. Neste caso, as solicitações de pull executam verificações, enquanto a implantação em produção se limita a envios de alterações para a ramificação protegida `main`. O Actions avalia a expressão antes que um executor execute o trabalho condicional.

```yaml
name: Build and deploy
on: [push, pull_request]

jobs:
  deploy:
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - name: Record revision metadata
        env:
          RUN_ID: ${{ github.run_id }}
          RUN_ATTEMPT: ${{ github.run_attempt }}
          SOURCE_SHA: ${{ github.sha }}
          SOURCE_REF: ${{ github.ref }}
        run: printf 'run=%s attempt=%s sha=%s ref=%s\n' "$RUN_ID" "$RUN_ATTEMPT" "$SOURCE_SHA" "$SOURCE_REF"
      - uses: actions/checkout@<reviewed-full-commit-sha>
```

O marcador de posição deve ser substituído por um SHA completo de commit revisado antes que o fluxo de trabalho seja usado. Ele não contém um hash inventado. O mapeamento de ambiente mantém a avaliação do contexto na camada de expressões do fluxo de trabalho e passa os valores para o shell como variáveis entre aspas. Também evita interpolar diretamente um valor de evento no código-fonte do shell. Em produção, retenha o SHA e a referência exatos no registro de implantação somente se a política de retenção e acesso permitir.

Antes de mesclar, valide a condição com eventos representativos. Para um envio de alterações à ramificação `main`, `event_name` é `push` e `ref` é `refs/heads/main`, portanto o trabalho de implantação está elegível. Um envio de etiqueta de lançamento tem uma referência de etiqueta e não passa. Um evento de solicitação de pull não passa no teste do nome do evento, independentemente da referência de mesclagem. Essas verificações devem constar em uma nota de revisão para que uma futura alteração da condição não seja confundida com uma limpeza cosmética de YAML.

Um responsável pela manutenção atualiza a ação checkout localizando o commit de lançamento do repositório oficial da ação, verificando se o SHA pertence ao repositório esperado, lendo a alteração e atualizando o fluxo de trabalho. O revisor confirma que o SHA tem o comprimento completo exigido e que a versão da ação é compatível com o fluxo de trabalho. Após a alteração, execute o fluxo de trabalho em uma ramificação que não seja de produção e inspecione o registro da execução. Registre a atualização da fixação no processo normal de revisão de dependências.

### Verificação operacional

Um registro de implantação deve permitir associar o lançamento do aplicativo à tentativa do fluxo de trabalho e à revisão de origem. Verifique se `run_id`, `run_attempt` e `sha` registrados correspondem à página de execução do Actions e à revisão obtida no checkout. Não registre o objeto `github` inteiro para obter esses valores. Se um operador observar um SHA diferente após uma nova execução ou solicitação de pull, inspecione o tipo de evento e a tentativa da execução antes de concluir que os metadados estão corrompidos.

A fixação da ação é um controle independente. Confirme se o arquivo contém o SHA revisado e se nenhuma outra invocação ainda usa uma etiqueta flutuante. Se o repositório adotar um arquivo de bloqueio de dependências, garanta que ele seja atualizado na mesma alteração revisada e que as chamadas exigidas a fluxos de trabalho estejam fixadas de acordo com as regras documentadas. Uma execução bem-sucedida só comprova que essa execução foi concluída; não estabelece que a origem de uma ação é confiável ou que futuras atualizações continuarão seguras.

:::predict Evidência: a produção é implantada somente em um push no qual `github.ref` é `refs/heads/main`; os pull requests também executam o workflow e o checkout atualmente usa uma tag móvel de action. Quais verificações tornam deliberados o registro da execução e a origem do código da action?
Resposta: condicione a implantação ao nome do evento e à referência completa do branch, registre apenas metadados necessários da execução, como `github.sha`, e substitua a tag móvel da action por um SHA de commit completo, revisado e pertencente ao repositório pretendido.
:::

:::warning Armadilhas comuns
- **Tratar `github.ref` como o nome curto de uma ramificação.** Compare a referência completa e o tipo de evento para tratar ramificações, etiquetas e referências de solicitações de pull deliberadamente.
- **Supor que `github.sha` sempre significa o commit principal do colaborador.** Interprete-o de acordo com o evento que iniciou a execução e capture o SHA principal separadamente quando a auditoria exigir.
- **Confundir o ID da execução com a identidade da origem.** Mantenha o SHA do commit no registro de implantação; o ID identifica a execução do fluxo de trabalho.
- **Imprimir todo o contexto durante a depuração.** Selecione os campos necessários e evite expor o token ou dados de eventos não confiáveis.
- **Fixar em um SHA copiado de uma bifurcação sem relação.** Verifique sua origem no repositório e analise o código-fonte correspondente.
- **Deixar uma fixação obsoleta para sempre.** Agende atualizações revisadas para que correções e lançamentos compatíveis possam ser adotados deliberadamente.
:::

:::exam-lens Foco do exame
- Selecionar uma propriedade de contexto que responda a uma pergunta sobre execução, evento, ramificação, revisão ou executor.
- Explicar por que a disponibilidade de contextos varia conforme a chave e a etapa de execução do fluxo de trabalho.
- Interpretar referências de ramificação, etiqueta, solicitação de pull e ramificação de destino da solicitação de pull de acordo com o evento.
- Distinguir identificadores e números de tentativa de execução da identidade do commit.
- Escolher a fixação por SHA completo de commit para estabilizar o código da ação e explicar a revisão necessária para atualizações.
:::

## Resumo

- Os objetos de contexto expõem metadados estruturados do fluxo de trabalho, mas os contextos permitidos dependem da chave do fluxo de trabalho.
- Os valores de referência e SHA devem ser interpretados considerando o evento que iniciou a execução.
- Registre somente os metadados necessários para rastrear uma implantação.
- Um SHA completo de commit fixa a revisão da ação solicitada pelo fluxo de trabalho.
- Verifique a origem do SHA e o código da ação, depois mantenha as fixações por meio de atualizações controladas.
