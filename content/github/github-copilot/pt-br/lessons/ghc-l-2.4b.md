---
id: ghc-l-2.4b
exam: github-copilot
lang: pt-br
title: Auditoria da atividade do Copilot e gerenciamento de assinaturas com a REST API
summary: Acompanhe alterações de políticas e assentos por meio dos logs de auditoria empresariais e da organização e automatize o gerenciamento de assentos do Copilot usando a GitHub REST API.
---

## Cenário

Após uma auditoria de conformidade, sua equipe de segurança quer relatórios semanais que mostrem todas as vezes em que um assento do Copilot foi atribuído ou revogado, cada alteração nas políticas e qualquer atividade agentic no GitHub.com. Enquanto isso, a equipe de operações de TI quer um script automatizado de integração de novos usuários que verifique o total de assentos e atribua ou remova licenças do Copilot Business para equipes de engenharia via API, em vez de navegar pela GitHub UI. Você precisa combinar consultas ao log de auditoria com a GitHub Copilot REST API.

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

## Problemas comuns

- **Pesquisar no log de auditoria os prompts locais de IDE de um desenvolvedor**: conclusões locais e prompts de chat da IDE não são armazenados no log de auditoria empresarial; somente eventos de plano, política, assento e agentes do GitHub.com aparecem nele.
- **Usar um token com apenas o escopo `repo` para endpoints de cobrança do Copilot**: os endpoints de gerenciamento de usuários do Copilot exigem `manage_billing:copilot` (ou `read:org` para chamadas somente de leitura) em tokens clássicos, ou permissões **GitHub Copilot Business** em tokens fine-grained.
- **Supor que a cobrança do assento começa no primeiro login pela IDE**: a cobrança começa quando o assento é atribuído, mesmo que o usuário nunca abra o Copilot.
- **Depender do log de auditoria do GitHub de 180 dias para conformidade plurianual**: sem a transmissão para SIEM configurada, os eventos com mais de 180 dias expiram do log de auditoria do GitHub.
- **Enviar o payload `selected_users` em vez de `selected_usernames`**: o endpoint `selected_users` espera a chave JSON `selected_usernames`, enquanto `selected_teams` espera `selected_teams`.

## Foco do exame

- Conheça os qualificadores do log de auditoria (`action:copilot`, `action:copilot.cfb_seat_assignment_created`, `actor:Copilot`), o período de retenção de **180 dias**, a recomendação de transmissão para SIEM e o fato de que prompts locais não são registrados.
- Lembre-se dos principais endpoints da Copilot REST API em `/orgs/{org}/copilot/billing` (`/billing`, `/billing/seats`, `/billing/selected_teams`, `/billing/selected_users`) e seus métodos HTTP.
- Identifique as permissões necessárias para os tokens (`manage_billing:copilot`, `read:org` ou permissões de organização fine-grained **GitHub Copilot Business**).
- Entenda que a cobrança dos assentos do Copilot começa no momento da atribuição, com cobrança proporcional no meio do ciclo.

## Resumo

- Os logs de auditoria empresariais e da organização acompanham alterações nas políticas do Copilot, eventos de assentos (`action:copilot`) e ações de agentes no GitHub.com (`actor:Copilot`) por 180 dias.
- Prompts de clientes locais não são incluídos no log de auditoria do GitHub; transmita os logs de auditoria para um SIEM para retenção de longo prazo e alertas.
- A REST API de gerenciamento de usuários do Copilot (`/orgs/{org}/copilot/billing*`) permite que proprietários da organização inspecionem assentos, acompanhem `last_activity_at` e adicionem ou removam equipes e usuários.
- Tokens fine-grained exigem a permissão de organização `GitHub Copilot Business`, enquanto tokens clássicos usam `manage_billing:copilot` ou `read:org`.
