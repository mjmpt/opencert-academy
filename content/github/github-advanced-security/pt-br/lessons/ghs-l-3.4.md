---
id: ghs-l-3.4
exam: github-advanced-security
lang: pt-br
title: "Políticas da cadeia de suprimentos, permissões do Dependabot, webhooks e integrações SIEM"
summary: "Governe a segurança da cadeia de suprimentos em organizações com configurações de segurança personalizadas, isole segredos do Dependabot e acesso a registros privados, e integre webhooks e APIs do Dependabot com sistemas SIEM e de chamados externos."
---

:::brief Projeto de governança de segurança multiorganização e integração SIEM
Um grupo de serviços financeiros opera 240 repositórios em três organizações do GitHub Enterprise Cloud. Pacotes privados npm e Maven residem em um registro interno Artifactory inacessível a partir de runners públicos na internet, enquanto o SOC central exige eventos de Dependabot alerts em tempo real encaminhados para Jira e Splunk. Enquanto isso, várias equipes continuam desabilitando Dependabot alerts em repositórios legados ou armazenando tokens de registro dentro de segredos comuns do Actions onde o Dependabot não consegue lê-los.
:::

## Padronizando políticas da cadeia de suprimentos com Security configurations

Gerenciar configurações de dependências individualmente em 240 repositórios gera desvios. Organization owners e **security managers** governam os recursos da cadeia de suprimentos centralmente em **Settings** -> **Advanced Security** -> **Configurations** na organização:

- **Configuração recomendada pelo GitHub (GitHub-recommended)**: Aplica os padrões básicos do GitHub nos repositórios selecionados (habilitando Dependency graph, Dependabot alerts, Dependabot security updates e recursos centrais do Advanced Security adequados à visibilidade e licenças do repositório).
- **Configurações de segurança personalizadas (Custom security configurations)**: Permitem que administradores definam estados exatos (`Enabled`, `Disabled`, `Not set`) e **travas de imposição** nos controles da cadeia de suprimentos:
  - **Dependency graph** e **Automatic dependency submission** (para ecossistemas suportados)
  - **Dependabot alerts**
  - **Dependabot security updates** e **Grouped security updates**
  - Configurações do **Secret Protection** e **Code Security** no mesmo objeto unificado de política
- **Política padrão para novos repositórios**: Atribua uma configuração personalizada como padrão para repositórios privados/internos ou públicos recém-criados e marque regras inegociáveis como **Enforced** para que administradores de repositório não consigam sobrescrevê-las localmente.

| Mecanismo de governança | Escopo | Recurso principal | Poder de imposição |
|---|---|---|---|
| **Custom security configuration** | Repositórios da organização (atuais e recém-criados) | Habilitação uniforme de Dependency graph, Dependabot alerts, security updates e grouped security updates | Suporta travamento de configurações (`Enforced`) contra mudanças locais de admin do repo |
| **Enterprise security policies** | Múltiplas organizações sob o GitHub Enterprise | Controla disponibilidade de recursos, políticas de runners self-hosted/Actions e padrões em toda a org | Restringe ou obriga capacidades básicas entre organizações |
| **Regras de auto-triage do Dependabot** | Fluxo de alertas em toda a organização | Descarta automaticamente ou sinaliza alertas correspondentes a critérios de CVE, CWE, severidade, EPSS ou escopo | Automatiza regras consistentes de triagem sem edições por repositório |
| **Repository rulesets** | Branches em repositórios selecionados ou org | Exige verificação de status `Dependency Review` antes do merge de PR | Bloqueia merge até `actions/dependency-review-action` passar |

## Gerenciando permissões, segredos e registros privados do Dependabot

Uma falha operacional frequente ocorre quando equipes salvam credenciais do Artifactory ou npm privado em **Actions secrets** e esperam que o Dependabot autentique com elas. O **Dependabot mantém seu próprio cofre isolado de segredos** para que atualizações automatizadas de dependências não compartilhem segredos arbitrários de implantação do CI:

1. **Dependabot secrets (`Settings` -> `Secrets and variables` -> `Dependabot`)**: Adicione credenciais no nível de **repositório** ou **organização** (com escopo para repositórios privados selecionados ou todos). Referencie-os dentro de `.github/dependabot.yml` na seção `registries` usando `${{secrets.ARTIFACTORY_TOKEN}}`.
2. **Restrições de token em PRs não confiáveis (`GITHUB_TOKEN`)**: Quando o Dependabot abre um pull request, workflows disparados por `pull_request` recebem um **`GITHUB_TOKEN` somente leitura** e **não** recebem acesso aos segredos comuns de repositório do GitHub Actions (impedindo que um script de instalação comprometido de uma dependência upstream exfiltre chaves de implantação durante o CI do PR). Workflows que precisam explicitamente de segredos em PRs do Dependabot devem armazenar tokens de teste sem privilégio em **Dependabot secrets** (acessíveis a workflows disparados pelo Dependabot apenas sob configurações seguras específicas) ou mover etapas privilegiadas para `pull_request_target` com salvaguardas rígidas de checkout.
3. **Acesso a rede privada via self-hosted runners**: Se o seu servidor interno Artifactory ou Nexus fica em uma VPC privada sem endpoint público, configure **Dependabot on Actions** usando **self-hosted runners** (ou GitHub Actions larger runners conectados via rede privada Azure/AWS) nas configurações do Dependabot do repositório ou organização para que os jobs de atualização do Dependabot executem dentro do perímetro da sua rede privada.

Abaixo está um fragmento de exemplo de `.github/dependabot.yml` autenticando em um registro npm interno do Artifactory usando um **Dependabot secret** da organização:

```yaml
version: 2
registries:
  internal-npm:
    type: npm-registry
    url: https://artifactory.internal.example/artifactory/api/npm/npm-virtual/
    token: ${{secrets.ARTIFACTORY_NPM_TOKEN}}

updates:
  - package-ecosystem: "npm"
    directory: "/"
    registries:
      - internal-npm
    schedule:
      interval: "weekly"
```

:::warning Confundindo Actions secrets com Dependabot secrets
Se um repositório já tiver `ARTIFACTORY_NPM_TOKEN` salvo em **Actions** secrets, `.github/dependabot.yml` falhará na autenticação com erro `401 Unauthorized` ou segredo ausente até que você adicione `ARTIFACTORY_NPM_TOKEN` especificamente em **Dependabot** secrets (ou compartilhe um Dependabot secret de nível organizacional com aquele repositório).
:::

## Integrando eventos da cadeia de suprimentos via webhooks, REST e GraphQL

Para alimentar Splunk, Jira ou ServiceNow automaticamente sem consultar cada repositório a cada cinco minutos, combine **webhooks do GitHub** para eventos em tempo real com **APIs REST** ou **GraphQL** para reconciliação:

- **Webhooks**: Inscreva um webhook de organização ou GitHub App nos eventos **`dependabot_alert`** (dispara em `created`, `dismissed`, `fixed`, `reopened`, `auto_dismissed`, `auto_reopened`), **`repository_vulnerability_alert`** e **`security_advisory`**. Verifique o cabeçalho HMAC `X-Hub-Signature-256` no seu serviço de ingestão antes de criar chamados no Jira ou eventos no Splunk.
- **Reconciliação via REST API**: Agende um job periódico de reconciliação consultando `GET /orgs/{org}/dependabot/alerts` (ou `GET /enterprises/{enterprise}/dependabot/alerts` em escala corporativa) usando um token de instalação de **GitHub App** com permissão **`Dependabot alerts: read`** em vez de um personal access token amplo.
- **GraphQL API**: Consulte `repository.vulnerabilityAlerts` quando precisar de caminhos aninhados de manifestos de dependência, detalhes do security advisory e metadados do repositório em uma única requisição.

:::exam-lens Escolha de token de menor privilégio para integração
Quando a GH-500 perguntar como conectar uma plataforma externa de chamados ou SIEM a Dependabot alerts em mais de 200 repositórios, prefira um **GitHub App** (com permissões granulares somente leitura como `Dependabot alerts: read` e `Secret scanning alerts: read` além de assinaturas de webhook) a um **Personal Access Token (PAT)** de usuário. Um GitHub App não está preso ao ciclo de vida da conta de um funcionário, oferece limites de taxa mais altos e impõe permissões restritas por repositório ou organização.
:::

## Auditando políticas e integrações de alertas com a GitHub CLI

Administradores verificam a aplicação de security configurations, inspecionam Dependabot secrets e testam consultas de alertas da organização antes de entregar os endpoints à equipe de automação do SOC:

```bash
# List custom security configurations defined in an organization
gh api orgs/octo-finance/code-security/configurations \
  --jq '.[] | {id: .id, name: .name, enforcement: .enforcement, dependabot_alerts: .dependabot_alerts, dependabot_security_updates: .dependabot_security_updates}'

# List Dependabot secret names configured at the organization level (values are never returned)
gh api orgs/octo-finance/dependabot/secrets \
  --jq '.secrets[] | {name: .name, visibility: .visibility, updated_at: .updated_at}'

# Query newly opened Dependabot alerts across an enterprise for SIEM reconciliation
gh api "enterprises/octo-group/dependabot/alerts?state=open&per_page=50" \
  --jq '.[] | {org: .repository.owner.login, repo: .repository.name, number: .number, severity: .security_vulnerability.severity, created_at: .created_at}'
```

Observe que `orgs/{org}/dependabot/secrets` retorna metadados (`name`, `visibility`, `updated_at`) sem expor os valores dos segredos, permitindo que auditores verifiquem a higiene de rotação de credenciais com segurança.

:::predict Preveja antes de conferir: uma organização cria uma **Custom security configuration** com `Dependabot alerts: Enabled` e a marca como **Enforced**, aplicando-a a todos os 240 repositórios. Um administrador de repositório abre depois as Settings do repositório e tenta desabilitar Dependabot alerts em um microsserviço legado. O que acontece?
A chave fica **travada** nas Settings do repositório (e bloqueada via REST API). Como a security configuration da organização impõe `Dependabot alerts: Enabled`, um administrador do repositório não consegue desabilitá-la localmente; apenas um organization owner ou security manager modificando ou desvinculando a configuração da organização pode alterar esse estado.
:::

## Entregando o projeto de governança do grupo financeiro

Unir todas as quatro peças atende tanto a Operações de Segurança quanto à Engenharia:

- **Evite desvios com Security Configurations impostas**: Crie uma **Custom security configuration** da organização com Dependency graph, Dependabot alerts, Dependabot security updates e grouped security updates habilitados e marcados como **Enforced**, definindo-a como padrão para novos repositórios nas três organizações.
- **Mantenha tokens do Artifactory isolados e alcançáveis**: Armazene `ARTIFACTORY_NPM_TOKEN` e credenciais Maven em **Dependabot secrets** da organização, referencie-os em `registries` no `dependabot.yml` e execute o Dependabot em **self-hosted Actions runners** dentro da rede corporativa.
- **Envie alertas para Jira e Splunk com segurança**: Instale um **GitHub App** dedicado inscrito em webhooks `dependabot_alert` (verificados via `X-Hub-Signature-256`) apoiado por reconciliação agendada contra `/enterprises/{enterprise}/dependabot/alerts` usando permissões de leitura de menor privilégio.
