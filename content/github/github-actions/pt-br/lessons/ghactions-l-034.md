---
id: ghactions-l-034
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-2
lang: pt-br
title: Avaliar actions do Marketplace antes da adoção
summary: Avalie a origem, a manutenção, as permissões e a referência de lançamento de uma action antes de permiti-la em um workflow.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - significant risk in sourcing actions from third-party repositories
  - always audit the source code
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - use a commit's full SHA value
  - verify it is from the action's repository
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Actions require a metadata file
  - The preferred format is action.yml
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
Uma equipe de plataforma está padronizando workflows de lançamento em quarenta repositórios. Uma action do Marketplace promete assinar artefatos, mas a equipe ainda não usou esse publicador. A action solicita um token do repositório e executa código no mesmo runner que processa os arquivos de lançamento. A equipe precisa de uma decisão de revisão reproduzível antes de aprovar a adoção em larga escala.
:::

## O que você precisa saber

### Uma listagem do Marketplace é um ponto de descoberta

O GitHub Marketplace ajuda os usuários a encontrar actions, mas uma listagem não é uma certificação de segurança. Um selo de criador verificado pode ajudar a confirmar a identidade do publicador, mas não prova que todos os lançamentos são seguros, que a action é mantida ou que seu código trata secrets corretamente. Revise o repositório vinculado e a revisão exata do código que um workflow executará.

Comece pela procedência. Confirme o proprietário do repositório, o local do código-fonte, os responsáveis pela manutenção, o histórico de lançamentos e se a referência do lançamento aponta para o repositório esperado, e não para um fork. Leia o arquivo de metadados para entender o tipo da action, as entradas, as saídas e o runtime. Para actions personalizadas, o GitHub exige metadados em `action.yml` ou `action.yaml`; os metadados descrevem a execução da action. Eles não comprovam que a implementação é segura, portanto inspecione também o caminho do código.

### Entenda o que a action pode acessar

Uma action é executada como parte de um job de workflow e pode interagir com o workspace, as variáveis de ambiente, as credenciais e outras etapas do job. Uma action comprometida pode expor secrets ou usar o token do job para fazer alterações no repositório. Revise o que a action lê e grava, quais hosts contata, se registra valores de entrada e se baixa código adicional dinamicamente. Preste atenção especial às actions executadas antes ou depois de uma etapa que coloca material confidencial no workspace.

As permissões são um controle do workflow. Especifique as permissões `GITHUB_TOKEN` mínimas para o job ou workflow e não presuma que uma marca confiável precisa de amplo acesso de gravação. Se uma action precisa apenas ler o conteúdo do repositório, ela não deve receber permissões para publicar pacotes nem para administrar o repositório. Separe as implantações confidenciais em um job com apenas as actions e os secrets necessários para esse job.

### Selecione uma referência que corresponda à revisão

Uma referência de branch ou tag pode mudar. Um SHA de commit completo fixa um workflow em um objeto Git exato, assim o código não muda apenas porque uma tag foi redirecionada. Verifique se o SHA pertence ao repositório pretendido da action e corresponde ao lançamento que você inspecionou. Um SHA abreviado não é suficiente para esse fim.

Fixar um SHA também tem um custo de manutenção. Ele não avança automaticamente para correções posteriores, portanto atribua a alguém a responsabilidade de monitorar avisos e atualizar deliberadamente o SHA revisado. O GitHub informa que os alertas do Dependabot para GitHub Actions vulneráveis dependem de referências de versão semântica, então as equipes devem ponderar os processos de detecção e atualização ao escolher referências. Quando disponível, um arquivo de bloqueio de dependências do workflow pode registrar os commits exatos das actions, verificar a identidade da origem e abranger dependências transitivas de actions. Siga o controle de dependências aprovado pela organização.

### Política do Marketplace e confiança contínua

As organizações podem restringir quais actions são permitidas. Um processo de revisão pode permitir repositórios ou publicadores específicos, exigir aprovação para actions não verificadas e bloquear actions que não atendam à política. A política deve estar alinhada a um inventário das actions realmente usadas. Não confunda inclusão na lista de permissões com revisão do código-fonte: uma action permitida pode mudar posteriormente se a referência do workflow for móvel, e um lançamento confiável ainda pode ter comportamento inseguro.

A confiança não é permanente. Monitore o repositório da action em busca de avisos de segurança, lançamentos, mudanças de propriedade e atualizações de dependências. Estabeleça um plano de resposta para retirar uma action ou atualizar sua revisão fixada. Para actions amplamente reutilizadas, centralize a referência revisada em um workflow reutilizável ou em um catálogo interno controlado, garantindo que o próprio componente central tenha um responsável claro e um processo de atualização definido.

Uma listagem do Marketplace é um ponto de partida para avaliação, não uma prova de que uma action é segura para determinado repositório. Leia os metadados e o código-fonte, identifique o responsável pela manutenção e verifique se os lançamentos e os relatórios de segurança são tratados de modo consistente. Inspecione as entradas, o acesso à rede, os scripts e as permissões solicitadas pela action. Uma action é executada dentro de um job de workflow e pode interagir com o token e os arquivos disponíveis para esse job, portanto coloque-a em um job com apenas o acesso necessário. Prefira um SHA de commit completo quando o workflow exigir uma implementação revisada e fixa. Uma tag de versão é mais fácil de ler, mas pode mudar, então a equipe precisa de uma política de atualização e verificação. Para uma etapa crítica de implantação, mantenha o registro da revisão e teste primeiro uma atualização em um workflow de menor risco. Reavalie a action quando houver mudanças de propriedade, do processo de lançamento, do conjunto de dependências ou das permissões necessárias. Assim, a adoção se torna uma decisão contínua sobre a cadeia de suprimentos, em vez de uma escolha pontual de catálogo.

## Como funciona na prática

Para a action de assinatura proposta, a equipe de plataforma primeiro lê a descrição no Marketplace e acessa o repositório do código-fonte pelo link. A equipe verifica se a tag de lançamento e o commit existem nesse repositório, inspeciona os metadados e a implementação e faz testes sem credenciais de produção. Também verifica se a action contata apenas os endpoints esperados e se gera logs que possam revelar material de assinatura. Em seguida, decide as permissões exatas e as entradas que o workflow deve fornecer.

Uma referência de workflow deve usar o SHA completo revisado, por exemplo:

```yaml
permissions:
  contents: read
jobs:
  sign:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@8f4b7f84864484a7bf31766abe9204da3cbe65b3
      - uses: acme-artifacts/signer@0123456789abcdef0123456789abcdef01234567
        with:
          input-directory: dist
```

O SHA exibido para o assinador hipotético ilustra o formato de comprimento completo, não uma recomendação real de fabricante. Antes da adoção, substitua-o apenas por um commit verificado do repositório pretendido. O exemplo concede uma permissão OIDC para mostrar que as permissões são específicas do job, mas um projeto real de assinatura deve solicitar apenas os recursos exigidos pelo mecanismo de assinatura. Uma política de workflow também deve restringir quais repositórios podem chamar a action.

O registro da revisão deve identificar o repositório da action, o commit revisado, as notas de lançamento, as entradas, as permissões, o comportamento da rede e o responsável pelas atualizações. Teste os caminhos de falha e cancelamento. Confirme que a saída de depuração não imprime tokens nem cargas úteis assinadas. Valide o comportamento em um repositório descartável com credenciais que não sejam de produção e, em seguida, peça ao responsável pela segurança que aprove a entrada da política. Se o publicador da action mudar de proprietário ou a revisão fixada receber um aviso relevante, suspenda o uso até que uma nova revisão seja feita.

### Compare sinais de confiança

| Sinal ou controle | O que oferece | O que não comprova |
|---|---|---|
| Selo de criador verificado | Sinal de identidade do publicador fornecido pelo GitHub | Implementação segura ou lançamentos futuros seguros |
| Popularidade no Marketplace | Evidência de que usuários descobriram ou adotaram a action | Qualidade do código, compromisso com a manutenção ou ausência de comprometimento |
| Tag de lançamento | Seleção de lançamento legível para humanos | Identidade imutável do código, se a tag puder mudar |
| SHA de commit completo | Seleção de revisão exata, quando verificada em relação ao repositório do código-fonte | Atualizações de segurança automáticas ou revisão de downloads transitivos |
| Auditoria do código-fonte | Revisão do comportamento em uma revisão escolhida | Comportamento futuro, caso o workflow use outra referência posteriormente |
| Política de permissões da organização | Limita quais actions podem ser executadas | Garantia de que todas as actions permitidas continuarão seguras |

:::predict Evidência: o anúncio da action de assinatura tem o selo de criador verificado, mas a referência do workflow é uma tag móvel e o job da action tem `contents: write`; o código revisado só precisa de leitura do repositório e OIDC. O que a equipe de plataforma deve mudar antes da adoção?
Resposta: verifique e fixe o SHA completo do commit inspecionado, reduza as permissões às capacidades necessárias para o fluxo de assinatura e atribua uma pessoa responsável por futuras atualizações. O selo não comprova a segurança da implementação.
:::

```oca-lab
{
  "id": "ghactions-l-034-action-review",
  "type": "branch",
  "title": "Revise uma action antes do uso amplo",
  "prompt": "Use as evidências sintéticas do repositório e do workflow para decidir se a action está pronta para a política da organização.",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "O anúncio no Marketplace é popular e mostra um criador verificado, mas o repositório do código-fonte tem um proprietário diferente daquele indicado na referência do workflow. O job proposto também tem `contents: write`. O que as pessoas revisoras devem fazer?",
      "choices": [
        {
          "label": "Pausar a adoção, verificar o repositório pretendido e a origem exata da release, inspecionar o comportamento da implementação e reduzir as permissões ao necessário e revisado.",
          "verdict": "best",
          "outcome": "A equipe resolve as questões de procedência e autoridade antes de conceder confiança.",
          "explain": "Sinais do Marketplace não substituem a revisão do código-fonte e das permissões.",
          "next": "reference"
        },
        {
          "label": "Permitir a action em todos os repositórios porque popularidade e selo comprovam que o código é seguro.",
          "verdict": "avoid",
          "outcome": "Uma política ampla é concedida sem estabelecer a identidade do código executado.",
          "explain": "Nem popularidade nem um selo de criador verificado certificam a implementação."
        }
      ]
    },
    "reference": {
      "prompt": "O publicador confirma o repositório pretendido e a equipe revisou o commit `0123456789abcdef0123456789abcdef01234567`. Como o workflow de release deve referenciá-lo e mantê-lo?",
      "choices": [
        {
          "label": "Substituir o SHA por uma tag principal móvel e presumir que ela continuará idêntica ao código revisado.",
          "verdict": "avoid",
          "outcome": "O workflow pode executar código diferente da revisão aprovada.",
          "explain": "Tags podem mudar; verifique cada atualização em relação ao código-fonte e à política."
        },
        {
          "label": "Use o SHA completo de commit verificado e atribua a alguém a responsabilidade de monitorar avisos e revisar atualizações deliberadas.",
          "verdict": "best",
          "outcome": "O workflow seleciona a revisão aprovada enquanto mantém um processo de atualização.",
          "explain": "Um SHA fixo é estável, mas não recebe automaticamente correções posteriores."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar a presença no Marketplace como endosso.** Acesse o código-fonte pelo link e revise você mesmo a implementação e as permissões.
- **Confiar no selo de verificação como se fosse uma auditoria do código.** Use-o como um sinal de identidade e, em seguida, inspecione o repositório, o lançamento e o comportamento.
- **Fixar o SHA de um fork sem verificar.** Confirme se o commit pertence ao repositório de origem pretendido e corresponde ao lançamento revisado.
- **Usar um SHA completo e esquecer as atualizações.** Atribua a alguém a responsabilidade de acompanhar avisos e atualizar as referências fixadas por meio de uma alteração revisada.
- **Conceder permissões amplas ao token para simplificar a configuração.** Determine o conjunto mínimo de permissões e isole os jobs que precisam de acesso confidencial.
- **Permitir uma action e ignorar suas dependências.** Inspecione os downloads em runtime e os componentes transitivos ou use um controle que bloqueie e verifique essas dependências.
:::

:::exam-lens Foco no exame
- Diferencie um sinal de identidade de evidências sobre o comportamento da implementação.
- Explique por que actions de terceiros podem acessar o contexto e as credenciais do job.
- Escolha um SHA completo e verificado na origem quando for necessária uma referência imutável.
- Identifique a responsabilidade de atualização e acompanhamento de avisos criada ao fixar uma referência.
- Aplique as políticas da organização para actions junto com a revisão do código, das permissões e da manutenção.
:::

## Resumo

- Uma listagem do Marketplace ajuda a localizar uma action, mas não certifica sua segurança.
- Revise o repositório, os metadados, a implementação, as práticas de lançamento e as permissões.
- Código de terceiros pode afetar o workspace e as credenciais do job, portanto minimize o acesso.
- Um SHA de commit completo seleciona uma revisão exata já revisada, quando verificado em relação ao repositório correto.
- Fixar uma referência exige manutenção deliberada para que as correções de segurança sejam adotadas.
- Combine revisão do código-fonte, privilégio mínimo, controles de política e responsabilidade contínua.
