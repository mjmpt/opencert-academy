---
id: ghactions-l-001
exam: github-actions
objective_ids:
- gha-author-1
lang: pt-br
title: Escolha os gatilhos de fluxo de trabalho e controle seu escopo
summary: Associe eventos do repositório, filtros, inícios manuais e tarefas agendadas a um projeto de fluxo de trabalho com privilégio mínimo.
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
Uma rede regional de saúde mantém um repositório privado para ferramentas de implantação. O trabalho de lançamento deve ser executado quando uma tag de lançamento assinada é enviada, enquanto as solicitações de pull devem executar validações sem credenciais de implantação. A liderança de operações também precisa de uma execução manual ocasional para recuperação e de um relatório noturno. O fluxo de trabalho deve expressar claramente esses pontos de entrada para que uma revisão de código rotineira possa prever quando o trabalho privilegiado começa.
:::

## O que você precisa saber

### Eventos, tipos de atividade e filtros

Um gatilho de fluxo de trabalho é declarado sob a chave de nível superior `on`. Um evento identifica o tipo de atividade do GitHub, como um envio, uma solicitação de pull, um lançamento ou um horário agendado. Alguns eventos têm tipos de atividade. Por exemplo, um evento de issue pode representar a abertura, edição ou atribuição de um rótulo a uma issue. Especificar `types` restringe o evento às atividades relevantes. Sem um filtro deliberado, um fluxo de trabalho pode ser executado com mais frequência do que seus responsáveis esperam.

Os eventos também podem ter filtros. Um `push` pode ser limitado a branches, tags ou caminhos. Um `pull_request` pode ser limitado a branches de destino e caminhos alterados. Esses filtros controlam se a execução do fluxo de trabalho é criada. Por si só, eles não tornam um trabalho seguro. Revise as permissões e os segredos separadamente, sobretudo quando um fluxo de trabalho puder processar uma contribuição de fora da equipe confiável.

Um fluxo de trabalho agendado usa uma expressão cron. O horário segue o UTC, portanto converta a janela de manutenção local pretendida e leve em conta as mudanças do horário de verão. Um agendamento é útil para relatórios e verificações periódicas, mas não deve ser usado para prometer execução precisa ao minuto. O GitHub pode atrasar tarefas agendadas durante períodos de alta carga. Para um prazo operacional rigoroso, use um agendador externo ou um processo de implantação com garantias de serviço explícitas. Registre o atraso esperado e quem será responsável por agir quando uma execução agendada falhar. Uma entrada de agendamento com status verde, por si só, não confirma que o relatório chegou ao destino.

### Inícios manuais e externos

`workflow_dispatch` permite que um operador inicie um fluxo de trabalho pela interface do Actions, pela GitHub CLI ou pela API REST. O arquivo do fluxo de trabalho precisa existir na branch padrão para que o disparo manual esteja disponível. Quem o aciona também precisa de acesso de gravação. Entradas opcionais podem coletar um ambiente de destino ou um tíquete de mudança, mas seus valores são fornecidos pelo usuário. Valide-os antes de usá-los em comandos de shell ou em lógica privilegiada de implantação.

`repository_dispatch` é uma forma de um sistema externo solicitar uma execução do fluxo de trabalho. Não é um receptor genérico de webhook para todos os eventos. O chamador externo precisa se autenticar pela API do GitHub, e o código do fluxo de trabalho deve validar o tipo de evento e os campos da carga útil dos quais depende. Mantenha a carga útil restrita. Nunca trate um campo enviado por uma integração externa, por si só, como autorização para implantar.

### Escopo e confiança dos gatilhos

O evento determina o contexto da execução, mas as permissões e as condições dos trabalhos determinam o que essa execução pode fazer. Um fluxo de trabalho de validação de solicitação de pull pode usar permissões `GITHUB_TOKEN` somente de leitura e evitar segredos de implantação. Um fluxo de trabalho de lançamento pode usar um ambiente protegido, no qual revisores e restrições de branch controlam o acesso às credenciais de implantação. Fluxos de trabalho separados podem facilitar a inspeção desses limites.

Evite execuções duplicadas quando os eventos se sobrepõem. Uma atualização de solicitação de pull pode acionar tanto um fluxo de trabalho `push` quanto um fluxo de trabalho `pull_request`. Decida se ambos são necessários. Se não forem, restrinja um dos gatilhos ou use concorrência com uma chave de grupo que corresponda ao trabalho que está sendo substituído. A concorrência pode cancelar ou enfileirar execuções conforme sua configuração; ela não substitui a decisão sobre quais eventos são válidos.

| Mecanismo de início | Uso típico | Controle de escopo | Consideração operacional |
|---|---|---|---|
| `push` | Validar uma branch ou publicar uma tag | Filtros de branch, tag e caminho | Um envio para uma branch não é necessariamente um lançamento |
| `pull_request` | Testar mudanças propostas | Filtros de branch base e caminho | Trate contribuições não confiáveis com cuidado |
| `schedule` | Relatório periódico ou verificação de manutenção | Agendamento cron | As execuções podem atrasar; cron usa UTC |
| `workflow_dispatch` | Recuperação ou lançamento iniciado por operador | Entradas e permissões do chamador | O arquivo precisa estar na branch padrão; valide as entradas |
| `repository_dispatch` | Uma integração externa solicita trabalho | Verificações de tipo de evento e carga útil | A carga útil externa é uma entrada não confiável |

Uma revisão dos gatilhos deve distinguir a carga útil do evento das condições que permitem uma execução. Em uma solicitação de pull, o filtro da branch de destino descreve a branch base, enquanto os filtros de caminho descrevem os caminhos dos arquivos alterados. Portanto, uma execução ignorada pode ser esperada quando nenhum caminho configurado corresponde. Registre esse comportamento no manual de operações do repositório para que um mantenedor não trate toda verificação ausente como uma falha de infraestrutura. Os fluxos de trabalho agendados têm outra consideração operacional: o agendamento é definido em UTC, e períodos de alta carga podem atrasar a execução. Um processo noturno deve ser seguro para executar com atraso e não deve depender de um horário exato para realizar uma ação destrutiva. Para trabalhos sensíveis, use um trabalho ou fluxo de trabalho separado com permissões próprias e uma etapa de aprovação do ambiente. O evento determina quando o trabalho pode começar; as condições do trabalho e a autorização determinam o que a execução autorizada pode fazer. Revise ambas as camadas ao alterar um fluxo de trabalho.

## Como funciona na prática

A equipe separa a validação comum da implantação. O fluxo de trabalho de validação é executado para solicitações de pull e envios para a branch padrão. O fluxo de trabalho de lançamento monitora tags de versão e solicitações manuais de recuperação. Ambos os arquivos ficam em `.github/workflows` e usam extensões `.yml`.

```yaml
name: Validate
on:
  pull_request:
    branches: [main]
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  checks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/validate.sh
```

Esse conjunto de gatilhos valida as mudanças propostas e a atualização resultante da branch padrão. Ele concede somente permissão de leitura do conteúdo do repositório. O exemplo usa uma tag de ação de versão principal para facilitar a leitura; a política de produção pode exigir que ações de terceiros sejam fixadas em SHAs de commit completos.

Para a implantação, restrinja o evento a tags de lançamento e forneça um caminho manual separado para recuperação:

```yaml
name: Deploy
on:
  push:
    tags: ['v*']
  workflow_dispatch:
    inputs:
      target:
        description: Deployment target
        required: true
        type: choice
        options: [staging, production]
permissions:
  contents: read
  id-token: write
jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - uses: actions/checkout@v4
      - name: Deploy approved artifact
        run: ./scripts/deploy.sh
```

Antes de usar esse projeto, associe o ambiente selecionado à entrada validada. O exemplo compacto fixa o ambiente como produção, portanto a entrada `target` é ilustrativa e deve ser removida ou vinculada a um mapeamento controlado de ambientes. Não interpole uma entrada arbitrária em um comando de shell. Uma implementação mais segura verifica um conjunto finito de valores em expressões do fluxo de trabalho ou em um script e trata os dados como dados, usando aspas. Use regras de ambiente protegido quando for necessária aprovação humana.

Quando um fluxo de trabalho aparentemente não é executado, inspecione o evento e os filtros antes de depurar suas etapas. Confirme se o arquivo do fluxo de trabalho estava presente na branch esperada e, em seguida, compare a referência enviada com os padrões de branch e tag. Para uma solicitação de pull, verifique a branch de destino e os caminhos alterados. Para uma execução manual, confira se o arquivo está na branch padrão e se o operador tem acesso de gravação. Essas verificações distinguem a seleção do gatilho de um trabalho que começou e depois falhou.

:::predict Evidência: um pull request deve executar a validação sem credenciais de implantação, enquanto uma tag de release e uma execução de recuperação iniciada por operador podem implantar; o arquivo do workflow manual está no branch padrão. Qual combinação de gatilho e permissões atende às evidências?
Resposta: mantenha a validação de pull requests separada e somente para leitura; use um push filtrado por tag e `workflow_dispatch` para implantação, valide a entrada de dispatch e proteja as credenciais por meio do ambiente de implantação protegido.
:::

:::warning Armadilhas comuns
- **Tratar o envio de uma tag como um lançamento de branch.** Adicione um padrão explícito de tag e teste-o com a convenção real de nomenclatura.
- **Presumir que um filtro de caminho controla a autorização.** Ele afeta somente a correspondência do gatilho. Mantenha explícitos os limites de permissões e segredos.
- **Agendar no horário local sem conversão.** Converta o horário pretendido para UTC e revise o comportamento durante o horário de verão.
- **Expor segredos de implantação a solicitações de pull.** Mantenha a implantação em um fluxo de trabalho confiável ou em um ambiente protegido com permissões restritas.
- **Confiar em uma carga útil de disparo.** Valide os nomes de eventos, as opções de entrada e os dados antes de usá-los.
:::

:::exam-lens Foco no exame
- Leia uma declaração de evento e preveja qual atividade do repositório inicia uma execução.
- Diferencie filtros de evento de condições de trabalho e controles de permissão.
- Identifique quando o disparo manual está disponível e quem pode acioná-lo.
- Escolha um gatilho adequado para trabalhos agendados, externos, orientados por branch ou orientados por tag.
:::

## Resumo

- Os eventos e seus filtros determinam se o GitHub cria uma execução do fluxo de trabalho.
- Os tipos de atividade restringem eventos que representam vários tipos de ação.
- O disparo manual requer `workflow_dispatch`, um arquivo de fluxo de trabalho na branch padrão e acesso de gravação.
- O escopo do gatilho não substitui permissões de privilégio mínimo nem a validação de entradas.
- Mantenha o trabalho privilegiado de implantação separado das verificações de contribuições não confiáveis.
