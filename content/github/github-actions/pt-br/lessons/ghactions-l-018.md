---
id: ghactions-l-018
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-6
lang: pt-br
title: Diferencie starter workflows, reusable workflows e composite actions
summary: Classifique cada componente de automação compartilhado pelo local onde é armazenado, pela forma como quem o chama o invoca e por ser
  copiado ou executado centralmente.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Each reusable workflow is a single file
  - action.yml file
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_call
  - directly within a job
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-composite-action
  title: Creating a composite action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - single job step
  - build a composite action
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
Uma empresa de mídia tem três tipos de automação compartilhada em seus repositórios. Novos projetos selecionam um workflow de teste pré-criado na página Actions. Workflows de lançamento chamam um pipeline de implantação mantido centralmente. Jobs individuais também reutilizam uma pequena sequência de configuração que instala uma ferramenta de linha de comando e grava uma saída. Durante uma auditoria, um engenheiro chama os três mecanismos de “modelos de workflow”, o que oculta quem é responsável pelas atualizações e onde cada um é executado.
:::

## O que você precisa saber

### Starter workflows são copiados para um repositório

Os starter workflows do GitHub e os modelos de workflow da organização ajudam os responsáveis pela manutenção de repositórios a começar com um arquivo de workflow funcional. Um usuário seleciona um deles na experiência de configuração do Actions e o configura para o repositório. O destino confirma seu próprio workflow. Depois disso, o repositório pode alterar sua cópia sem alterar o modelo de origem. Por outro lado, as atualizações da origem não revisam automaticamente as cópias que já estão em uso.

Isso ajuda na integração de novos projetos e na configuração consistente. Um modelo é um recurso de auxílio em tempo de criação, não um serviço invocado a cada execução. Comentários e espaços reservados podem orientar a configuração, mas os responsáveis pela manutenção devem revisar o comportamento gerado, as premissas sobre ferramentas e os nomes dos secrets.

Os modelos de workflow da organização usam um repositório `.github` com um diretório `workflow-templates`. Um workflow de modelo tem um arquivo de metadados complementar que controla como ele é exibido. O GitHub também oferece starter workflows públicos para ecossistemas comuns. Ambos os caminhos ajudam a criar um workflow, mas o caminho da organização permite que ela personalize as opções para seus repositórios.

### Reusable workflows são invocados no nível do job

Um reusable workflow é um arquivo de workflow completo com jobs. Ele é armazenado diretamente em `.github/workflows` e declara `workflow_call` em `on`. Um chamador adiciona um job cujo valor de `uses` identifica o workflow. Inputs e secrets formam uma interface definida entre o workflow chamador e o chamado. O workflow chamado é então executado na execução do chamador.

Ele pode definir executores, etapas, dependências entre jobs e outputs. O chamador não cola essas etapas em seu arquivo. Use-o quando uma equipe de plataforma for responsável por uma sequência de lançamento ou verificação de conformidade compartilhada entre repositórios.

O local da invocação é um diagnóstico útil. Um job com `uses: owner/repo/.github/workflows/file.yml@ref` chama um workflow, não uma etapa. As referências podem usar um branch, uma tag ou um SHA de commit. Um SHA é estável, enquanto uma chamada relativa no mesmo repositório usa o commit do chamador. Revise os tipos de input e os secrets obrigatórios como um contrato de API. Valores ausentes podem causar uma falha de validação ou resultar em um secret vazio, dependendo da declaração.

### Composite actions são invocadas no nível da etapa

Uma composite action reúne várias etapas em uma só action. Seu arquivo de metadados usa `runs.using: composite` e lista as etapas. Um workflow a invoca dentro do array `steps` de um job usando a sintaxe `uses` da action. Ela pode aceitar inputs e definir outputs. O job externo ainda escolhe seu executor e determina onde essa etapa fica em relação às etapas de checkout, build e teste.

Composite actions são adequadas para sequências de etapas repetidas, como ler um input, instalar uma ferramenta e disponibilizar um output com a versão. Elas não podem substituir o grafo de jobs do chamador. Uma action pode ficar em seu próprio repositório ou em um diretório do chamador, geralmente em `.github/actions`.

Essas distinções dizem respeito à unidade reutilizável, não apenas à extensão do arquivo. Todos os três mecanismos podem envolver YAML. A pista mais clara é a interação com o chamador: seleção e cópia para um starter, `uses` no nível do job para um reusable workflow e `uses` no nível da etapa para uma composite action.

| Propriedade | Starter workflow ou modelo da organização | Reusable workflow | Composite action |
|---|---|---|---|
| Finalidade principal | Iniciar a configuração de workflow de um repositório | Reutilizar um workflow mantido centralmente | Reutilizar um conjunto de etapas |
| Quando é usado | Durante a configuração ou criação | Durante uma execução de workflow | Durante uma execução de workflow |
| Local no chamador | Selecionado no seletor de workflows do Actions | Um job com `uses` | Uma etapa com `uses` |
| Conteúdo principal | Arquivo de workflow copiado para o repositório chamador | Arquivo de workflow com `workflow_call` | Metadados de action com `runs.using: composite` |
| É responsável por jobs completos | O arquivo copiado pode definir jobs | Sim, o workflow chamado define jobs | Não, o chamador define o job |

Esses três mecanismos de reutilização atuam em momentos diferentes do processo de engenharia. Um starter workflow é um modelo de repositório que ajuda uma equipe a criar um arquivo de workflow inicial; depois da cópia, o repositório passa a ser responsável por sua cópia. Um reusable workflow continua sendo um arquivo de workflow invocável e pode centralizar a lógica no nível do job para os chamadores. Uma composite action reúne uma sequência de etapas por meio de metadados de action e é usada a partir de uma etapa. Essa distinção afeta a responsabilidade e as atualizações. Uma alteração em um modelo starter não reescreve automaticamente os repositórios que já o copiaram. Uma alteração em um reusable workflow ou action hospedado centralmente pode afetar os chamadores que acompanham uma referência mutável, por isso as práticas de lançamento e revisão são importantes. Ao escolher entre eles, pergunte se a equipe precisa de uma estrutura inicial, de um pipeline completo de jobs ou de uma sequência reutilizável de etapas. Em seguida, verifique as regras de acesso, os inputs obrigatórios, os secrets, as permissões e as referências de versão. Nomes claros e documentação devem informar ao chamador qual interface está adotando.

## Como funciona na prática

O engenheiro responsável pela auditoria abre três arquivos e rastreia como um repositório acessa cada componente. O primeiro arquivo foi criado pela seleção de um modelo de configuração. Seu caminho atual é `.github/workflows/ci.yml` e agora é um workflow comum, sob responsabilidade daquele repositório. Nenhuma referência em tempo de execução aponta de volta para o starter original.

O segundo arquivo contém uma declaração de reusable workflow:

```yaml
name: Shared release
on:
  workflow_call:
    inputs:
      environment:
        required: true
        type: string
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: ./deploy.sh "$ENVIRONMENT"
        env:
          ENVIRONMENT: ${{ inputs.environment }}
```

O chamador tem uma referência no nível do job:

```yaml
jobs:
  release:
    uses: media-platform/automation/.github/workflows/release.yml@v2
    with:
      environment: production
```

Essas evidências indicam um reusable workflow. O arquivo chamado é responsável por um job e suas etapas. O chamador fornece o input. Agora, o revisor verifica quem pode alterar o repositório referenciado, a que `v2` é resolvido e se o chamador e o workflow chamado usam as permissões pretendidas. Se for necessária uma referência imutável mais restrita, a equipe pode usar um SHA completo de commit revisado.

O terceiro componente tem metadados de action e aparece entre as etapas de um job:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: ./.github/actions/setup-cli
        with:
          version: '4.2'
      - run: cli-tool test
```

Dentro do diretório da action, `action.yml` declara `runs.using: composite` e descreve suas etapas. Esta é uma composite action porque o chamador a coloca em `steps`. O job `test` ainda é responsável por `runs-on`, e o chamador controla a ordem em relação ao checkout e ao comando de teste. O revisor confirma que os inputs da action são mapeados com segurança e que qualquer caminho de script é resolvido a partir do próprio diretório da action, quando necessário.

Use uma tabela de rastreamento durante a revisão de incidentes:

| Evidência encontrada | Classificação | Consequência operacional |
|---|---|---|
| O responsável pela manutenção escolheu um workflow na interface de configuração e confirmou o arquivo resultante | Starter ou modelo da organização | Alterações posteriores no modelo não atualizam a cópia deste repositório |
| O job contém uma referência a um arquivo em `.github/workflows` | Reusable workflow | O workflow compartilhado é executado como parte da execução do chamador |
| A etapa contém uma referência a uma pasta com metadados de composite action | Composite action | As etapas reutilizadas são executadas dentro do job do chamador |

Essa classificação ajuda a identificar os responsáveis após uma falha. Compare um arquivo de CI copiado com o modelo atual. Para um reusable workflow, inspecione sua revisão e os inputs do chamador. Para uma composite action, inspecione os metadados, os scripts e o contexto do executor. Erros semelhantes podem ter responsáveis diferentes.

Antes de padronizar, decida o nível de gerenciamento central necessário para o componente. Os modelos deixam as equipes livres para personalizar. Reusable workflows compartilham jobs, mas precisam de uma interface estável e de uma política de referências. Composite actions compartilham etapas enquanto os chamadores montam seus próprios jobs. Documente quem é responsável pela origem e o processo de alteração.

### Diagnóstico guiado: classificar pelo que o chamador invoca

A forma mais rápida de classificar é inspecionar o chamador, não a extensão do arquivo compartilhado. Um workflow selecionado na experiência de configuração do Actions é um template inicial ou da organização copiado para um repositório. Um job cujo valor uses aponta para um workflow em .github/workflows e declara workflow_call invoca um workflow reutilizável. Uma etapa cujo valor uses aponta para um diretório ou repositório de action invoca uma action, inclusive uma composite action. Todos podem conter YAML, então o formato do arquivo por si só não basta.

Essa distinção também identifica o limite de manutenção. Uma cópia de template é editada em cada destino. Um workflow reutilizável centraliza uma sequência de jobs enquanto os chamadores fornecem entradas e segredos por sua interface. Uma composite action agrupa etapas, mas mantém no chamador o runner e o grafo de jobs. Se uma auditoria classifica uma sequência de configuração como workflow reutilizável apenas porque é compartilhada, verifique se ela é chamada em um job ou dentro das etapas de um job.

:::predict Evidência: uma auditoria encontra um workflow copiado do seletor do Actions, um job chamador com uses apontando para media-platform/automation/.github/workflows/release.yml@v2, cujo arquivo declara workflow_call, e um pacote de configuração invocado por uses dentro de steps. Qual deles é o workflow reutilizável?
A chamada no nível do job para media-platform/automation/.github/workflows/release.yml@v2 é o workflow reutilizável. O item do seletor do Actions é um template inicial copiado, e a chamada dentro de steps é uma action, como uma composite action. Classifique cada componente pelo local e pela forma de invocação do chamador, não pelo uso de YAML na implementação.
:::

```oca-lab
{
  "id": "gha-018-reuse-boundary",
  "type": "branch",
  "title": "Classifique a reutilização de workflows pelo limite do chamador",
  "prompt": "Evidência sintética de auditoria: um workflow veio do seletor do Actions e foi enviado como cópia. Outro job chamador usa media-platform/automation/.github/workflows/release.yml@v2, cujo arquivo declara workflow_call. Um pacote de configuração é invocado por uses dentro da lista steps do job. Escolha o mecanismo executado centralmente e depois classifique o pacote de etapas.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Qual item é o workflow reutilizável?",
      "choices": [
        {
          "label": "O workflow copiado do seletor do Actions.",
          "verdict": "avoid",
          "outcome": "O repositório de destino passa a ser responsável pelo arquivo de workflow copiado após a seleção.",
          "explain": "Um template inicial cria a base do repositório; não é invocado como execução compartilhada."
        },
        {
          "label": "O job chamador que usa media-platform/automation/.github/workflows/release.yml@v2, cujo destino declara workflow_call.",
          "verdict": "best",
          "outcome": "A chamada no nível do job invoca o arquivo de workflow como parte da execução do chamador.",
          "explain": "uses no nível do job e workflow_call identificam o limite do workflow reutilizável.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Como o pacote de configuração invocado dentro de steps deve ser classificado?",
      "choices": [
        {
          "label": "Como uma action invocada no nível da etapa, por exemplo uma composite action, porque o chamador a invoca dentro do job.",
          "verdict": "best",
          "outcome": "A action agrupa etapas enquanto o chamador mantém seu job e runner.",
          "explain": "O local da invocação, não o formato YAML, identifica a unidade reutilizável."
        },
        {
          "label": "Como outro workflow reutilizável porque é compartilhado entre repositórios.",
          "verdict": "avoid",
          "outcome": "O compartilhamento por si só não o transforma em workflow; o chamador o usa dentro das etapas, não como job.",
          "explain": "Use a posição no nível do job ou da etapa para diferenciar os mecanismos."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Chamar todo arquivo reutilizável de modelo.** Verifique se o arquivo é copiado durante a configuração ou chamado durante uma execução.
- **Confundir uma etapa de action com um job de workflow.** Uma composite action pertence a `steps`; um reusable workflow pertence a um job.
- **Esperar que as atualizações do modelo starter sejam propagadas.** Os repositórios existentes são responsáveis pelas cópias confirmadas e devem atualizá-las deliberadamente.
- **Esperar que uma composite action crie o grafo completo de jobs.** O workflow ao redor ainda escolhe o executor e as dependências entre jobs.
- **Ignorar os valores da interface.** Valide os inputs obrigatórios, os tipos de dados, a passagem de secrets e os outputs na interface do workflow.
- **Supor que YAML determina o tipo de componente.** Determine o mecanismo pelos metadados e pelo local da invocação.
:::

:::exam-lens Foco do exame
- Inferir o tipo de componente a partir de um arquivo de workflow e de seu chamador.
- Identificar `workflow_call` como a declaração de reusable workflow.
- Diferenciar chamadas de workflow no nível do job de chamadas de action no nível da etapa.
- Explicar que os modelos criam cópias independentes de workflow.
- Escolher uma composite action para etapas compartilhadas e um reusable workflow para jobs compartilhados.
:::

## Resumo

- Starter workflows ajudam a criar um arquivo de workflow sob responsabilidade do repositório durante a configuração.
- Um reusable workflow declara `workflow_call` e é referenciado por um job.
- Uma composite action declara metadados de composite e é referenciada por uma etapa.
- Modelos, workflows e actions reúnem diferentes níveis de automação.
- Antes de solucionar um problema, verifique o ponto de invocação, a interface, quem é responsável pela origem e a referência.
