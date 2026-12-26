---
id: ghc-l-2.4b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: pt-br
title: Auditoria da atividade do Copilot e gerenciamento de assinaturas com a REST API
summary: Acompanhe alterações de políticas e assentos por meio dos logs de auditoria empresariais e da organização e automatize o gerenciamento
  de assentos do Copilot usando a GitHub REST API.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-enterprise/review-audit-logs
  title: Reviewing audit logs for GitHub Copilot (GitHub Docs)
  checked: 2026-12-18
  expect:
  - action:copilot
  - actor:copilot
  - 180 days
- url: https://docs.github.com/en/rest/copilot/copilot-user-management
  title: REST API endpoints for Copilot user management (GitHub Docs)
  checked: 2026-12-18
  expect:
  - get copilot seat information and settings for an organization
  - manage_billing:copilot
  - github copilot business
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
Após uma auditoria de conformidade, sua equipe de segurança quer relatórios semanais que mostrem todas as vezes em que um assento do Copilot foi atribuído ou revogado, cada alteração nas políticas e qualquer atividade agentic no GitHub.com. Enquanto isso, a equipe de operações de TI quer um script automatizado de integração de novos usuários que verifique o total de assentos e atribua ou remova licenças do Copilot Business para equipes de engenharia via API, em vez de navegar pela GitHub UI. Você precisa combinar consultas ao log de auditoria com a GitHub Copilot REST API.
:::

## O que você precisa saber

### Utilizar eventos de auditoria do Copilot

Administradores empresariais e da organização inspecionam eventos de governança do Copilot em **Settings > Audit log** no GitHub.com. O log de auditoria registra duas categorias principais de atividade do Copilot:

- **Alterações de plano, política e licença (`action:copilot`)**: registra eventos como atribuições de assentos (`copilot.cfb_seat_assignment_created`), remoções de assentos e alterações nas políticas ou configurações do Copilot. Observe que, para atribuições de assentos baseadas em equipes, o ator do evento `copilot.cfb_seat_added` pode refletir o sistema ou o fluxo automatizado, em vez da pessoa que alterou a associação à equipe.
- **Atividade de agentes no GitHub.com (`actor:Copilot`)**: registra ações em repositórios realizadas por agentes do Copilot no site do GitHub (como criar branches ou pull requests).

Limites operacionais importantes do log de auditoria:

1. **Retenção**: o GitHub retém o histórico do log de auditoria por **180 dias**. Organizações com períodos de conformidade mais longos devem transmitir os logs de auditoria continuamente para uma plataforma SIEM externa.
2. **Prompts de clientes locais não são incluídos**: o log de auditoria do GitHub **não** captura dados de sessões em clientes locais, como prompts digitados em uma IDE ou no Copilot CLI local. As equipes que precisam de telemetria do CLI local devem configurar hooks personalizados ou integrações de OpenTelemetry/monitoramento separadamente.

### Gerenciar assinaturas do Copilot com a REST API

O GitHub oferece endpoints dedicados da REST API em `/orgs/{org}/copilot/billing` para que proprietários de organizações e pipelines de automação possam inspecionar assinaturas e gerenciar atribuições de assentos programaticamente:

- **`GET /orgs/{org}/copilot/billing`**: retorna um resumo da assinatura do Copilot da organização, incluindo a divisão dos assentos (total, adicionados neste ciclo e com cancelamento pendente) e as políticas de recursos ativas.
- **`GET /orgs/{org}/copilot/billing/seats`**: lista todas as atribuições atuais de assentos do Copilot, incluindo a pessoa atribuída, a equipe que fez a atribuição, `last_activity_at` e `last_activity_editor`, para que os administradores possam recuperar licenças inativas.
- **`POST /orgs/{org}/copilot/billing/selected_teams`** e **`DELETE /orgs/{org}/copilot/billing/selected_teams`**: concede ou revoga assentos do Copilot para os slugs de equipes especificados (array JSON `selected_teams`).
- **`POST /orgs/{org}/copilot/billing/selected_users`** e **`DELETE /orgs/{org}/copilot/billing/selected_users`**: concede ou revoga assentos do Copilot para nomes de usuário individuais (array JSON `selected_usernames`).

A cobrança do assento começa imediatamente quando um proprietário da organização concede acesso a um membro, independentemente de quando esse usuário abre o Copilot pela primeira vez, e as adições no meio do ciclo têm cobrança proporcional pelo restante do ciclo de cobrança.

### Autenticação e permissões de API necessárias

Somente proprietários da organização (ou tokens autorizados que atuem em nome deles) podem gerenciar assinaturas do Copilot Business ou do Copilot Enterprise pela REST API:

- **PAT clássico ou token OAuth**: requer `manage_billing:copilot` ou `read:org` para endpoints de leitura (`manage_billing:copilot` para endpoints de gravação).
- **PAT fine-grained ou token do GitHub App**: requer a permissão de organização **GitHub Copilot Business** (`read` para endpoints `GET`, `write` para endpoints `POST`/`DELETE`) ou a permissão de organização **Administration**, quando aplicável.

| Endpoint / consulta | Finalidade | Permissão / filtro necessário | Saída ou efeito principal |
| --- | --- | --- | --- |
| `action:copilot` | Auditar eventos de políticas e licenças | Log de auditoria empresarial ou da organização | Mostra eventos `copilot.*` dos últimos `180` dias |
| `actor:Copilot` | Auditar ações de agentes no GitHub.com | Log de auditoria empresarial ou da organização | Lista branches, PRs e ações do Copilot |
| `GET /orgs/{org}/copilot/billing` | Ver contagens de assentos e políticas da organização | `manage_billing:copilot` / `read:org` | Divisão dos assentos e resumo das políticas |
| `GET /orgs/{org}/copilot/billing/seats` | Auditar assentos ativos e ociosos | `manage_billing:copilot` / `read:org` | Pessoa atribuída, `last_activity_at`, `last_activity_editor` |
| `POST .../selected_teams` | Atribuir assentos a equipes | `manage_billing:copilot` (gravação) | Concede acesso e inicia a cobrança proporcional dos assentos |
| `DELETE .../selected_users` | Revogar assentos individuais | `manage_billing:copilot` (gravação) | Agenda o cancelamento do assento para o fim do ciclo |

## Como funciona na prática

Primeiro, inspecione eventos recentes de licenças e agentes na UI do log de auditoria do GitHub Enterprise ou pela API do log de auditoria usando qualificadores de pesquisa do GitHub:

```text
# View all Copilot policy and seat assignment changes
action:copilot

# Narrow to newly created seat assignments
action:copilot.cfb_seat_assignment_created

# Review GitHub.com agentic activity
actor:Copilot
```

Em seguida, consulte o status da assinatura da organização e liste os assentos atribuídos com `curl` para identificar assentos inativos:

```sh
# 1. Fetch Copilot subscription summary and policy settings
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing

# 2. List all assigned seats to inspect last_activity_at
curl -L \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  "https://api.github.com/orgs/acme-eng/copilot/billing/seats?per_page=100"
```

Depois, integre automaticamente uma nova equipe de engenharia ou remova o acesso de um prestador de serviços que está saindo:

```sh
# Assign Copilot seats to the backend-platform team
curl -L -X POST \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_teams \
  -d '{"selected_teams":["backend-platform"]}'

# Revoke a single user's Copilot seat
curl -L -X DELETE \
  -H "Accept: application/vnd.github+json" \
  -H "Authorization: Bearer $GH_ADMIN_TOKEN" \
  -H "X-GitHub-Api-Version: 2026-03-10" \
  https://api.github.com/orgs/acme-eng/copilot/billing/selected_users \
  -d '{"selected_usernames":["contractor-alex"]}'
```

Ao automatizar a recuperação de licenças, confira `last_activity_at` em `/billing/seats` antes de revogar assentos, para que desenvolvedores em licença temporária sejam tratados de acordo com a política de RH, e retenha os eventos de auditoria no SIEM por mais de 180 dias.

### Concilie os registros antes de uma ação de cobrança

Um relatório semanal deve distinguir o que o log de auditoria comprova do que o endpoint de licenças descreve. Um evento `copilot` pode comprovar que ocorreu um evento de política ou atribuição. Uma atribuição por equipe pode mostrar um ator automatizado, portanto o evento nem sempre basta para atribuir uma ação a uma pessoa. A resposta de licenças acrescenta campos de atribuição e atividade atuais, mas um registro de atividade antigo é um sinal para análise, não uma decisão automática de recuperação.

Em um fluxo de integração ou limpeza, mantenha separadas as fases de leitura e gravação. Primeiro, colete o resumo da assinatura, as licenças atribuídas e os eventos de associação relevantes. Aplique a regra documentada da organização sobre afastamento e recuperação a um conjunto de análise sintético ou aprovado. Só então faça uma alteração de atribuição autorizada e de escopo restrito. Guarde o resultado da solicitação e o evento de auditoria resultante para que o relatório explique a decisão e seu efeito. Não considere uma chamada de API bem-sucedida como prova de que a decisão de política foi apropriada.

:::predict O log de auditoria mostra um evento de atribuição de licença cujo ator é um sistema automatizado, enquanto o endpoint de licenças lista `last_activity_at` de 92 dias atrás para uma pessoa. É possível atribuir a designação a uma pessoa ou revogar a licença com base apenas nessa evidência?

**Resposta:** Não. Eventos de atribuição por equipe podem identificar o sistema ou o fluxo automatizado, em vez da pessoa que alterou a associação, e a inatividade por si só não comprova que a política de RH permite a revogação. Antes de agir, correlacione a evidência de associação à equipe com as regras da organização sobre afastamento e recuperação.
:::

```oca-lab
{
  "id": "ghc-l-2.4b-audit-seat-review",
  "type": "branch",
  "title": "Analise a evidência de licenças antes de alterar o acesso",
  "prompt": "Use registros sintéticos de auditoria e licenças para tomar uma decisão administrativa que possa ser revisada.",
  "trademark": "Exercício ilustrativo de administração e fluxo de trabalho do GitHub Copilot com evidências sintéticas.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Um evento de atribuição por equipe para `backend-platform` tem `actor: github-actions[bot]`. O endpoint de licenças mostra uma pessoa com `last_activity_at` antigo, mas não há evento de associação à equipe nem situação de afastamento anexados. Qual é a próxima etapa defensável?",
      "choices": [
        {
          "label": "Revogue a licença imediatamente porque a atividade é antiga.",
          "verdict": "avoid",
          "outcome": "A antiguidade da atividade, por si só, não mostra se a pessoa está afastada nem se a política de RH permite recuperar a licença.",
          "explain": "Use a atividade como sinal para análise e aplique as regras da organização sobre afastamento e recuperação antes de revogar."
        },
        {
          "label": "Relate `github-actions[bot]` como a pessoa que atribuiu a licença.",
          "verdict": "avoid",
          "outcome": "O campo de ator não identifica uma pessoa responsável pela decisão nessa atribuição por equipe.",
          "explain": "O evento de auditoria pode mostrar um fluxo automatizado; não deduza que esse ator seja uma pessoa."
        },
        {
          "label": "Correlacione a atribuição com o evento de auditoria de associação à equipe e verifique a política aprovada de afastamento e recuperação antes de qualquer alteração.",
          "verdict": "best",
          "outcome": "Isso evita relatar incorretamente o ator do sistema como uma pessoa e determina se a licença está apta a uma ação.",
          "explain": "Eventos de atribuição por equipe podem refletir um ator automatizado; verifique a evidência de associação e a política.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A pessoa saiu da equipe. Uma nova análise de licenças confirma uma atribuição direta separada, nenhum acesso restante pela equipe e nenhuma revogação pendente. A política permite recuperar esta licença. O que o administrador deve fazer e guardar?",
      "choices": [
        {
          "label": "Exclua todas as licenças atribuídas à equipe e veja se alguém reclama.",
          "verdict": "avoid",
          "outcome": "A exclusão de licenças de toda a equipe excede as evidências e pode remover o acesso de membros ativos.",
          "explain": "Limite a gravação à conta analisada e à ação aprovada."
        },
        {
          "label": "Use um token com apenas acesso `repo` e suponha que a solicitação foi bem-sucedida se não retornar texto.",
          "verdict": "avoid",
          "outcome": "A operação de cobrança documentada exige permissão de gerenciamento de cobrança, e uma resposta vazia, por si só, não comprova sucesso.",
          "explain": "Use a autorização exigida e examine a resposta e o evento de auditoria."
        },
        {
          "label": "Agende o cancelamento para esse nome de usuário com acesso de gravação aprovado e guarde o registro de auditoria e o resultado da API.",
          "verdict": "best",
          "outcome": "A ação se limita à licença identificada e deixa evidências que vinculam a decisão ao registro.",
          "explain": "A remoção de um usuário selecionado agenda o cancelamento para o fim do ciclo de cobrança. Verifique o status pendente e registre a data efetiva. A associação à equipe pode manter o acesso de forma independente."
        }
      ]
    }
  }
}
```

:::warning Problemas comuns
- **Pesquisar no log de auditoria os prompts locais de IDE de um desenvolvedor**: conclusões locais e prompts de chat da IDE não são armazenados no log de auditoria empresarial; somente eventos de plano, política, assento e agentes do GitHub.com aparecem nele.
- **Usar um token com apenas o escopo `repo` para endpoints de cobrança do Copilot**: os endpoints de gerenciamento de usuários do Copilot exigem `manage_billing:copilot` (ou `read:org` para chamadas somente de leitura) em tokens clássicos, ou permissões **GitHub Copilot Business** em tokens fine-grained.
- **Supor que a cobrança do assento começa no primeiro login pela IDE**: a cobrança começa quando o assento é atribuído, mesmo que o usuário nunca abra o Copilot.
- **Depender do log de auditoria do GitHub de 180 dias para conformidade plurianual**: sem a transmissão para SIEM configurada, os eventos com mais de 180 dias expiram do log de auditoria do GitHub.
- **Enviar o payload `selected_users` em vez de `selected_usernames`**: o endpoint `selected_users` espera a chave JSON `selected_usernames`, enquanto `selected_teams` espera `selected_teams`.
:::

:::exam-lens Foco do exame
- Conheça os qualificadores do log de auditoria (`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), o período de retenção de **180 dias**, a recomendação de transmissão para SIEM e o fato de que prompts locais não são registrados.
- Lembre-se dos principais endpoints da Copilot REST API em `/orgs/{org}/copilot/billing` (`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`) e seus métodos HTTP.
- Identifique as permissões necessárias para os tokens (`manage_billing:copilot`, `read:org` ou permissões de organização fine-grained **GitHub Copilot Business**).
- Entenda que a cobrança dos assentos do Copilot começa no momento da atribuição, com cobrança proporcional no meio do ciclo.
:::

## Resumo

- Os logs de auditoria empresariais e da organização acompanham alterações nas políticas do Copilot, eventos de assentos (`action:copilot`) e ações de agentes no GitHub.com (`actor:Copilot`) por 180 dias.
- Prompts de clientes locais não são incluídos no log de auditoria do GitHub; transmita os logs de auditoria para um SIEM para retenção de longo prazo e alertas.
- A REST API de gerenciamento de usuários do Copilot (`/orgs/{org}/copilot/billing*`) permite que proprietários da organização inspecionem assentos, acompanhem `last_activity_at` e adicionem ou removam equipes e usuários.
- Tokens fine-grained exigem a permissão de organização `GitHub Copilot Business`, enquanto tokens clássicos usam `manage_billing:copilot` ou `read:org`.
