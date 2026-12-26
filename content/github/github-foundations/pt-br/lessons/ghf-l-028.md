---
id: ghf-l-028
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.3
lang: pt-br
title: Governar identidades gerenciadas e políticas do Copilot
summary: Escolha Enterprise Managed Users quando os limites de identidade exigirem isso e acompanhe como as políticas do Copilot da empresa e
  da organização se combinam.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/enterprise-fundamentals/choose-an-enterprise-type
  title: Choosing an enterprise type for GitHub Enterprise Cloud
  checked: '2026-12-13'
  expect:
  - Enterprise Managed Users
  - personal accounts
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts
  title: Abilities and restrictions of managed user accounts
  checked: '2026-12-13'
  expect:
  - identity provider
  - private and internal repositories
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization
  checked: '2026-12-13'
  expect:
  - cannot override
  - organization owners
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
Um banco regional está transferindo equipes de engenharia para o GitHub Enterprise Cloud. A equipe de identidade exige contas controladas pela empresa, enquanto duas equipes ainda contribuem para projetos públicos de código aberto. Separadamente, a segurança quer habilitar recursos do Copilot para um grupo piloto sem permitir que uma configuração da organização enfraqueça uma decisão da empresa.
:::

## O que você precisa saber

### Enterprise Managed Users define um limite de identidade

Enterprise Managed Users (EMU) permite que uma empresa gerencie contas de membros por meio de um provedor de identidade (IdP). O provedor de identidade controla o ciclo de vida e a autenticação dos usuários. Esse modelo é adequado para organizações que precisam de identidades governadas centralmente e querem que a associação à empresa defina onde essas identidades podem contribuir.

As contas gerenciadas têm restrições significativas. Elas podem contribuir para repositórios privados e internos dentro da empresa e para seus próprios repositórios privados. Elas têm acesso somente leitura à comunidade mais ampla do GitHub. Não podem ser convidadas para organizações ou repositórios fora da empresa. Também não podem criar repositórios públicos, gists ou sites do GitHub Pages visíveis externamente. Essas restrições afetam os planos de colaboração, não apenas o acesso.

Portanto, o requisito de contribuição pública é um ponto de verificação do projeto. Uma conta gerenciada não pode simplesmente receber acesso a um repositório público sem relação com a empresa. Um desenvolvedor que precise tanto do trabalho gerenciado pela empresa quanto da colaboração externa talvez precise de uma conta pessoal separada, com procedimentos claros para alternar entre contas e lidar com dados. A escolha do tipo de empresa também tem implicações de migração. Uma empresa existente que usa contas pessoais não pode ser convertida para EMU no mesmo local; adotar EMU exige uma nova conta empresarial e planejamento de migração.

EMU não significa que todas as configurações da empresa sejam automaticamente seguras. Os proprietários da empresa ainda configuram identidade, associação à organização, visibilidade dos repositórios e políticas de acesso. Avalie o modelo de colaboração pretendido antes de selecionar esse tipo de conta. Uma restrição pode evitar uma divulgação acidental, mas também pode bloquear um fluxo de trabalho legítimo se as equipes dependerem de repositórios públicos, bifurcações externas ou participação na comunidade.

### A política do Copilot tem uma camada empresarial e outra organizacional

A disponibilidade do GitHub Copilot pode ser governada nos níveis da empresa e da organização. Os proprietários da organização podem configurar políticas e recursos para sua organização quando o plano oferece suporte à administração da organização. No entanto, uma organização não pode substituir uma política específica selecionada pelo proprietário da empresa. Se a empresa exigir que um recurso esteja habilitado, desabilitado ou habilitado somente para organizações selecionadas, um controle de nível inferior da organização não poderá contradizer essa escolha.

Essa hierarquia é importante ao solucionar problemas. Se uma opção do Copilot estiver indisponível nas configurações da organização, primeiro determine se uma política empresarial está controlando essa opção. Em seguida, verifique o plano da organização, as licenças atribuídas e a política no nível da organização. Uma configuração visível em um nível não significa necessariamente que esse nível tenha autoridade para alterar o resultado efetivo.

O escopo da política também varia conforme o recurso. As páginas de política da organização do GitHub diferenciam a disponibilidade de recursos e a disponibilidade de modelos. Uma política de recursos controla se usuários licenciados elegíveis podem usar o recurso. Os controles de modelos determinam quais modelos estão disponíveis. Para o Copilot na nuvem, o acesso aos repositórios pode limitar ainda mais quais repositórios são incluídos. Uma equipe pode ter uma licença, enquanto o acesso a um recurso ou repositório específico continua restrito pela política.

### Separe as questões de identidade, licença e autorização

Quando um usuário relata que um fluxo de trabalho está bloqueado, classifique o controle antes de alterá-lo. A autenticação responde quem é a pessoa. EMU vincula o ciclo de vida dessa identidade a um IdP. O licenciamento determina se o usuário recebeu um produto Copilot elegível. As políticas da empresa e da organização determinam quais recursos estão habilitados. A permissão do repositório controla se o usuário pode ler ou gravar no repositório de destino. Esses controles respondem a perguntas diferentes e não substituem uns aos outros.

Por exemplo, conceder acesso de gravação a um repositório não concede uma licença do Copilot. Atribuir uma licença não disponibiliza um recurso desabilitado pela empresa. Habilitar um recurso do Copilot não amplia as permissões do usuário no repositório. Manter essas verificações separadas evita que um administrador amplie o acesso para resolver um problema causado por uma política de nível superior.

## Como funciona na prática

O banco documenta duas populações antes da implementação: funcionários que trabalham somente em repositórios da empresa e responsáveis pela manutenção que contribuem para projetos públicos. A equipe de identidade confirma se a segunda população pode usar contas pessoais separadas segundo um processo aprovado. Se a contribuição pública precisar usar a mesma identidade gerenciada, EMU não atende a esse requisito. A decisão de arquitetura é registrada antes do provisionamento das contas.

Para o Copilot, o administrador começa pela política empresarial e registra a decisão efetiva para o recurso piloto. Em seguida, o proprietário da organização verifica a página de políticas da organização e confirma que ela é consistente com a escolha da empresa. A equipe verifica se os usuários piloto pretendidos têm licenças e se o acesso aos repositórios inclui somente os repositórios aprovados.

```text
Enterprise policy: Copilot feature enabled for selected organizations
Organization policy: Copilot feature enabled
Organization license: assigned to pilot developers
Repository access: selected repositories only

Effective review:
1. Is this organization included by the enterprise policy?
2. Is the user assigned an eligible license?
3. Is the feature enabled at the organization level?
4. Is the repository included and accessible to the user?
```

O administrador navega até a organização, abre **Settings** e seleciona **Copilot** em **Code, planning, and automation**. **Policies** controla recursos e opções de política relacionadas à privacidade; **Models** controla a disponibilidade de modelos. Para um recurso na nuvem, a página de política relevante também pode oferecer uma opção de acesso aos repositórios. Os rótulos podem mudar com o tempo, por isso o operador segue a página atual da documentação do GitHub e registra a decisão da política, não apenas uma captura de tela.

Antes de habilitar o recurso para um grupo maior, o banco testa uma conta piloto em um repositório aprovado e em um repositório excluído. Confirma que o usuário pode acessar o recurso pretendido somente no contexto permitido. O teste diferencia uma falha de licenciamento de um problema de política ou de acesso ao repositório. O registro da alteração identifica o responsável que pode reverter a configuração e a política empresarial que a limita.

| Controle | Pergunta respondida | Exemplo de verificação administrativa |
|---|---|---|
| Provedor de identidade e EMU | Qual identidade gerenciada pela empresa está entrando? | Confirme que a conta pertence à empresa e segue o ciclo de vida do IdP. |
| Licença do Copilot | O usuário recebeu um plano Copilot elegível? | Verifique a atribuição de licença para o usuário piloto. |
| Política empresarial | Quais escolhas no nível da organização são permitidas? | Verifique se a organização está incluída e qual valor é obrigatório. |
| Política da organização | Quais recursos e modelos estão habilitados localmente? | Revise as páginas Copilot Policies e Models da organização. |
| Permissão e escopo do repositório | O usuário pode acessar este repositório e ele está no escopo do recurso? | Compare o acesso ao repositório com o teste dos repositórios piloto e excluído. |

:::predict Evidência: um usuário piloto tem uma licença elegível do Copilot e consegue ler o repositório aprovado, mas a política empresarial exclui essa organização do recurso; as configurações da organização mostram que ele está habilitado. Qual controle explica o resultado, e a organização pode substituí-lo?
Resposta: a política empresarial controla a disponibilidade efetiva do recurso, e a organização não pode substituir essa decisão empresarial específica. Confirme a inclusão empresarial antes de alterar a configuração de nível inferior.
:::

:::warning Armadilhas comuns
- **Selecionar EMU apenas porque se deseja acesso centralizado.** Mapeie as necessidades de contribuição pública, colaboração externa, gists e Pages antes de escolher o tipo de empresa.
- **Presumir que uma conta gerenciada é uma conta pessoal comum.** Verifique os limites de contribuição restritos à empresa e planeje a alternância entre contas quando houver necessidade de trabalho externo.
- **Alterar uma configuração da organização para contrariar uma política empresarial.** Primeiro identifique a decisão do proprietário da empresa, pois uma escolha específica da empresa não pode ser substituída em um nível inferior.
- **Tratar uma licença do Copilot como autorização completa.** Verifique o escopo da política e o acesso ao repositório como controles separados.
- **Desabilitar uma política para solucionar o problema de um usuário.** Primeiro compare a licença do usuário, a associação à organização, a permissão do repositório e a política empresarial efetiva.
:::

:::exam-lens Foco do exame
- Reconheça EMU como contas gerenciadas por um provedor de identidade, com limites de colaboração no escopo da empresa.
- Identifique quando a colaboração pública ou externa entra em conflito com as restrições de contas gerenciadas.
- Explique que uma política específica do Copilot definida pela empresa tem precedência sobre as configurações da organização.
- Diferencie política de recursos, disponibilidade de modelos, atribuição de licença e acesso ao repositório.
- Acompanhe a política efetiva antes de alterar uma configuração no nível da organização.
:::

## Resumo

- EMU vincula contas de membros da empresa a um provedor de identidade e restringe onde podem contribuir.
- Contribuições públicas e colaboração externa exigem planejamento cuidadoso quando EMU é usado.
- As escolhas da empresa para o Copilot limitam o que uma organização pode configurar.
- Licenças, políticas e permissões de repositório são verificações separadas.
- Teste um repositório permitido e outro excluído antes de ampliar a implementação do Copilot.
