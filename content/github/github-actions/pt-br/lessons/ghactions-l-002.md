---
id: ghactions-l-002
exam: github-actions
objective_ids:
- gha-author-2
lang: pt-br
title: Passar entradas tipadas e segredos para fluxos de trabalho reutilizáveis
summary: Defina entradas de dispatch e contratos de fluxos de trabalho reutilizáveis que mantenham explícitas a configuração de lançamento e as
  credenciais.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
  - You can configure your workflows to run when specific activity on GitHub happens
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A workflow is a configurable automated process made up of one or more jobs
  - You must create a YAML file to define your workflow configuration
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
Uma empresa de software tem seis repositórios de produtos que lançam o mesmo formato de pacote assinado. Cada repositório precisa de um fluxo de trabalho de lançamento manual, mas a equipe de segurança quer manter as etapas de assinatura em um fluxo de trabalho central. O fluxo chamador deve passar um canal de lançamento e uma credencial de assinatura sem copiar a implementação para cada repositório. Um lançamento com falha deve ser rastreável aos valores selecionados pelo chamador e ao contrato do fluxo de trabalho chamado.
:::

## O que você precisa saber

### Entradas manuais são uma interface de usuário

Um fluxo de trabalho pode declarar entradas `workflow_dispatch` para que uma pessoa ou operador de automação as forneça em tempo de execução. A definição da entrada pode especificar uma descrição, se é obrigatória, um valor padrão e um tipo. Entradas do tipo choice restringem a interface de usuário aos valores listados. Booleanos e números expressam dados não textuais com mais precisão do que uma string sem validação. As entradas ajudam a explicar a operação pretendida, mas não comprovam que o chamador está autorizado a realizá-la.

Quando um fluxo de trabalho iniciado manualmente é executado, ele expõe as entradas pelo contexto `inputs`. Para manter a compatibilidade com versões anteriores, o contexto `github.event.inputs` também existe, mas os valores booleanos nesse contexto mais antigo são representados como strings. Prefira o contexto `inputs` quando o tipo declarado for relevante. Valide os valores no ponto em que afetam uma implantação, um caminho de arquivo ou um comando. Não insira diretamente uma entrada de texto livre na sintaxe do shell.

### Um fluxo de trabalho reutilizável tem um contrato

Um fluxo de trabalho reutilizável é um arquivo YAML de fluxo de trabalho que declara `workflow_call` em `on`. Ele fica diretamente em `.github/workflows`; subdiretórios não são compatíveis com arquivos de fluxo de trabalho reutilizáveis. O fluxo de trabalho chamado declara as entradas e os segredos que aceita. As entradas têm tipos e podem ser marcadas como obrigatórias. O chamador o invoca como um job com `uses`, em vez de chamá-lo como uma etapa.

O chamador passa a configuração comum por `with`. Ele passa segredos por `secrets`, seja nomeando cada segredo ou, em contextos de organização ou empresa compatíveis, usando `inherit`. A passagem por nome torna a interface explícita e ajuda um revisor a ver quais credenciais atravessam o limite entre fluxos de trabalho. Um segredo omitido pelo chamador pode ser resolvido como um valor vazio, portanto tanto a declaração de obrigatoriedade quanto a validação em tempo de execução são importantes. A declaração `required` verifica se um valor foi passado; ela não garante que o segredo armazenado esteja preenchido.

Um fluxo de trabalho reutilizável pode usar segredos de ambiente definindo um ambiente em um job do fluxo de trabalho chamado. O chamador não pode anexar a palavra-chave `environment` ao job que chama o fluxo de trabalho reutilizável. Isso importa quando um ambiente fornece um segredo com o mesmo nome de um segredo de organização ou repositório: o valor do ambiente tem precedência no job que seleciona esse ambiente. Mantenha visível no fluxo de trabalho chamado qual ambiente é responsável pelo segredo para que os revisores entendam quais regras de proteção se aplicam.

Os segredos só devem ser passados ao fluxo de trabalho que precisa deles. Evite `secrets: inherit` quando uma pequena interface nomeada for suficiente. A herança é conveniente para fluxos de trabalho rigorosamente controlados dentro de uma organização, mas torna menos óbvio no ponto de chamada quais credenciais estão disponíveis. Um fluxo de trabalho reutilizável reaproveita código, mas não cria automaticamente um limite de confiança. Qualquer pessoa autorizada a modificar o fluxo de trabalho chamado pode afetar como suas entradas e seus segredos são usados.

| Dados | Declarar no fluxo de trabalho chamado | Passar do chamador | Uso típico |
|---|---|---|---|
| Entrada de string | `type: string` | `with` | Canal de lançamento ou nome do artefato |
| Entrada booleana | `type: boolean` | `with` | Habilitar uma verificação opcional controlada |
| Entrada numérica | `type: number` | `with` | Contagem limitada de tentativas ou componente da versão |
| Segredo | Em `workflow_call.secrets` | `secrets` | Token de assinatura ou credencial de implantação |
| Segredo de ambiente | Selecionar ambiente no job chamado | Passar somente se o chamador for responsável pelo valor | Credencial regida pelas regras do ambiente |

### Mantenha os contratos estáveis

Trate a declaração do fluxo de trabalho reutilizável como uma API. Dê às entradas nomes que descrevam seu significado, documente os valores permitidos e evite usar uma entrada para comportamentos não relacionados. Alterações em entradas obrigatórias podem interromper todos os chamadores. Quando um contrato mudar, pesquise nos repositórios dependentes, atualize os chamadores de forma deliberada e considere um período de compatibilidade. Fixe um fluxo de trabalho reutilizável remoto em uma referência estável adequada ao seu processo de controle de alterações. Uma referência a uma ramificação que muda pode alterar o comportamento sem que o chamador seja editado.

Trate cada entrada declarada como parte de uma interface com versão. Dê a ela um nome claro, tipo, descrição, indicação de obrigatoriedade e um valor padrão conservador quando for seguro omiti-la. Entradas booleanas e do tipo choice reduzem a ambiguidade em comparação com uma string irrestrita, mas não substituem a validação no fluxo de trabalho que as consome. Um chamador pode passar um valor sintaticamente válido que ainda seja inseguro para o destino da implantação. As entradas de fluxos de trabalho reutilizáveis são declaradas em `workflow_call`; os chamadores as fornecem por `with`. Os segredos usam um mapeamento separado e só devem ser passados quando o fluxo de trabalho chamado precisar deles. Evite encaminhar todo o contexto de segredos sem revisar o contrato. Se uma alteração no fluxo de trabalho renomear uma entrada ou mudar seu significado, atualize todos os chamadores em conjunto ou introduza uma transição compatível. Durante a revisão, compare a declaração, os valores do chamador e as permissões do job que os recebe para manter a interface compreensível e limitada.

## Como funciona na prática

O fluxo de trabalho de lançamento aceita um canal restrito e chama um fluxo de trabalho central. O arquivo central declara a entrada e o segredo de que precisa. Em produção, o chamador deve passar um segredo armazenado no escopo adequado do repositório ou da organização, enquanto o job de implantação chamado seleciona o ambiente protegido.

```yaml
name: Release package
on:
  workflow_dispatch:
    inputs:
      channel:
        description: Release channel
        required: true
        type: choice
        options: [candidate, stable]
jobs:
  publish:
    uses: acme/automation/.github/workflows/publish.yml@v2
    with:
      channel: ${{ inputs.channel }}
    secrets:
      signing_key: ${{ secrets.PACKAGE_SIGNING_KEY }}
```

O fluxo de trabalho chamado poderia declarar:

```yaml
name: Publish package
on:
  workflow_call:
    inputs:
      channel:
        required: true
        type: string
    secrets:
      signing_key:
        required: true
jobs:
  sign:
    runs-on: ubuntu-latest
    environment: package-production
    steps:
      - name: Validate release channel
        env:
          CHANNEL: ${{ inputs.channel }}
        run: |
          case "$CHANNEL" in
            candidate|stable) ;;
            *) echo "Unsupported channel" >&2; exit 1 ;;
          esac
      - name: Sign release
        env:
          SIGNING_KEY: ${{ secrets.signing_key }}
        run: ./scripts/sign-and-publish.sh
```

O fluxo de trabalho chamado valida o canal novamente porque pode haver outros chamadores além deste ponto de entrada manual. O segredo chega à etapa de assinatura por meio de uma variável de ambiente, em vez de ser inserido em uma string de comando. O ambiente do job chamado aplica suas regras de proteção e seus valores com escopo de ambiente. Em um fluxo de integração real, o programa de assinatura deve evitar imprimir o segredo e consumi-lo por um mecanismo seguro compatível.

Antes de habilitar o fluxo de trabalho, revise o acesso aos dois repositórios e à referência remota. Confirme se o fluxo de trabalho reutilizável está disponível na versão selecionada e se o chamador tem permissão para usá-lo segundo a política da organização. Verifique se o segredo obrigatório existe no escopo pretendido. Execute um teste fora de produção com uma credencial inofensiva e inspecione os logs para identificar exposição acidental de valores. O exemplo mostra uma tag de versão por clareza; um controle mais rigoroso da cadeia de suprimentos pode fixar a referência em um SHA de commit completo.

Quando um chamador falhar, diagnostique seu contrato nesta ordem. Verifique se o arquivo chamado declara `workflow_call`, se `uses` aponta para o caminho e a referência corretos do repositório e se cada entrada obrigatória tem o tipo declarado. Em seguida, verifique se os segredos foram passados com os nomes esperados. Por fim, inspecione as permissões do job e a proteção do ambiente. Essa sequência separa problemas de sintaxe de valores ausentes e bloqueios de política.

:::predict Evidência: seis repositórios passam `channel` por uma opção de `workflow_dispatch` e chamam um workflow compartilhado de `workflow_call`; o job chamado declara `signing_key` como obrigatório, mas um chamador informa que o valor está vazio. O que a pessoa responsável pela manutenção deve inspecionar?
Resposta: compare o mapeamento de `secrets.signing_key` no chamador com o nome declarado do segredo no workflow chamado e confirme que o segredo existe no escopo pretendido; não imprima credenciais nem faça herança ampla delas.
:::

```oca-lab
{
  "id": "ghactions-l-002-reusable-contract",
  "type": "branch",
  "title": "Trace o contrato de release reutilizável",
  "prompt": "Use a chamada de release sintética e a declaração do segredo. Mantenha a configuração e as credenciais em seus canais previstos.",
  "start": "call",
  "nodes": {
    "call": {
      "prompt": "O chamador tem uma opção `channel` tipada e invoca `publish.yml` como um job. Ele passa `channel` por `with` e uma credencial de assinatura por `secrets`. Qual formato de contrato é válido?",
      "choices": [
        {
          "label": "Chame o workflow como um job com `uses`, mapeie o valor comum em `with` e a credencial nomeada em `secrets`.",
          "verdict": "best",
          "outcome": "O chamador e o workflow reutilizável têm uma interface explícita e fácil de revisar.",
          "explain": "Uma chamada a um workflow reutilizável é um limite de job, não uma invocação de etapa.",
          "next": "secret"
        },
        {
          "label": "Invocar o workflow reutilizável como uma etapa e colocar os dois valores em `env`.",
          "verdict": "avoid",
          "outcome": "O chamador não usa o formato compatível de chamada de workflow reutilizável.",
          "explain": "Um workflow chamado é invocado no nível do job com `uses`, `with` e `secrets`."
        }
      ]
    },
    "secret": {
      "prompt": "O workflow chamado declara o segredo obrigatório `signing_key`, mas o job de release recebe um valor vazio. O chamador mapeia `PACKAGE_SIGNING_KEY` com uma chave diferente. O que deve ser verificado em seguida?",
      "choices": [
        {
          "label": "Mapeie o valor do chamador para `signing_key`, confirme que o segredo existe no escopo pretendido e não o exponha nos logs.",
          "verdict": "best",
          "outcome": "O contrato do segredo nomeado pode ser atendido sem expor o valor.",
          "explain": "Uma declaração de obrigatoriedade não comprova que o segredo configurado esteja preenchido."
        },
        {
          "label": "Use `secrets: inherit` para todas as credenciais disponíveis e imprima o valor para depurar a divergência.",
          "verdict": "avoid",
          "outcome": "Credenciais desnecessárias ficam disponíveis e o segredo é exposto.",
          "explain": "Transmita apenas o segredo necessário pelo nome e nunca o imprima."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Chamar um fluxo de trabalho reutilizável como uma etapa.** Ele é invocado como um job com `uses` e aceita `with` e `secrets` no nível do job.
- **Passar todos os segredos por hábito.** Nomeie somente as credenciais exigidas pelo fluxo de trabalho, a menos que a herança seja justificada e controlada.
- **Supor que `required: true` garante um segredo não vazio.** Ele verifica a declaração no limite da chamada, não o valor no armazenamento de segredos.
- **Interpolar uma entrada de texto livre em uma linha do shell.** Valide os valores permitidos e passe os dados por variáveis de ambiente entre aspas.
- **Colocar o arquivo reutilizável em um diretório aninhado.** Armazene-o diretamente em `.github/workflows`.
:::

:::exam-lens Foco no exame
- Identifique os lados de declaração e invocação de um fluxo de trabalho reutilizável.
- Associe os tipos de entrada e passe valores com `with`.
- Passe segredos de forma deliberada e explique o efeito dos segredos herdados.
- Reconheça que a proteção do ambiente pertence a um job do fluxo de trabalho chamado.
- Rastreie falhas até uma declaração ausente, incompatibilidade de tipos, segredo ausente ou regra de proteção.
:::

## Resumo

- `workflow_dispatch` apresenta entradas fornecidas pelo operador para uma execução manual.
- Um fluxo de trabalho reutilizável declara `workflow_call` e é invocado como um job.
- Entradas e segredos têm contratos separados e são passados com palavras-chave diferentes.
- Declarações de segredos obrigatórios não comprovam que o valor armazenado esteja preenchido.
- Valide as entradas, minimize a exposição de credenciais e revise a confiabilidade da referência chamada.
