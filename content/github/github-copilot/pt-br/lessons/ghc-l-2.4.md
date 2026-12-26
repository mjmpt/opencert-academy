---
id: ghc-l-2.4
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: pt-br
title: Gerenciamento de políticas em toda a organização e disponibilidade de recursos
summary: Configure as políticas do Copilot para a empresa e as organizações, habilite a revisão de código do Copilot, inclusive revisões sem licença,
  e gerencie a disponibilidade em IDEs e no GitHub.com.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - cannot override that setting at the organization level
  - opt in to preview features
  - copilot policies
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/enable-copilot-code-review
  title: Enabling GitHub Copilot code review in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - allow reviews without a copilot license
  - ai credit paid usage
  - copilot code review
- url: https://docs.github.com/en/copilot/reference/supported-surfaces-for-policies
  title: Supported surfaces for GitHub Copilot policies (GitHub Docs)
  checked: 2026-12-18
  expect:
  - supported surfaces
  - copilot in github mobile
  - mcp servers in copilot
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
Um administrador empresarial gerencia três organizações do GitHub em uma conta do GitHub Enterprise Cloud: `core-payments`, `internal-tools` e `sandbox-labs`. A conformidade exige bloquear em todos os lugares as sugestões que correspondam a código público, manter os servidores MCP desabilitados em `core-payments` e permitir que `sandbox-labs` os teste, habilitar a revisão de código do Copilot mesmo para prestadores de serviços sem uma licença individual do Copilot e impedir que recursos de prévia apareçam nas IDEs das equipes de produção. Você precisa configurar corretamente as políticas da empresa e das organizações.
:::

## O que você precisa saber

### Hierarquia de políticas da empresa e da organização e resolução de conflitos

No **Copilot Business** e no **Copilot Enterprise**, a governança começa no nível da empresa (**Enterprise > AI controls**) e segue para as organizações (**Organization Settings > Copilot > Policies**). Entender a precedência das políticas é essencial para o GH-300:

- **Controles empresariais com três estados**: Para a maioria das políticas, um proprietário da empresa escolhe **Enabled** (forçado como ativado para todas as organizações), **Disabled** (forçado como desativado para todas as organizações) ou **Let organizations decide** (delegado para cada proprietário de organização definir). Quando a empresa força `Enabled` ou `Disabled`, os proprietários das organizações veem a configuração bloqueada e não podem substituí-la.
- **Licenças atribuídas pela empresa**: Usuários que recebem o Copilot diretamente no nível da empresa, em vez de por meio de uma organização, não são regidos por "Let organizations decide"; nesse caso, a configuração empresarial **Policies for enterprise-assigned users** define o estado padrão.
- **Conflitos entre várias organizações e empresas**: Se um desenvolvedor tiver licenças do Copilot de várias organizações dentro da *mesma* empresa e essas organizações definirem políticas conflitantes, geralmente prevalece a política **menos restritiva** (com exceções documentadas). Por outro lado, se um usuário receber licenças de *empresas diferentes*, quase sempre se aplica a política **mais restritiva** entre as empresas. Quando um assinante pessoal é adicionado a um plano Business ou Enterprise, seu plano individual é cancelado para que as preferências pessoais não possam contornar a política corporativa.

### Habilitar políticas de revisão de código do Copilot

As organizações podem ativar a **revisão de código do Copilot** em **Organization Settings > Copilot > Policies** (a menos que a empresa bloqueie essa opção) e permitir, opcionalmente, revisões mesmo para autores de pull requests que não tenham uma licença do Copilot:

1. Confirme que a organização (ou empresa) tem um plano Copilot e um método de cobrança registrado. Não é estritamente necessário atribuir licenças pagas do Copilot apenas para habilitar revisões de código pagas pela organização.
2. Em **Billing**, defina **AI credit paid usage** como **Enabled** (ou **Enabled for selected products** e habilite o uso pago de Copilot AI Credits).
3. Defina **Copilot code review** como **Enabled**.
4. Defina **Choose how members with a Copilot license are billed** como **Organization** (para que as revisões não parem quando os créditos Pro pessoais de um desenvolvedor acabarem).
5. Habilite **Allow reviews without a Copilot license** para que pull requests de colaboradores da organização sem licença também recebam revisões de IA pagas com os créditos de IA da organização.

### Gerenciar a disponibilidade de recursos em IDEs e no GitHub.com

Políticas distintas controlam superfícies e recursos específicos do Copilot:

- **Recursos de IDEs e editores**: As políticas controlam **Editor preview features**, **Suggestions matching public code**, **MCP servers in Copilot** (desabilitado por padrão), **Configure models / custom models**, **Copilot Memory** e **Copilot CLI**, separadamente de **The GitHub Copilot app**.
- **GitHub.com e Mobile**: **Copilot in GitHub.com** controla o chat na Web e a assistência em repositórios e disponibiliza duas opções adicionais do Business/Enterprise quando habilitada: **Opt in to user feedback collection** e **Opt in to preview features**. **Copilot in the cloud** controla as sessões do agente na nuvem (ambientes isolados na nuvem e GitHub Actions) e tem uma política filha, **Copilot in GitHub Mobile**. Para que o acesso pelo celular funcione, é necessário habilitar tanto a política principal quanto a política filha para dispositivos móveis.
- **Diferenças na cobertura das superfícies**: Nem todas as políticas se aplicam da mesma forma em todas as superfícies. Por exemplo, Copilot in the cloud abrange ambientes isolados na nuvem (padrão para sessões interativas) e GitHub Actions (usado ao atribuir issues ou mencionar `@Copilot` em um PR), e os conectores MCP verificados funcionam em ambientes isolados na nuvem, mas não em sessões do GitHub Actions.

| Requisito de governança | Nível da política e configuração | Efeito para os desenvolvedores |
| --- | --- | --- |
| Bloquear em toda a empresa correspondências com código público | Empresa: `Suggestions matching public code` = `Disabled` (Blocked) | Bloqueado em todas as organizações; os proprietários das organizações não podem permitir correspondências |
| Permitir testes de MCP em apenas uma organização | Empresa: `MCP servers in Copilot` = `Let organizations decide`; `sandbox-labs` = `Enabled` | Somente os membros de `sandbox-labs` podem conectar servidores MCP |
| Habilitar o Copilot no GitHub Mobile | Empresa/Organização: `Copilot in the cloud` = `Enabled` E `Copilot in GitHub Mobile` = `Enabled` | As políticas principal e filha precisam permitir o acesso |
| Impedir recursos beta não aprovados nas IDEs e na Web | Organização: `Editor preview features` = `Disabled`; `Opt in to preview features` desmarcado | Os usuários veem apenas recursos geralmente disponíveis |
| Revisar PRs de autores sem licença | Organização: `Copilot code review` = `Enabled`, cobrança para `Organization`, `Allow reviews without a Copilot license` = ativado | Os AI Credits da organização pagam todas as revisões de PR |

## Como funciona na prática

Implemente o cenário empresarial passo a passo, começando pelos controles de IA da empresa e seguindo até as políticas das organizações.

Primeiro, no nível da **empresa** (**Enterprise > AI controls > Copilot > Policies**):

1. Defina **Suggestions matching public code** como **Disabled** (bloquear correspondências com código público) para que nenhuma organização possa flexibilizar as salvaguardas de propriedade intelectual.
2. Defina **MCP servers in Copilot** como **Let organizations decide** para que `core-payments` mantenha o recurso desabilitado enquanto `sandbox-labs` possa habilitá-lo.
3. Defina **Editor preview features** como **Disabled** (ou **Let organizations decide** se apenas `sandbox-labs` deve testar os recursos de prévia).

Em seguida, configure `core-payments` (**Organization Settings > Copilot > Policies**):

1. Confirme que **MCP servers in Copilot** está como **Disabled**.
2. Confirme que **Copilot in GitHub.com** está como **Enabled**, com **Opt in to preview features** desmarcado.
3. Em **Billing**, habilite **AI credit paid usage**, habilite **Copilot code review**, defina a cobrança dos membros licenciados como **Organization** e ative **Allow reviews without a Copilot license**.
4. Em **Copilot > Models**, permita apenas modelos de produção aprovados e desabilite os modelos experimentais não aprovados.

Por fim, verifique a herança das políticas em uma conta de teste em `core-payments`: abra o VS Code e confirme que os recursos de prévia e as ferramentas MCP continuam indisponíveis, enquanto os pull requests abertos por um colega de equipe sem licença ainda acionam a revisão de código do Copilot.

:::predict `core-payments` está configurado com a correspondência com código público definida como Disabled em nível empresarial; `sandbox-labs` precisa testar MCP, e as equipes de produção não devem ver prévias do editor. Quais configurações pertencem ao nível empresarial e quais continuam sendo escolhas da organização?

**Resposta:** Mantenha a correspondência com código público em Disabled no nível empresarial para que as organizações não possam flexibilizá-la. Defina MCP como Let organizations decide, mantenha Disabled em `core-payments` e habilite somente em `sandbox-labs`. Mantenha as prévias do editor desabilitadas nas organizações de produção.
:::

:::warning Armadilhas comuns
- **Definir `Copilot in GitHub Mobile` como Enabled enquanto `Copilot in the cloud` está Disabled**: Como Mobile é uma política filha de `Copilot in the cloud`, os usuários ainda perdem o acesso pelo celular, a menos que ambas as políticas estejam habilitadas.
- **Esperar que os proprietários das organizações substituam uma escolha `Enabled` ou `Disabled` da empresa**: Somente `Let organizations decide` permite personalização no nível da organização.
- **Supor que a política `Copilot CLI` também controla `The GitHub Copilot app`**: O GitHub gerencia essas duas superfícies com políticas separadas.
- **Manter a cobrança da revisão de código do Copilot vinculada às licenças individuais**: Se os membros usarem créditos pessoais ou não tiverem uma licença do Copilot, as revisões param quando os créditos acabam ou ignoram os PRs de autores sem licença, a menos que a organização pague e habilite as revisões sem licença.
- **Supor que duas organizações da mesma empresa escolhem a configuração mais restritiva**: Dentro da mesma empresa, políticas conflitantes entre organizações geralmente são resolvidas pela configuração *menos* restritiva, enquanto conflitos entre empresas são resolvidos pela configuração *mais* restritiva.
:::

:::exam-lens Foco do exame
- Conheça as três opções de política empresarial (**Enabled**, **Disabled**, **Let organizations decide**) e as regras de resolução de conflitos (menos restritiva entre organizações da mesma empresa e mais restritiva entre empresas distintas).
- Saiba a sequência de etapas para habilitar a **revisão de código do Copilot** para todos os PRs, incluindo habilitar o uso pago de AI Credits, cobrar da organização e ativar **Allow reviews without a Copilot license**.
- Reconheça as políticas específicas de cada superfície (`Copilot in GitHub.com`, `Opt in to preview features`, `Opt in to user feedback collection`, `Copilot in the cloud` e sua política filha `Copilot in GitHub Mobile`, `MCP servers in Copilot`, políticas separadas para CLI e o aplicativo).
- Consulte a matriz de superfícies compatíveis ao decidir onde uma política se aplica (IDEs, ambiente isolado na nuvem, GitHub Actions, CLI, aplicativo Copilot, revisão de código).
:::

## Resumo

- As políticas empresariais ficam acima das políticas das organizações e podem bloquear recursos globalmente ou delegar a decisão por meio de `Let organizations decide`.
- As organizações habilitam a revisão de código do Copilot, incluindo revisões de PR sem licença, ativando o uso pago de AI Credits e a cobrança para a organização.
- Políticas separadas controlam IDEs, CLI, o aplicativo Copilot, GitHub.com, ambientes isolados/Actions na nuvem, GitHub Mobile, servidores MCP, modelos e recursos de prévia.
- Conflitos entre organizações de uma mesma empresa são resolvidos pela configuração menos restritiva, e conflitos entre empresas distintas, pela configuração mais restritiva.
