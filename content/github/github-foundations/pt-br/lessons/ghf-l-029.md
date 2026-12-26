---
id: ghf-l-029
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.4
lang: pt-br
title: Proteja a visibilidade do repositório e as ramificações importantes
summary: Avalie os efeitos das alterações de visibilidade do repositório e combine requisitos de revisão com proteção de ramificações ou conjuntos
  de regras.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories
  checked: '2026-12-13'
  expect:
  - Public repositories are accessible to everyone
  - Private repositories are only accessible
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/managing-repository-settings/setting-repository-visibility
  title: Setting repository visibility
  checked: '2026-12-13'
  expect:
  - public forks
  - automatically unpublished
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
  title: About rulesets
  checked: '2026-12-13'
  expect:
  - all applicable rules are enforced
  - most restrictive version
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches
  title: About protected branches
  checked: '2026-12-13'
  expect:
  - passing status checks
  - linear commit history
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
Uma equipe de software para a área de saúde descobre que um repositório contendo um fixture de teste antigo está público, embora o fixture devesse ser de uso interno. O repositório também aceita pushes diretos para sua ramificação padrão, então os revisores não podem confiar nas verificações de pull request. A equipe precisa corrigir o acesso e estabelecer um processo de revisão sem presumir que uma única configuração resolva ambos os problemas.
:::

## O que você precisa saber

### A visibilidade controla quem pode ver o repositório

A visibilidade do repositório define quem pode acessá-lo. Repositórios públicos estão disponíveis para todos na internet. Repositórios privados são limitados ao proprietário, às pessoas que receberam acesso explicitamente e a determinados membros da organização. A visibilidade interna está disponível para repositórios pertencentes a uma conta empresarial no GitHub Enterprise Cloud e disponibiliza o repositório dentro da empresa, de acordo com suas regras.

Alterar a visibilidade exige uma análise de impacto. Tornar público um repositório privado expõe seu conteúdo e histórico a qualquer pessoa que possa acessar o GitHub. As pessoas podem criar forks, e o histórico e os logs de Actions se tornam públicos. Os conjuntos de regras de push são desativados quando um repositório muda de privado ou interno para público. As alterações de visibilidade apagam estrelas e observadores. Esses efeitos podem impactar o histórico operacional e os controles, mesmo que os próprios arquivos de origem sejam adequados para publicação.

Alterar um repositório público para privado não torna privados os forks públicos existentes. O GitHub separa esses forks e os coloca em uma nova rede. Dependendo do plano, alguns recursos podem deixar de estar disponíveis, e um site publicado no GitHub Pages pode ser despublicado. Se houver um domínio personalizado associado a esse site, o DNS deverá ser revisado antes da alteração de visibilidade para evitar o risco de apropriação do domínio. Por isso, uma solicitação de alteração deve identificar serviços conectados, forks, logs, configurações de segurança e propriedade do domínio.

A visibilidade não substitui o tratamento de segredos. Se uma credencial foi commitada em um repositório público, tornar o repositório privado não invalida a credencial nem remove cópias que já tenham sido obtidas. Revogue ou alterne os segredos expostos pelo sistema que os emitiu e, em seguida, avalie o histórico do repositório e as obrigações de resposta a incidentes. O controle de visibilidade do GitHub altera quem pode acessar o repositório atual; ele não pode desfazer acessos anteriores.

### As proteções de ramificação definem condições de merge e push

As regras de proteção de ramificações podem exigir um pull request, revisões, verificações de status, revisão de responsáveis pelo código, resolução de conversas, commits assinados, histórico linear ou sucesso na implantação. Também podem restringir pushes, force pushes e exclusões. Os requisitos selecionados devem abordar os riscos da equipe. Um pequeno repositório de documentação pode precisar de um processo de revisão diferente do de uma ramificação de lançamento de um serviço regulamentado.

A proteção clássica de ramificações tem uma regra correspondente e apenas uma regra de proteção de ramificação se aplica por vez. Os padrões podem corresponder a uma ramificação nomeada ou a um grupo de nomes de ramificações. Esse comportamento de regra única pode dificultar a compreensão de exceções e padrões sobrepostos. Durante uma revisão, inspecione o padrão correspondente e verifique quais ramificações ele realmente abrange. Uma regra para `release/*` não protege automaticamente `main`, a menos que o padrão também corresponda a essa ramificação.

Os conjuntos de regras oferecem uma coleção nomeada de regras e podem ter como alvo um repositório ou, nos planos compatíveis, vários repositórios de uma organização. Vários conjuntos de regras podem se aplicar a uma ramificação. Os conjuntos de regras e as regras de proteção de ramificações podem funcionar em conjunto. Os requisitos aplicáveis são agregados e, quando a mesma regra é configurada de maneiras diferentes, aplica-se a versão mais restritiva. Os conjuntos de regras também têm estados de aplicação, como ativo ou desativado, portanto não é necessário excluir um conjunto de regras existente para interromper temporariamente sua aplicação.

Essa agregação é útil para estabelecer padrões básicos em toda a organização e requisitos específicos por repositório. Também significa que os revisores precisam inspecionar o conjunto completo de regras aplicáveis. Analisar uma regra isoladamente pode deixar passar outra regra que acrescente uma quantidade mínima de revisões ou uma verificação de status. Os conjuntos de regras ativos ficam visíveis para pessoas com acesso de leitura, o que ajuda desenvolvedores e auditores a entender os controles aplicados a uma ramificação.

### A visibilidade e os controles de ramificação resolvem problemas diferentes

A visibilidade do repositório determina quem pode acessá-lo. Os controles de ramificação determinam quais alterações podem ser integradas às ramificações protegidas. Um repositório privado ainda pode aceitar pushes diretos inseguros de um colaborador autorizado. Um repositório público pode ter controles rigorosos de revisão, mas seu código-fonte continua público. Escolha cada controle de forma independente e, em seguida, verifique como eles interagem com planos, forks, Actions, Pages e políticas da organização.

## Como funciona na prática

No caso do repositório da área de saúde, o proprietário primeiro identifica se o fixture de teste contém dados regulamentados, segredos ou qualquer outro conteúdo que precise ser removido. A equipe preserva as evidências de acordo com seu processo de incidentes, alterna as credenciais expostas se necessário e revisa os forks ou artefatos publicados. Somente depois da decisão sobre a resposta ao incidente um proprietário altera a visibilidade. O proprietário verifica a configuração do Pages e do domínio personalizado e confirma a lista de acessos desejada após a alteração.

Em seguida, um administrador protege a ramificação padrão. O caminho nas configurações é **Configurações** do repositório e, em seguida, **Ramificações**, em **Código, planejamento e automação**. Uma regra de proteção de ramificação pode exigir pull requests, uma revisão e verificações de status bem-sucedidas de CI. Os nomes das verificações devem corresponder a tarefas obrigatórias estáveis. Se a equipe tiver vários repositórios com o mesmo padrão básico, um conjunto de regras da organização poderá aplicar os requisitos comuns, enquanto um controle no nível do repositório acrescenta um requisito para um caminho de código confidencial.

```text
Target: main
Require pull request before merging: yes
Required approvals: 2
Require status checks: test, security-scan
Require conversation resolution: yes
Allow force pushes: no
Allow deletions: no

Review before save:
- Do the required check names exist on pull requests?
- Can the right reviewers satisfy the approval rule?
- Do any active rulesets add stricter requirements?
```

Os valores acima são um exemplo de política, não padrões universais. A equipe deve verificar o que é compatível com seu plano e testar a regra com um pull request de baixo risco. Deve verificar se as verificações esperadas aparecem, se a ausência de uma verificação bloqueia o merge e se uma alteração em conformidade pode ser integrada. Para um conjunto de regras, inspecione o alvo, o estado de aplicação, os atores com permissão de bypass e os conjuntos de regras sobrepostos. Para a proteção de ramificações, confirme o padrão de ramificação correspondente e a única regra aplicável.

| Controle | Finalidade principal | O que revisar antes de alterar |
|---|---|---|
| Visibilidade pública, privada ou interna | Definir quem pode acessar o conteúdo do repositório | Forks, Pages, domínio personalizado, logs de Actions, disponibilidade de recursos e exposição de dados |
| Regra de proteção de ramificação | Exigir condições para pushes ou merges nas ramificações correspondentes | Correspondência do padrão, verificações de status, requisitos de revisão, comportamento de bypass e compatibilidade com o plano |
| Conjunto de regras do repositório | Aplicar um conjunto nomeado de regras aos alvos do repositório | Seleção do alvo, estado de aplicação, lista de bypass e outras regras aplicáveis |
| Conjunto de regras da organização | Aplicar um padrão básico aos repositórios selecionados | Seleção de repositórios e interações com regras no nível do repositório |

:::predict Evidência: um repositório público contém um conjunto interno de testes e permite envios diretos para `main`; seu proprietário confirmou que o conjunto não deveria ser público. Quais dois controles distintos a equipe precisa tratar, e o que uma simples mudança de visibilidade não pode corrigir?
Resposta: siga o processo de resposta a incidentes para o conjunto exposto e altere a visibilidade do repositório após avaliar o impacto; depois proteja `main` com regras de pull request e verificações obrigatórias. A visibilidade não revoga uma credencial registrada em commit nem apaga cópias já obtidas.
:::

```oca-lab
{
  "id": "ghf-l-029-repository-boundary",
  "type": "branch",
  "title": "Corrigir a exposição do repositório e os controles de revisão",
  "prompt": "Use as evidências sintéticas do repositório para separar o controle de público do controle de alterações na branch.",
  "start": "exposure",
  "nodes": {
    "exposure": {
      "prompt": "O repositório público contém um conjunto interno de testes. O proprietário confirma que ele não deveria ter acesso público. O que deve acontecer antes e durante a correção de visibilidade?",
      "choices": [
        {
          "label": "Torne o repositório privado imediatamente e encerre o incidente porque o conjunto deixou de aparecer na página principal do repositório.",
          "verdict": "avoid",
          "outcome": "Forks, dados copiados, credenciais e serviços conectados podem continuar sem revisão.",
          "explain": "Mudanças de visibilidade exigem análise de impacto e não desfazem o acesso anterior."
        },
        {
          "label": "Preserve as evidências conforme o processo de incidente, avalie a exposição do conjunto e do histórico, depois peça a um proprietário que altere a visibilidade e revise forks, logs, Pages e credenciais afetadas.",
          "verdict": "best",
          "outcome": "A equipe trata a exposição passada e o público atual como partes separadas do incidente.",
          "explain": "Uma mudança de visibilidade limita o acesso futuro ao repositório, mas não desfaz o acesso anterior nem revoga credenciais.",
          "next": "branch-control"
        }
      ]
    },
    "branch-control": {
      "prompt": "Depois da resposta à exposição, `main` ainda aceita envios diretos e a equipe quer validação de CI antes da mesclagem. Qual controle atende a esse segundo problema?",
      "choices": [
        {
          "label": "Adicione uma regra de proteção de branch ou um ruleset aplicável que exija pull requests, revisão e verificações estáveis de CI, depois teste alterações bloqueadas e compatíveis.",
          "verdict": "best",
          "outcome": "A branch padrão ganha um processo explícito de revisão e validação.",
          "explain": "Os controles de branch regem as alterações que chegam a uma branch; a visibilidade do repositório rege quem pode acessar o conteúdo."
        },
        {
          "label": "Mantenha a branch aberta e torne o repositório privado, pois a visibilidade privada impede envios diretos inseguros.",
          "verdict": "avoid",
          "outcome": "Pessoas com permissão de escrita ainda podem enviar alterações sem as condições de revisão pretendidas.",
          "explain": "Visibilidade e proteção de branch resolvem problemas diferentes."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tratar uma configuração privada como forma de desfazer a exposição pública.** Alterne as credenciais e avalie separadamente as cópias, os forks, os logs e as obrigações relacionadas ao incidente.
- **Alterar a visibilidade sem verificar o Pages ou o DNS.** Revise o site publicado e o domínio personalizado antes de fazer a alteração.
- **Presumir que os forks públicos se tornarão privados junto com o repositório de origem.** Os forks públicos existentes continuam públicos e são separados em uma nova rede.
- **Proteger `main` com um padrão que não corresponde a ela.** Teste o padrão com os nomes exatos das ramificações em uso.
- **Inspecionar apenas um dos vários conjuntos de regras aplicáveis.** Avalie em conjunto todas as regras ativas e a proteção de ramificações, pois os requisitos são agregados.
- **Exigir uma verificação de status que nunca é informada.** Confirme se o nome da verificação aparece em um pull request de teste antes de aplicar a regra.
:::

:::exam-lens Foco no exame
- Explicar a visibilidade pública, privada e interna de repositórios empresariais.
- Reconhecer as consequências operacionais de alterar a visibilidade em qualquer direção.
- Selecionar requisitos de ramificação, como revisões, verificações, histórico linear ou commits assinados, para um fluxo de trabalho especificado.
- Distinguir a única regra de proteção de ramificação aplicável dos conjuntos de regras em camadas.
- Avaliar o efeito combinado de todas as regras que têm como alvo uma ramificação protegida.
:::

## Resumo

- A visibilidade determina quem pode acessar o conteúdo do repositório e tem efeitos subsequentes.
- Uma alteração de visibilidade não revoga uma credencial vazada nem torna privados os forks públicos.
- As proteções de ramificação impõem condições de merge e push às ramificações correspondentes.
- Vários conjuntos de regras podem ser aplicados em conjunto com a proteção de ramificações, e a regra duplicada mais restritiva prevalece.
- Como parte da revisão de alterações, verifique padrões, verificações, permissões de bypass, Pages, forks e compatibilidade com o plano.
