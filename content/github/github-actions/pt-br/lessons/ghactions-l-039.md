---
id: ghactions-l-039
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-7
lang: pt-br
title: Defina uma política de ações que corresponda ao limite de confiança
summary: Restrinja quais ações podem ser executadas e, em seguida, torne explícito e passível de revisão o processo de exceção.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
  title: Managing GitHub Actions settings for a repository (GitHub)
  checked: '2026-12-13'
  expect:
  - require actions to be pinned to a full-length commit sha
  - limit the actions and reusable workflows a workflow can run
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization (GitHub)
  checked: '2026-12-13'
  expect:
  - limit the actions and reusable workflows a workflow can run
  - require actions to be pinned to a full-length commit sha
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
Uma empresa de serviços de saúde encontra uma ação de terceiros desconhecida em uma solicitação de pull de um repositório de equipe. A ação solicita um token com permissão de gravação e não tem um responsável documentado. A equipe da plataforma precisa manter a automação aprovada disponível e, ao mesmo tempo, impedir que ações não revisadas sejam executadas em toda a organização.
:::

## O que você precisa saber

### Escopo e herança da política

As configurações de política do GitHub Actions controlam quais ações e fluxos de trabalho reutilizáveis as pessoas podem usar. Uma organização pode definir uma política para seus repositórios, e um repositório pode ter suas próprias configurações dentro dos limites impostos pelos níveis superiores. As configurações da empresa também podem estabelecer um limite mais amplo. O que importa é a configuração efetiva: um administrador de repositório não pode usar uma lista de permissões local para sobrepor uma política mais restritiva da organização. Quando um fluxo de trabalho falha antes da primeira etapa porque uma ação não é permitida, verifique as configurações aplicáveis da empresa e da organização antes de alterar o YAML.

As opções gerais têm consequências diferentes para a confiança. Permitir todas as ações dá aos autores mais flexibilidade, mas cada autor de fluxo de trabalho passa a ser responsável por avaliar novas dependências. Permitir ações criadas pelo GitHub restringe o conjunto de origens, mas não significa que toda ação de cada categoria permitida seja apropriada para todos os trabalhos. Uma política de ações selecionadas oferece uma lista mais restrita. Ela pode permitir ações de proprietários específicos, repositórios selecionados ou tags e branches selecionadas, dependendo do padrão da política. Esses padrões devem corresponder a uma decisão real de revisão, e não a um curinga conveniente que torne a política sem sentido.

O GitHub também oferece uma configuração que exige que as ações sejam fixadas em um SHA de commit completo. Uma tag como `v4` é legível e conveniente, mas seu destino pode mudar. Um SHA de commit completo identifica uma revisão específica. Fixar a referência torna estável a referência ao código; isso não certifica que o código seja seguro. Revise o código-fonte, o mantenedor, as permissões, o histórico de versões e o comportamento da ação antes de aprovar o SHA. Repita essa revisão quando atualizá-lo deliberadamente.

### Criadores não verificados e evidências de revisão

Um indicador de verificação do criador ou publicador é um sinal sobre a identidade. Ele não substitui a revisão de código, as verificações de proveniência nem a avaliação do que uma ação pode acessar. Por outro lado, uma ação sem selo de verificação não é automaticamente maliciosa. Se a política organizacional permitir, um responsável pode documentar por que ela é necessária, inspecionar o código-fonte e as dependências, verificar a revisão exata e registrar um revisor identificado. A questão essencial é se a organização tem uma base explícita e auditável para confiar naquela versão exata da ação.

Trate as ações como dependências de software. Elas são executadas com as permissões, o ambiente e os dados de entrada disponíveis para o trabalho. Uma listagem no Marketplace é um meio de descoberta, não uma aprovação de segurança. Leia `action.yml` e a implementação, confirme se o repositório pertence ao mantenedor esperado e verifique se a ação passa valores não confiáveis para comandos do shell. Limite as permissões de `GITHUB_TOKEN` de forma independente. Mesmo uma ação confiável com permissões amplas pode causar danos desnecessários se for comprometida ou configurada incorretamente.

### Crie uma política que possa ser administrada

Uma política útil define um padrão, um responsável pela manutenção da lista de permissões, um registro de revisão e um processo de atualização. Mantenha o conjunto permitido pequeno o bastante para que os revisores consigam entendê-lo. Sempre que possível, use padrões exatos de repositório e referência. Se uma equipe precisar de uma nova ação, a solicitação deve identificar sua finalidade, o repositório de origem, a revisão selecionada, as permissões necessárias e uma alternativa. Assim, o responsável pela política pode adicionar uma exceção restrita, e um segundo revisor pode confirmar a origem e o SHA.

Uma abordagem que nega por padrão reduz surpresas, mas transfere trabalho para a governança. As equipes precisam de um caminho para solicitar dependências aprovadas e de tempo suficiente para atualizar os fluxos de trabalho. Se a política permitir todas as ações de uma organização selecionada, um repositório comprometido ou recém-publicado nessa organização poderá ampliar o conjunto confiável. O escopo deve corresponder à propriedade e à capacidade de revisão. As exceções à política devem ser removidas quando nenhum fluxo de trabalho precisar mais delas.

Uma política de ações é uma regra operacional, portanto precisa de um processo de exceção que possa ser seguido durante uma janela de mudança real. Defina se os repositórios podem usar todas as ações, somente ações de proprietários selecionados ou apenas um conjunto interno revisado. Considere os fluxos de trabalho reutilizáveis na mesma política, pois eles podem introduzir ações adicionais em uma execução. Se uma equipe solicitar uma exceção, peça o repositório, a referência exata da ação, a finalidade, o mantenedor e as evidências de revisão. Registre a decisão e uma data de revisão, em vez de conceder um curinga sem prazo definido. Antes da aplicação, certifique-se de que as equipes entendam o efeito da política nos fluxos de trabalho existentes e identifique as execuções bloqueadas pela interface do Actions. No nível do repositório, verifique se as configurações locais não contradizem a política da organização. Uma política útil é rigorosa o bastante para reduzir surpresas, mas clara o bastante para que os mantenedores atualizem as dependências sem contornar a governança. Reavalie a lista de permissões quando a propriedade ou as práticas de lançamento de uma ação mudarem.

## Como funciona na prática

Primeiro, uma equipe central de plataforma faz o inventário dos fluxos de trabalho e registra cada repositório e referência de ação externa. Ela compara a lista com a política da organização, verifica cada implementação e seleciona SHAs de commit completos aprovados. Em seguida, aplica uma política de ações selecionadas e comunica aos proprietários dos repositórios o caminho para solicitar ações. Para uma nova dependência, uma solicitação de pull inclui a finalidade e a referência exata da ação. O revisor verifica a origem e as permissões; então, o responsável pela política adiciona somente o padrão necessário.

Um fluxo de trabalho de repositório poderia conter:

```yaml
steps:
  - uses: actions/checkout@<reviewed-full-commit-sha>
    with:
      persist-credentials: false
```

O marcador representa um SHA de commit real, revisado e com 40 caracteres, e não um valor literal para colar. A equipe consulta a documentação atual do GitHub para verificar a sintaxe dos padrões de política e o comportamento exato da configuração da organização. Ela não infere um padrão a partir de um escopo de política diferente. Depois de alterar a política, executa um fluxo de trabalho representativo de pequena escala e inspeciona o registro de auditoria ou a página de configurações para confirmar que a política pretendida está efetiva.

Quando uma execução informa que uma ação está bloqueada, o responsável pelo incidente registra o repositório, o fluxo de trabalho, a referência da ação, o evento e o escopo da política. Se for uma dependência aprovada com uma tag desatualizada, atualize o fluxo de trabalho para usar o SHA revisado e teste-o. Se a ação for desconhecida, não amplie a política apenas para obter uma verificação verde. Encontre o responsável pelo fluxo de trabalho e determine se uma ação do GitHub compatível ou uma ação interna mantida pode atender à necessidade.

| Controle | O que restringe | O que não comprova |
|---|---|---|
| Lista de permissões de ações selecionadas | Quais origens ou referências os fluxos de trabalho podem invocar | Que o código permitido seja inofensivo |
| Requisito de SHA completo | Qual revisão imutável é referenciada | Que a revisão selecionada tenha sido revisada |
| Verificação do publicador | Um sinal sobre a identidade do publicador | Que a implementação siga o princípio do menor privilégio |
| Permissões do token do trabalho | Quais recursos o token do fluxo de trabalho pode alterar | Que o código da ação não tenha acesso a outros segredos expostos |

### Diagnóstico guiado: resolver uma action bloqueada no escopo que a controla

Um workflow bloqueado antes da primeira etapa pode estar sendo barrado pela política, e não falhando no código da action. Registre o repositório, workflow, evento, referência exata da action e erro; depois verifique as configurações de enterprise e organização antes de editar YAML. Uma lista de permissões no nível do repositório não pode substituir uma configuração superior mais restritiva. Se a action for desconhecida e solicitar um token com permissão de gravação, não amplie a política apenas para obter uma execução verde.

Para uma solicitação legítima de dependência, peça a finalidade, o repositório upstream, a revisão exata, as permissões e as evidências de revisão. Verifique a pessoa ou equipe proprietária e a origem, inspecione a implementação da action e seu acesso aos dados do job; depois peça à pessoa responsável pela política que adicione somente o padrão restrito necessário. Confira novamente a configuração efetiva e execute um workflow representativo. Remova a exceção quando nenhum workflow precisar dela.

:::predict Evidência: uma execução de repositório é bloqueada pela política da organização antes da primeira etapa. A pessoa responsável pela action não está documentada, o job do workflow tem permissão de gravação e uma pessoa mantenedora propõe permitir qualquer action de qualquer proprietário. A pessoa responsável pela política deve adicionar esse curinga?
Não. Primeiro verifique o escopo da política controladora e avalie a origem exata da action, sua pessoa ou equipe proprietária, revisão e permissões necessárias. Se aprovada, adicione uma exceção restrita para a dependência revisada e mantenha as permissões do token do job no mínimo necessário. Um curinga amplo permitiria origens sem relação sem estabelecer confiança.
:::

```oca-lab
{
  "id": "gha-039-action-policy-review",
  "type": "branch",
  "title": "Revise uma action bloqueada antes de conceder uma exceção",
  "prompt": "Solicitação sintética de política: uma action desconhecida é bloqueada antes da primeira etapa. A pessoa responsável não está clara, o workflow solicita um token com permissão de gravação e a política da plataforma permite apenas referências de actions revisadas. Escolha a etapa de revisão e depois a alteração de política.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O que deve acontecer antes de qualquer alteração na lista de permissões?",
      "choices": [
        {
          "label": "Verificar o repositório upstream e a revisão exatos, inspecionar o código e as permissões e registrar uma revisão com responsável identificado.",
          "verdict": "best",
          "outcome": "Isso estabelece qual código está sendo solicitado e de que acesso ele precisa.",
          "explain": "Uma action bloqueada não é motivo para confiar em uma origem desconhecida.",
          "next": "second"
        },
        {
          "label": "Permitir todas as actions de todos os proprietários para que o workflow possa executar.",
          "verdict": "avoid",
          "outcome": "Isso remove o limite de origem sem resolver as dúvidas de propriedade ou permissão.",
          "explain": "Revise a dependência exata e mantenha o escopo restrito."
        }
      ]
    },
    "second": {
      "prompt": "A action passou pela revisão e é necessária para este workflow. Qual resposta de política é adequada?",
      "choices": [
        {
          "label": "Remover a política da organização e deixar que as pessoas mantenedoras dos repositórios decidam independentemente.",
          "verdict": "avoid",
          "outcome": "Isso amplia a confiança para workflows e repositórios sem relação.",
          "explain": "Mantenha a política controladora."
        },
        {
          "label": "Peça à pessoa responsável pela política que adicione o padrão restrito da origem ou referência revisada e depois verifique as configurações efetivas.",
          "verdict": "best",
          "outcome": "Uma exceção restrita corresponde à dependência aprovada enquanto preserva o limite da política.",
          "explain": "Registre a decisão e a data da revisão."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Tratar um selo do Marketplace como aprovação.** Revise o código-fonte e a revisão exata, depois registre a decisão.
- **Permitir todas as ações para desbloquear um fluxo de trabalho.** Identifique a referência que falhou e conceda a exceção de política mais restrita que se justifique.
- **Presumir que um SHA completo significa código seguro.** Fixar a referência a torna estável; ainda é necessário avaliar o comportamento por meio de revisão humana ou automatizada.
- **Usar um curinga amplo de proprietário sem revisar a propriedade.** Confirme quem pode publicar dentro desse escopo e se a organização consegue revisar as alterações.
- **Esquecer os fluxos de trabalho reutilizáveis.** Inclua as origens dos fluxos de trabalho reutilizáveis no inventário e na análise da política, não apenas as ações individuais.
- **Alterar as configurações do repositório sem verificar a herança.** Determine se os controles da empresa ou da organização regem a configuração efetiva.
:::

:::exam-lens Foco no exame
- Escolha uma política de ações selecionadas quando uma organização precisar de uma lista explícita de origens permitidas.
- Explique o benefício de segurança e a limitação de fixar ações em SHAs de commit completos.
- Diferencie os sinais de identidade do publicador de uma revisão de segurança da implementação.
- Diagnostique uma ação bloqueada verificando o escopo efetivo da política e a origem referenciada.
:::

## Resumo

- As políticas de ações controlam as dependências permitidas nos escopos de empresa, organização e repositório.
- Listas de permissões restritas reduzem a exposição, mas exigem um processo de exceção mantido.
- SHAs de commit completos tornam as referências imutáveis, mas não inerentemente confiáveis.
- Revise o código-fonte, as permissões, o publicador e a revisão exata antes da aprovação.
- Mantenha os fluxos de trabalho reutilizáveis no mesmo inventário de dependências.
