---
id: ghs-l-6.4
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-6.4]
lang: en
title: "Automating CodeQL workflows and security governance via REST and GraphQL APIs"
summary: "Scale CodeQL across hundreds of repositories using bulk default setup and reusable Actions workflows, and automate security posture and SARIF pipelines with GitHub REST and GraphQL APIs."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/code-scanning/enabling-code-scanning/configuring-default-setup-for-code-scanning-at-scale
    title: "Configuring default setup for code scanning at scale (GitHub Docs)"
    checked: 2026-12-30
    expect: ["configuring default setup for code scanning at scale"]
  - url: https://docs.github.com/en/code-security/security-overview/about-security-overview
    title: "Security overview (GitHub Docs)"
    checked: 2026-12-30
    expect: ["security overview"]
  - url: https://docs.github.com/en/code-security/code-scanning/creating-an-advanced-setup-for-code-scanning/customizing-your-advanced-setup-for-code-scanning
    title: "Workflow configuration options for code scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["workflow configuration options for code scanning"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Managing CodeQL and compliance reporting across 600 repositories
A cloud software company has 600 repositories split across three GitHub organizations. Managing 600 separate `.github/workflows/codeql.yml` files manually creates maintenance chaos whenever CodeQL action versions upgrade, and leadership wants an automated nightly export of all open Critical/High CodeQL and Dependabot alerts into an internal risk warehouse. Combining centrally governed **reusable workflows**, bulk **default setup** APIs, and paginated **REST and GraphQL** queries scales both scanning and governance cleanly.
:::

## Scaling CodeQL: bulk default setup vs. reusable workflows

Organizations running hundreds of repositories should avoid copy-pasting identical `.github/workflows/codeql.yml` files manually. Instead, pair two centralized patterns:

1. **Default setup at scale (for standard repos)**: Use an organization **Security Configuration** (or the Code Scanning Default Setup REST API) to enable and manage CodeQL across eligible repositories with zero YAML files. GitHub handles CodeQL engine updates, language detection, and scheduled cadence automatically.
2. **Centrally managed reusable workflows (`workflow_call`) + shared `codeql-config.yml` (for advanced repos)**: For repositories needing custom build flags, self-hosted runners, or custom query packs, place one versioned reusable workflow inside a central governance repository (such as `acme-org/security-workflows/.github/workflows/reusable-codeql.yml@v2`) and a central CodeQL config (`.github/codeql/org-config.yml`). Individual repositories commit a minimal 12-line caller workflow that inherits every update when `@v2` advances.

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

Notice the `permissions` block on the caller job: reusable workflows cannot raise permissions above what the caller explicitly grants, so `security-events: write` must be declared in the caller (or workflow default) for SARIF upload to succeed.

Inside the central governance repository (`acme-org/security-workflows/.github/workflows/reusable-codeql.yml`), the reusable callee defines `on.workflow_call` inputs (`language`, `build-mode`, `build-command`) and pins exact vetted SHA or version tags for `actions/checkout`, `github/codeql-action/init`, and `github/codeql-action/analyze`. Pinning third-party or CodeQL actions by full commit SHA inside the central workflow protects every calling repository against upstream supply-chain tampering while giving AppSec engineers one single file to patch when upgrading runners or query suites.

## Automating security configuration and CodeQL via REST API

GitHub exposes dedicated REST API endpoints across enterprise, organization, and repository scopes to automate provisioning, configuration attachment, SARIF ingestion, and alert tracking:

| Automation task | REST API endpoint | Required scope / permission |
|---|---|---|
| **List org security configurations** | `GET /orgs/{org}/code-security/configurations` | `read:org` / Organization security manager |
| **Attach configuration to repos** | `POST /orgs/{org}/code-security/configurations/{configuration_id}/attach` | `write:org` / Organization owner |
| **Configure CodeQL default setup** | `PATCH /repos/{owner}/{repo}/code-scanning/default-setup` | `security_events` write / repo admin |
| **List enterprise code scanning alerts** | `GET /enterprises/{enterprise}/code-scanning/alerts` | `security_events` read / enterprise owner |
| **List organization code scanning alerts** | `GET /orgs/{org}/code-scanning/alerts` | `security_events` read / security manager |
| **Check SARIF upload status** | `GET /repos/{owner}/{repo}/code-scanning/sarifs/{sarif_id}` | `security_events` read |
| **Update or dismiss an alert** | `PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}` | `security_events` write |

When automating across hundreds of repositories, always follow two API engineering practices:

- **Use pagination (`--paginate` or `Link` headers)**: Most list endpoints default to 30 items per page (max `per_page=100`). Passing `--paginate` in `gh api` walks every page automatically.
- **Check asynchronous job status**: Attaching a security configuration or enabling CodeQL default setup returns `202 Accepted` because GitHub provisions workflows asynchronously. Poll `GET /repos/{owner}/{repo}/code-scanning/default-setup` (or check `sarifs/{sarif_id}` for `processing_status: "complete"`) before declaring verification complete.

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

:::exam-lens Choosing the right API surface on GH-500
Know when to reach for **REST** vs. **GraphQL** vs. **Actions**:
- Use **REST** (`/code-security/configurations`, `/code-scanning/default-setup`, `/code-scanning/alerts`, `/code-scanning/sarifs`, `/secret-scanning/alerts`, `/dependabot/alerts`) for mutating settings, bulk-attaching security configurations, uploading external SARIF, and exporting code/secret scanning alerts.
- Use **GraphQL** (`vulnerabilityAlerts` on `Repository`, plus `repository.codeScanning` metadata or org repository inventories) when a single nested query needs repository metadata (topics, visibility, primary language, owners) joined with Dependabot `securityVulnerability` advisory details.
- Use **reusable Actions workflows** (`workflow_call`) when standardizing custom CodeQL build steps across advanced-setup repositories.
:::

## Querying nested vulnerability context with GraphQL

For risk reporting pipelines that join repository attributes (visibility, archived status, primary language) with Dependabot advisory severity and patched versions in fewer HTTP round-trips, the GitHub **GraphQL API** (`https://api.github.com/graphql`) eliminates dozens of per-repository REST lookups. Compare the three primary automation surfaces below when designing enterprise tooling:

| Automation method | Primary strengths | Typical GHAS workload |
|---|---|---|
| **Reusable Actions workflows (`workflow_call`)** | Centralizes custom builds, pinned action SHAs, and shared `codeql-config.yml` | Standardizing advanced CodeQL across compiled-language repos |
| **GitHub REST API** | Mutates org configurations, default setup, alert states, and SARIF uploads | Bulk onboarding, alert triage scripts, external CI SARIF ingestion |
| **GitHub GraphQL API** | Nested queries joining repo metadata, visibility, and Dependabot alerts | Nightly risk warehouse exports and executive compliance dashboards |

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

Filtering `isArchived: false` directly inside the GraphQL query avoids wasting rate-limit points and dashboard storage on decommissioned repositories. For large organizations, always inspect `pageInfo { hasNextPage endCursor }`, honor `X-RateLimit-Remaining` and `Retry-After` headers to respect GitHub primary and secondary rate limits, and authenticate automated jobs with a **GitHub App installation token** (scoped strictly to `Organization administration` or `Code scanning alerts` / `Vulnerability alerts`) rather than an individual user's personal access token.

:::warning Avoid personal access tokens tied to individual employees for org automation
Running nightly compliance exports or configuration attachment scripts with an engineer's classic Personal Access Token (PAT) breaks the moment that engineer changes teams or leaves the company, and often grants overly broad `repo` access. Authenticate enterprise and organization security automation with a least-privilege **GitHub App** installed on the organization.
:::

:::predict Predict before checking: your automation script calls `GET /orgs/acme-org/code-scanning/alerts?state=open` without `--paginate` or `per_page`, and your organization actually has 185 open alerts. How many alerts does the single API call return, and how do you retrieve all 185 reliably?
A single unpaginated request returns only the default first page (**30 alerts**, or up to 100 if `per_page=100` is specified). To collect all 185 alerts reliably, pass **`--paginate`** in `gh api` (or follow the HTTP `Link: rel="next"` header with `per_page=100`).
:::

Returning to the 600-repository cloud software company, the platform team enables **default setup** through an organization security configuration across 520 standard repositories, migrates the remaining 80 compiled-language services to one centrally maintained **reusable CodeQL workflow**, and schedules a GitHub App automation pipeline using paginated REST and GraphQL queries to feed nightly risk dashboards without manual spreadsheet exports.
