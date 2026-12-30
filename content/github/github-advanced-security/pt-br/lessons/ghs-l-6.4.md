---
id: ghs-l-6.4
exam: github-advanced-security
lang: pt-br
title: "Automatizando workflows CodeQL e governança de segurança via APIs REST e GraphQL"
summary: "Escale o CodeQL por centenas de repositórios usando default setup em massa e workflows reutilizáveis do Actions, e automatize postura de segurança e pipelines SARIF com as APIs REST e GraphQL do GitHub."
---

:::brief Gerenciando CodeQL e relatórios de conformidade em 600 repositórios
Uma empresa de software em nuvem possui 600 repositórios distribuídos em três organizações GitHub. Gerenciar manualmente 600 arquivos `.github/workflows/codeql.yml` separados gera caos de manutenção sempre que as versões das actions do CodeQL são atualizadas, e a liderança deseja uma exportação noturna automatizada de todos os alertas abertos Critical/High do CodeQL e do Dependabot para um data warehouse interno de riscos. Combinar **workflows reutilizáveis** governados centralmente, APIs de **default setup** em massa e consultas paginadas **REST e GraphQL** escala tanto a verificação quanto a governança de forma limpa.
:::

## Escalando o CodeQL: default setup em massa vs. workflows reutilizáveis

Organizações que operam centenas de repositórios devem evitar copiar e colar manualmente arquivos `.github/workflows/codeql.yml` idênticos. Em vez disso, combine dois padrões centralizados:

1. **Default setup em escala (para repositórios padrão)**: Use uma **configuração de segurança** da organização (ou a REST API de Code Scanning Default Setup) para habilitar e gerenciar o CodeQL em repositórios elegíveis com zero arquivos YAML. O GitHub cuida automaticamente das atualizações do motor CodeQL, da detecção de linguagens e da cadência agendada.
2. **Workflows reutilizáveis gerenciados centralmente (`workflow_call`) + `codeql-config.yml` compartilhado (para repositórios avançados)**: Para repositórios que exigem sinalizadores de compilação personalizados, runners auto-hospedados ou pacotes de consultas personalizados, coloque um workflow reutilizável versionado dentro de um repositório central de governança (como `acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2`) e uma configuração central do CodeQL (`.github/codeql/org-config.yml`). Repositórios individuais mantêm apenas um workflow chamador mínimo de 12 linhas que herda cada atualização quando `@v2` avança.

```yaml
# Caller workflow in an application repository (.github/workflows/codeql.yml)
name: "Org Standard CodeQL"
on:
  push:
    branches: ["main"]
  pull_request:
    branches: ["main"]
  schedule:
    - cron: "20 4 * * 1"

jobs:
  codeql:
    permissions:
      actions: read
      contents: read
      security-events: write
    uses: acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2
    with:
      language: java-kotlin
      build-mode: manual
      build-command: "mvn -B package -DskipTests"
```

Observe o bloco `permissions` no job chamador: workflows reutilizáveis não podem elevar permissões acima do que o chamador concede explicitamente, portanto `security-events: write` deve ser declarada no chamador (ou no padrão do workflow) para que o envio de SARIF seja bem-sucedido.

Dentro do repositório central de governança (`acme-org/security-workflows/.github/workflows/reusable-codeql.yml`), o workflow reutilizável chamado define as entradas de `on.workflow_call` (`language`, `build-mode`, `build-command`) e fixa hashes SHA de commit validados ou tags de versão exatas para `actions/checkout`, `github/codeql-action/init` e `github/codeql-action/analyze`. Fixar actions de terceiros ou do CodeQL pelo SHA completo de commit dentro do workflow central protege todo repositório chamador contra adulteração upstream na cadeia de suprimentos, enquanto oferece aos engenheiros de AppSec um único arquivo para corrigir ao atualizar runners ou suítes de consultas.

## Automatizando configurações de segurança e CodeQL via REST API

O GitHub expõe endpoints dedicados de REST API nos escopos de empresa, organização e repositório para automatizar provisionamento, vinculação de configurações, ingestão de SARIF e rastreamento de alertas:

| Tarefa de automação | Endpoint da REST API | Escopo / permissão necessária |
|---|---|---|
| **Listar configurações de segurança da org** | `GET /orgs/{org}/code-security/configurations` | `read:org` / Security Manager da organização |
| **Anexar configuração a repositórios** | `POST /orgs/{org}/code-security/configurations/{configuration_id}/attach` | `write:org` / Organization owner |
| **Configurar default setup do CodeQL** | `PATCH /repos/{owner}/{repo}/code-scanning/default-setup` | Escrita em `security_events` / admin do repo |
| **Listar alertas de code scanning da empresa** | `GET /enterprises/{enterprise}/code-scanning/alerts` | Leitura em `security_events` / enterprise owner |
| **Listar alertas de code scanning da organização** | `GET /orgs/{org}/code-scanning/alerts` | Leitura em `security_events` / security manager |
| **Verificar status de envio de SARIF** | `GET /repos/{owner}/{repo}/code-scanning/sarifs/{sarif_id}` | Leitura em `security_events` |
| **Atualizar ou descartar um alerta** | `PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}` | Escrita em `security_events` |

Ao automatizar entre centenas de repositórios, siga sempre duas práticas de engenharia de API:

- **Use paginação (`--paginate` ou cabeçalhos `Link`)**: A maioria dos endpoints de listagem retorna por padrão 30 itens por página (máximo `per_page=100`). Passar `--paginate` no `gh api` percorre todas as páginas automaticamente.
- **Verifique o status assíncrono do job**: Anexar uma configuração de segurança ou habilitar o default setup do CodeQL retorna `202 Accepted` porque o GitHub provisiona workflows de forma assíncrona. Consulte `GET /repos/{owner}/{repo}/code-scanning/default-setup` (ou verifique `sarifs/{sarif_id}` para `processing_status: "complete"`) antes de declarar a verificação concluída.

```bash
# 1. Enable CodeQL default setup with security-extended on a repo via REST API
gh api -X PATCH /repos/acme-org/billing-api/code-scanning/default-setup \
  -f state=configured \
  -f query_suite=security-extended \
  -f 'languages[]=java-kotlin'

# 2. Export all open Critical and High code scanning alerts across an organization
gh api --paginate "/orgs/acme-org/code-scanning/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.full_name, number: .number, rule: .rule.id, severity: .rule.security_severity_level, created: .created_at}'

# 3. Attach custom security configuration ID 42 to selected repositories
gh api -X POST /orgs/acme-org/code-security/configurations/42/attach \
  -f scope=selected \
  -F 'selected_repository_ids[]=1048576' \
  -F 'selected_repository_ids[]=2097152'
```

:::exam-lens Escolhendo a superfície de API correta no GH-500
Saiba quando recorrer a **REST** vs. **GraphQL** vs. **Actions**:
- Use **REST** (`/code-security/configurations`, `/code-scanning/default-setup`, `/code-scanning/alerts`, `/code-scanning/sarifs`, `/secret-scanning/alerts`, `/dependabot/alerts`) para alterar configurações, anexar configurações de segurança em massa, enviar SARIF externo e exportar alertas de verificação de código/segredos.
- Use **GraphQL** (`vulnerabilityAlerts` em `Repository`, além de metadados `repository.codeScanning` ou inventários de repositórios da org) quando uma única consulta aninhada precisar cruzar metadados do repositório (tópicos, visibilidade, linguagem principal, proprietários) com detalhes de avisos `securityVulnerability` do Dependabot.
- Use **workflows reutilizáveis do Actions** (`workflow_call`) ao padronizar etapas personalizadas de build do CodeQL entre repositórios com advanced setup.
:::

## Consultando contexto aninhado de vulnerabilidades com GraphQL

Para pipelines de relatórios de risco que cruzam atributos do repositório (visibilidade, status arquivado, linguagem principal) com severidade de avisos do Dependabot e versões corrigidas em menos viagens de ida e volta HTTP, a **GraphQL API do GitHub** (`https://api.github.com/graphql`) elimina dezenas de consultas REST por repositório. Compare abaixo as três superfícies principais de automação ao projetar ferramentas corporativas:

| Método de automação | Pontos fortes principais | Carga de trabalho típica de GHAS |
|---|---|---|
| **Workflows reutilizáveis do Actions (`workflow_call`)** | Centraliza builds personalizados, SHAs fixados de actions e `codeql-config.yml` compartilhado | Padronizar CodeQL avançado em repositórios de linguagens compiladas |
| **GitHub REST API** | Altera configurações da org, default setup, estados de alertas e envios de SARIF | Integração em massa, scripts de triagem de alertas, ingestão SARIF em CI externo |
| **GitHub GraphQL API** | Consultas aninhadas unindo metadados do repo, visibilidade e alertas do Dependabot | Exportações noturnas para data warehouse de riscos e painéis executivos de conformidade |

```bash
# Fetch open Dependabot vulnerability alerts with repository metadata via GraphQL
gh api graphql -f query='
  query($org: String!, $cursor: String) {
    organization(login: $org) {
      repositories(first: 50, after: $cursor, isArchived: false) {
        pageInfo { hasNextPage endCursor }
        nodes {
          name
          visibility
          vulnerabilityAlerts(first: 25, states: OPEN) {
            totalCount
            nodes {
              securityVulnerability {
                severity
                package { ecosystem name }
                advisory { ghsaId summary }
                firstPatchedVersion { identifier }
              }
            }
          }
        }
      }
    }
  }
' -f org="acme-org"
```

Filtrar `isArchived: false` diretamente dentro da consulta GraphQL evita desperdiçar pontos de limite de taxa (rate limit) e armazenamento de painel com repositórios descomissionados. Para organizações grandes, inspecione sempre `pageInfo { hasNextPage endCursor }`, respeite os cabeçalhos `X-RateLimit-Remaining` e `Retry-After` para observar limites de taxa primários e secundários do GitHub e autentique jobs automatizados com um **token de instalação de GitHub App** (restrito estritamente a `Organization administration` ou `Code scanning alerts` / `Vulnerability alerts`) em vez do token de acesso pessoal de um usuário individual.

:::warning Evite tokens de acesso pessoal vinculados a funcionários individuais para automação da org
Executar exportações noturnas de conformidade ou scripts de vinculação de configurações com o Personal Access Token (PAT) clássico de um engenheiro falha no instante em que esse engenheiro muda de equipe ou sai da empresa, além de frequentemente conceder acesso `repo` excessivamente amplo. Autentique automações de segurança da empresa e da organização com um **GitHub App** de privilégio mínimo instalado na organização.
:::

:::predict Preveja antes de verificar: seu script de automação chama `GET /orgs/acme-org/code-scanning/alerts?state=open` sem `--paginate` ou `per_page`, e sua organização tem na verdade 185 alertas abertos. Quantos alertas a única chamada de API retorna, e como você recupera todos os 185 com confiabilidade?
Uma única requisição sem paginação retorna apenas a primeira página padrão (**30 alertas**, ou até 100 se `per_page=100` for especificado). Para coletar todos os 185 alertas com confiabilidade, passe **`--paginate`** no `gh api` (ou siga o cabeçalho HTTP `Link: rel="next"` com `per_page=100`).
:::

Retornando à empresa de software em nuvem de 600 repositórios, a equipe de plataforma habilita o **default setup** por meio de uma configuração de segurança da organização em 520 repositórios padrão, migra os 80 serviços restantes em linguagens compiladas para um único **workflow CodeQL reutilizável** mantido centralmente e agenda um pipeline de automação via GitHub App usando consultas REST e GraphQL paginadas para alimentar painéis noturnos de risco sem exportações manuais em planilhas.
