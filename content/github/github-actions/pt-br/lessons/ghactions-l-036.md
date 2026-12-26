---
id: ghactions-l-036
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-4
lang: pt-br
title: Definir o escopo do token do workflow para o job
summary: Entenda o GITHUB_TOKEN de cada execução, conceda somente as permissões necessárias do repositório e selecione um GitHub App ou PAT quando
  a autoridade dele for insuficiente.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/authenticate-with-github_token
  title: Use GITHUB_TOKEN for authentication in workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use the permissions key in your workflow file to modify permissions for the GITHUB_TOKEN
  - minimum required permissions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - permissions
  - The permissions are then adjusted based on any configuration within the workflow file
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
Um repositório de documentação tem um workflow que verifica links e outro que adiciona rótulos a issues enviadas por meio de um formulário de suporte. O verificador de links precisa apenas do conteúdo do repositório, enquanto o job de rotulagem precisa gravar issues. A equipe de segurança descobre que ambos os jobs herdam amplo acesso ao token e pede uma explicação clara sobre o `GITHUB_TOKEN` integrado, seu ciclo de vida e um projeto de permissões com privilégio mínimo.
:::

## O que você precisa saber

### A função e a duração do token

`GITHUB_TOKEN` é um token de acesso de instalação do GitHub App disponibilizado a um job do workflow para interagir com o GitHub. O GitHub cria um token para a execução do workflow, e suas permissões podem ser configuradas pela chave `permissions` do workflow. Ele não é uma credencial permanente para armazenar em arquivos do repositório ou copiar entre execuções. Trate-o como confidencial enquanto o job estiver em execução. Não o imprima, não o coloque em um artefato nem o use em um serviço sem relação com a tarefa.

O token representa o aplicativo GitHub Actions no contexto do repositório, com as permissões permitidas pela política do repositório ou da organização e pelo escopo solicitado pelo workflow. Isso difere de um token de acesso pessoal (PAT), que é uma credencial associada a uma conta de usuário e tem acesso com base nas concessões desse usuário e no escopo configurado para o token. Um PAT pode continuar válido após uma execução individual do workflow e pode fornecer acesso além de um único repositório. Às vezes, é necessário um PAT para uma operação compatível que `GITHUB_TOKEN` não pode realizar, mas ele cria um ciclo de vida de credencial que precisa ser gerenciado e não deve ser a opção padrão.

### Permissões no escopo do workflow e do job

Use `permissions` para definir o acesso. No nível do workflow, ele define uma linha de base para os jobs. Um mapa no nível do job pode conceder a um job específico o acesso necessário. Quando você especifica permissões, qualquer permissão que não esteja listada é definida como `none`. Isso torna uma lista explícita e curta mais fácil de auditar do que um conjunto amplo implícito. As áreas de permissão comuns incluem `contents`, `issues`, `pull-requests`, `checks` e `packages`, cada uma com acesso de leitura ou gravação quando compatível.

Por exemplo, fazer checkout do código do repositório geralmente requer `contents: read`. Criar um rótulo de issue exige `issues: write`. Um job não deve receber `contents: write` só por usar o token, e conceder `write-all` oculta quais recursos ele realmente precisa. Um mínimo para todo o workflow pode servir como padrão seguro, com acesso adicional concedido a um job específico somente para sua operação. As configurações da organização ou do repositório podem impor restrições adicionais; um workflow não pode conceder autoridade que a política negue.

Uma action pode acessar o token pelo contexto `github.token` mesmo que o workflow não o passe explicitamente como entrada. Portanto, revisar apenas os campos `with: token` visíveis não é suficiente. Considere todas as actions e todos os scripts executados no job, pois eles podem conseguir usar o token do job. Mantenha código de terceiros não confiável fora dos jobs com permissão de gravação e fixe e revise as actions de acordo com a política de cadeia de suprimentos do repositório.

### Escolher entre GITHUB_TOKEN e um PAT

Prefira `GITHUB_TOKEN` para operações no repositório atual quando suas permissões forem suficientes para a tarefa. Seu escopo no nível do job e sua integração com o workflow reduzem a necessidade de criar e alternar manualmente uma credencial armazenada. Use um token de instalação do GitHub App ou um PAT somente quando uma operação específica necessária ou um projeto entre repositórios exigir acesso mais amplo do que o token integrado pode fornecer. Conceda a essa credencial acesso apenas aos repositórios e permissões necessários, armazene-a como segredo e planeje sua alternância e revogação.

Um PAT não é simplesmente uma versão mais forte de `GITHUB_TOKEN`. É uma credencial diferente, com outro titular, duração e modelo de permissões. Um PAT pode ter autoridade vinculada a um usuário e permanecer válido fora da execução, então sua divulgação acidental pode ter um impacto maior. Se um workflow precisar acessar outro repositório, avalie um token de instalação do GitHub App ou um PAT de granularidade fina e escopo restrito, de acordo com a política da organização. Não amplie as permissões de todos os jobs do workflow apenas para acomodar uma integração.

## Como funciona na prática

O verificador de documentação lê arquivos rastreados. O rotulador lê metadados do repositório e atualiza uma issue. A equipe concede acesso somente de leitura ao conteúdo no nível do workflow e, em seguida, concede acesso de gravação a issues apenas ao job de rotulagem. O token é passado à GitHub CLI usando uma variável de ambiente, o que evita incluir o valor secreto no texto do comando.

```yaml
name: Repository maintenance
on:
  workflow_dispatch:
permissions:
  contents: read
jobs:
  check-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/check-links.sh
  label-issue:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      issues: write
    steps:
      - name: Add support label
        env:
          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: gh issue edit 42 --add-label triaged
```

As permissões no nível do workflow tornam o acesso padrão somente de leitura para o conteúdo. O mapa explícito do segundo job contém a autoridade adicional `issues: write` de que ele precisa; as permissões omitidas não ficam disponíveis para esse job. Em um workflow de produção, o número da issue deve vir de uma entrada de evento validada, em vez de um exemplo fixo. O exemplo usa um número fixo para deixar visível a decisão sobre permissões. A variável de ambiente `GH_TOKEN` é consumida pela GitHub CLI, enquanto o valor secreto não é gravado no corpo do script.

A revisão parte da operação e segue em direção às permissões. O verificador precisa do conteúdo do repositório e não tem motivo para criar uma versão. O rotulador precisa de acesso de gravação a issues, mas não precisa modificar o conteúdo do repositório. Em seguida, a equipe verifica as políticas do repositório e da organização e inspeciona as actions executadas por cada job. Se um recurso futuro precisar publicar um pacote, adicione somente a permissão de pacote ao job de publicação. Não altere o padrão para jobs sem relação com isso.

Se uma solicitação não puder ser atendida com o token integrado, registre qual operação de API ou limite entre repositórios causa essa lacuna. Em seguida, escolha um GitHub App ou PAT aprovado, limite o acesso e as permissões dele aos repositórios necessários, armazene-o em um repositório de segredos e documente quem o alterna. Se uma credencial vazar, revogue-a ou alterne-a prontamente e inspecione os logs e artefatos do workflow. Mesmo um token integrado de curta duração exige cuidado durante sua execução.

### Comparação de credenciais

| Credencial | Identidade e escopo | Opção típica |
|---|---|---|
| `GITHUB_TOKEN` | Token do aplicativo GitHub Actions para o contexto do repositório do workflow, com permissões configuradas para o job | Operações rotineiras no repositório do workflow |
| Token de instalação do GitHub App | Identidade do aplicativo com limites de instalação e permissões | Automação gerenciada que exige repositórios ou integrações selecionados |
| Token de acesso pessoal | Credencial vinculada a um usuário, com acesso configurado à conta ou aos repositórios | Uma operação específica para a qual as alternativas aprovadas não sejam adequadas |

### Diagnóstico guiado: separar a autoridade de token dos dois jobs

O verificador de links e o classificador de issues compartilham um workflow, mas isso não significa que precisem das mesmas permissões de token. O verificador lê arquivos rastreados e pode usar a permissão contents read definida no workflow. O classificador precisa de issues write para adicionar seu rótulo; não precisa de contents write. Revise o mapeamento efetivo no nível do workflow e do job, pois um mapeamento de permissões no nível do job altera o que ele recebe e as permissões omitidas passam a none.

Inspecione também o código executado em cada job, não apenas os campos de token visíveis. Uma action pode acessar github.token mesmo quando o workflow não o transmite por with. Se uma action não confiável executar no job do classificador com capacidade de gravação, o acesso dela ao token do job faz parte do risco. Separe os jobs ou mova a action não confiável para um job somente de leitura antes de ampliar permissões.

:::predict Evidência: check-docs apenas lê arquivos rastreados, enquanto label-issue precisa adicionar um rótulo a uma issue. No momento, o workflow concede contents: write e issues: write aos dois jobs. Qual alteração de permissão corresponde ao trabalho descrito?
Defina uma base contents somente de leitura para o workflow e depois conceda issues: write apenas a label-issue. O verificador não precisa de permissão de gravação, e o classificador não precisa de contents: write. Revise cada action no job com capacidade de gravação, pois ela pode acessar github.token pelo contexto.
:::

:::warning Armadilhas comuns
- **Presumir que todos os jobs precisam do mesmo acesso.** Defina uma linha de base somente de leitura e conceda acesso adicional apenas ao job que realiza uma gravação.
- **Usar `write-all` para resolver um erro de permissão.** Identifique a operação de API que falhou e conceda a permissão específica correspondente.
- **Acreditar que uma action não pode ver o token a menos que ele seja passado explicitamente.** As actions podem acessar `github.token`; trate cada action do job como parte do limite de confiança do token.
- **Usar um PAT para tarefas comuns no mesmo repositório.** Comece com `GITHUB_TOKEN` e configure a permissão mínima necessária.
- **Tratar um PAT como um token limitado à execução.** Ele tem ciclo de vida, titular, escopo e necessidades de revogação próprios.
- **Presumir que o YAML do workflow substitui a política corporativa.** As configurações da organização e do repositório podem restringir as permissões disponíveis para as execuções.
:::

:::exam-lens Foco do exame
- Explique que `GITHUB_TOKEN` é fornecido para operações do workflow e permite configurar permissões.
- Identifique os mapas de permissões no nível do workflow e do job, incluindo o efeito das permissões omitidas.
- Associe uma operação de API à sua permissão mínima, como `issues: write` para alterações em issues.
- Diferencie o token do aplicativo Actions de um PAT vinculado a um usuário e reconheça o risco do ciclo de vida da credencial.
- Lembre-se de que as actions podem acessar o token pelo contexto mesmo sem uma entrada explícita.
:::

## Resumo

- Use o `GITHUB_TOKEN` da execução para operações rotineiras no repositório quando o escopo dele for suficiente.
- Defina permissões explícitas e conceda aos jobs apenas o que suas operações exigem.
- Audite todas as actions de um job, pois o token pode estar disponível pelo contexto.
- Um PAT é vinculado a um usuário e gerenciado separadamente, então reserve-o para necessidades justificadas.
- Respeite as políticas da organização e do repositório que restringem ainda mais o acesso ao token do workflow.
