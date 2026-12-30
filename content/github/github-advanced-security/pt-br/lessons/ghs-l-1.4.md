---
id: ghs-l-1.4
exam: github-advanced-security
lang: pt-br
title: "Gerenciando acesso a alertas, papéis, delegated bypass e visão geral da cadeia de suprimentos"
summary: "Atribua papéis de menor privilégio e permissões granulares para visualizar e descartar alertas, entenda a arquitetura de delegated bypass no push protection e conecte os pilares de segurança da cadeia de suprimentos do GitHub."
---

:::brief Apontamento de auditoria sobre acesso de segurança com privilégios excessivos
Durante uma auditoria externa SOC 2, avaliadores apontaram duas lacunas de governança de acesso na sua organização do GitHub Enterprise. Primeiro, oito analistas de segurança de aplicações foram adicionados como **Organization Owners** apenas para inspecionar o Security Overview e gerenciar alertas do Dependabot e de segredos entre repositórios, recebendo permissões indevidas para excluir repositórios e alterar configurações de SSO. Segundo, qualquer desenvolvedor com acesso de escrita podia fazer bypass do push protection unilateralmente sem revisão.
:::

## Acesso baseado em papéis e permissões granulares de alertas

O GitHub separa o **controle administrativo** sobre repositórios e faturamento da **visibilidade e triagem de segurança**. Conceder direitos de Organization Owner ou Repository Admin apenas para visualizar painéis de segurança viola o princípio do menor privilégio. Em vez disso, o GitHub fornece papéis dedicados de organização e papéis personalizados granulares de repositório:

- **Papel Security manager (nível de organização)**: Atribuível a equipes ou membros individuais da organização (no GitHub Team e GitHub Enterprise Cloud). Security managers ganham acesso de leitura a todos os repositórios da organização para gerenciamento de segurança, visibilidade completa no **Security Overview** e permissão para configurar recursos de segurança, visualizar e gerenciar alertas de code scanning, Dependabot e secret scanning e revisar solicitações de delegated bypass, **sem** receber direitos de organization owner sobre faturamento, remoção de membros ou exclusão de repositórios.
- **Repository Administrators e colaboradores Write/Maintain**: Por padrão, administradores de repositório veem todos os três tipos de alerta (secret scanning, Dependabot e code scanning). Colaboradores com papéis `Write` ou `Maintain` podem visualizar alertas de **code scanning** e **Dependabot**, enquanto alertas de **secret scanning** ficam restritos a administradores de repositório, organization owners e security managers por padrão para que colaboradores sem privilégio não coletem credenciais expostas na interface.
- **Custom repository roles com permissões granulares**: No GitHub Enterprise Cloud, organizações podem criar papéis personalizados herdando de `Read`, `Triage`, `Write` ou `Maintain` e adicionar seletivamente permissões granulares de segurança como:
  - `View Dependabot alerts` / `Dismiss Dependabot alerts`
  - `View code scanning alerts` / `Dismiss code scanning alerts`
  - `View secret scanning alerts` / `Dismiss secret scanning alerts`
  - `Review and manage secret scanning bypass requests`

| Papel ou nível de permissão | Alertas de secret scanning | Alertas de Dependabot e code scanning | Configurar segurança da org | Excluir repos da org ou alterar SSO |
|---|---|---|---|---|
| **Organization Owner** | Visualizar e descartar (todos os repos da org) | Visualizar e descartar (todos os repos da org) | Sim | Sim |
| **Security Manager (papel da org)** | Visualizar e descartar (todos os repos da org) | Visualizar e descartar (todos os repos da org) | Sim | Não |
| **Repository Admin** | Visualizar e descartar (repo atribuído) | Visualizar e descartar (repo atribuído) | Apenas no nível do repo | Não |
| **Write / Maintain** | Não visível por padrão | Visualizar (e descartar salvo restrição) | Não | Não |
| **Papel personalizado (apenas `View secret scanning alerts`)** | Somente visualização (não pode descartar) | Depende das permissões base/adicionadas | Não | Não |

:::exam-lens Escolhendo entre Security Manager e Custom Roles
Na GH-500, alinhe o escopo da equipe ao mecanismo adequado. Se uma equipe de AppSec precisa de visibilidade de alertas em toda a organização, acesso ao Security Overview e capacidade de implantar configurações de segurança em **todos os repositórios** sem tocar em faturamento ou SSO, atribua o papel organizacional **security manager**. Se um desenvolvedor sênior em **uma equipe específica** precisa triar alertas de secret scanning ou aprovar solicitações de bypass nos repositórios de sua equipe sem ganhar controle total de Repository Admin (como excluir branches ou alterar webhooks), crie um **custom repository role** com as permissões granulares correspondentes.
:::

## Arquitetura de delegated bypass para push protection

Quando o push protection bloqueia um commit, a configuração padrão permite que qualquer pessoa com acesso de push (escrita) clique em um link de bypass, escolha um motivo (`false_positive`, `used_in_tests` ou `will_fix_later`) e force a passagem do commit. Em ambientes regulados, o auto-bypass enfraquece a segurança preventiva porque o mesmo desenvolvedor que inseriu um token hardcoded também pode liberar o bloqueio.

O **Delegated bypass for push protection** transfere a autoridade de bypass para um fluxo de revisão controlado:

1. **Lista de bypass (privilégios de bypass direto)**: Organization owners, security managers e quaisquer equipes, papéis padrão ou papéis personalizados adicionados à lista de bypass (além de usuários com a permissão granular `"review and manage secret scanning bypass requests"`) continuam podendo fazer bypass do push protection imediatamente quando necessário.
2. **Ciclo de solicitação e revisão de bypass**: Todos os demais colaboradores cujo push for bloqueado podem enviar uma **solicitação de bypass** explicando por que o segredo é seguro ou temporário. Revisores designados recebem uma notificação e inspecionam o contexto do segredo bloqueado antes de aprovar ou negar. Solicitações de bypass pendentes **expiram após 7 dias** se não forem tratadas.
3. **Isenções para automação**: Atores não humanos como bots de migração de repositórios, contas de automação de release ou contas de serviço de espelhamento que enviam grande volume de commits podem ser adicionados a uma **exemption list** (lista de isenção). Atores isentos ignoram a avaliação do push protection completamente em vez de enfileirar pedidos manuais de revisão, evitando travar pipelines automatizados.

:::warning Delegated bypass e edições na interface web
O delegated bypass aplica-se não apenas a operações locais de `git push` via HTTPS ou SSH, mas também a arquivos criados, editados ou enviados diretamente na **interface web do GitHub**. Contudo, conceder uma isenção pula totalmente o push protection para aquele ator, portanto reserve isenções estritamente para contas de serviço rigidamente controladas e audite sua atividade com regularidade.
:::

## Pilares de segurança da cadeia de suprimentos no GitHub

Além da governança de acesso e controles de segredos, o Domínio 1 conecta os recursos de cadeia de suprimentos do GitHub em uma arquitetura ponta a ponta aprofundada no Domínio 3:

- **Dependency graph**: Analisa manifestos de pacotes, lockfiles e submissões de build de CI (via Dependency Submission API) para montar um inventário de dependências diretas e transitivas e exportar **SPDX Software Bills of Materials (SBOMs)**.
- **Dependabot alerts**: Cruza continuamente o dependency graph com o **GitHub Advisory Database**, priorizando a remediação com severidade CVSS, pontuações de previsão de exploração **EPSS** e alcançabilidade de chamadas vulneráveis.
- **Dependabot security updates e version updates**: Abrem pull requests automaticamente para corrigir dependências vulneráveis (`security updates`) ou manter pacotes atualizados em uma agenda (`version updates` via `.github/dependabot.yml`).
- **Dependency Review**: Avalia alterações de dependências dentro de **pull requests** antes do merge, expondo novas vulnerabilidades, conflitos de licença, idade de lançamento e métricas de adoção da comunidade, com bloqueio automatizado imposto via `actions/dependency-review-action`.

:::predict Preveja antes de conferir: uma organização cria um papel personalizado de repositório baseado em `Triage` e adiciona `View secret scanning alerts`, deixando `Dismiss secret scanning alerts` desmarcado. Um usuário com esse papel consegue visualizar alertas de segredos e fechar um falso positivo?
Ele consegue **visualizar** alertas de secret scanning nos repositórios em que possui esse papel personalizado, mas **não** consegue descartá-los. Como visualizar e descartar são permissões granulares separadas, equipes de segurança podem liberar inspeção somente leitura para auditoria sem conceder autoridade para fechar alertas.
:::

## Laboratório de políticas: avaliação de menor privilégio em alertas e bypass

Teste como o GitHub avalia papéis nativos, permissões granulares e isenções de delegated bypass para corrigir os apontamentos da auditoria SOC 2 sem bloquear desenvolvedores ou analistas de AppSec.

```oca-lab
{
  "id": "ghs-l-1-4-alert-rbac",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "Auditoria de acesso de segurança com menor privilégio e delegated bypass",
  "prompt": "Habilite ou desabilite as regras abaixo para que analistas de AppSec possam visualizar e gerenciar alertas via Security Manager (sem direitos de Org Owner), desenvolvedores não consigam fazer auto-bypass do push protection e o bot de migração fique isento.",
  "trademark": "Avaliação ilustrativa de RBAC baseada na documentação do GitHub. GitHub é uma marca comercial da GitHub, Inc. A OpenCert Academy não é afiliada nem endossada pelo GitHub.",
  "rules": [
    {
      "id": "appsec-org-owner",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "enabled": true
    },
    {
      "id": "appsec-security-manager",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "enabled": false
    },
    {
      "id": "dev-self-bypass-deny",
      "effect": "DENY",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "enabled": false
    },
    {
      "id": "dev-request-bypass",
      "effect": "ALLOW",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "enabled": true
    },
    {
      "id": "migration-bot-exempt",
      "effect": "ALLOW",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Analista de AppSec visualiza Security Overview e descarta um alerta de segredo",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Atribuir o papel organizacional Security Manager concede acesso completo à triagem de alertas e ao Security Overview."
    },
    {
      "label": "Analista de AppSec tenta excluir um repositório da organização",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "expect": "DENY",
      "explain": "Remover direitos de Organization Owner elimina capacidades destrutivas de administração da organização mantendo o gerenciamento de segurança."
    },
    {
      "label": "Desenvolvedor de feature tenta fazer bypass direto do push protection sem revisão",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "expect": "DENY",
      "explain": "O delegated bypass bloqueia o auto-bypass direto para colaboradores comuns com acesso de escrita."
    },
    {
      "label": "Desenvolvedor de feature envia uma solicitação de delegated bypass com validade de 7 dias para revisão",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "expect": "ALLOW",
      "explain": "Colaboradores fora da lista de bypass enviam solicitações de bypass para aprovação de um Security Manager ou revisor."
    },
    {
      "label": "Conta de serviço de migração envia importação automatizada de histórico sem bloqueio",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Adicionar o bot de migração confiável à lista de isenção do delegated bypass evita paralisações no pipeline."
    }
  ]
}
```

## Remediando os apontamentos da auditoria SOC 2

Para fechar ambos os itens de auditoria de forma limpa:

- **Substitua atribuições de Organization Owner por Security Manager**: Crie uma equipe `appsec-analysts`, conceda a ela o papel organizacional **Security Manager** e rebaixe esses oito analistas de Organization Owners para membros comuns da organização. Eles mantêm acesso completo ao Security Overview, triagem de alertas e configurações de segurança sem privilégios de exclusão de repositórios ou administração de SSO.
- **Habilite o delegated bypass no push protection**: Restrinja a lista de bypass a Security Managers e líderes técnicos designados, exija que todos os demais colaboradores com escrita enviem solicitações de bypass (que expiram após 7 dias) e adicione à lista de isenção apenas contas verificadas de migração ou automação não humanas.
