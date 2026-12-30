---
id: ghs-l-3.4
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-3.4]
lang: en
title: "Supply chain policies, Dependabot permissions, webhooks, and SIEM integrations"
summary: "Govern supply chain security across organizations with custom security configurations, isolate Dependabot secrets and private registry access, and integrate Dependabot webhooks and APIs with external SIEM and ticketing systems."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/securing-your-organization/enabling-security-features-in-your-organization/applying-a-custom-security-configuration
    title: "Applying a custom security configuration (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Applying a custom security configuration"]
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-alerts/about-dependabot-alerts
    title: "Dependabot alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot alerts", "GitHub Advisory Database"]
  - url: https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference
    title: "Dependabot options reference (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot options reference", "package-ecosystem"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-organization security governance and SIEM integration project
A financial services group operates 240 repositories across three GitHub Enterprise Cloud organizations. Private npm and Maven packages live inside an internal Artifactory registry unreachable from public internet runners, while the central SOC requires real-time Dependabot alert events forwarded into Jira and Splunk. Meanwhile, several teams keep disabling Dependabot alerts on legacy repositories or storing registry tokens inside regular Actions secrets where Dependabot cannot read them.
:::

## Standardizing supply chain policies with Security configurations

Managing dependency settings individually across 240 repositories invites drift. Organization owners and **security managers** govern supply chain features centrally under organization **Settings** -> **Advanced Security** -> **Configurations**:

- **GitHub-recommended configuration**: Applies GitHub's baseline defaults across selected repositories (enabling Dependency graph, Dependabot alerts, Dependabot security updates, and core Advanced Security features appropriate to repo visibility and licenses).
- **Custom security configurations**: Let administrators set exact states (`Enabled`, `Disabled`, `Not set`) and **enforcement locks** across supply chain controls:
  - **Dependency graph** and **Automatic dependency submission** (for supported ecosystems)
  - **Dependabot alerts**
  - **Dependabot security updates** and **Grouped security updates**
  - **Secret Protection** and **Code Security** settings in the same unified policy object
- **Default policy for new repositories**: Assign a custom configuration as the default for newly created private/internal or public repositories, and mark non-negotiable rules as **Enforced** so repository admins cannot override them locally.

| Governance mechanism | Scope | Key capability | Enforcement power |
|---|---|---|---|
| **Custom security configuration** | Organization repositories (current and newly created) | Uniform enablement of Dependency graph, Dependabot alerts, security updates, and grouped security updates | Supports locking settings (`Enforced`) against local repo admin changes |
| **Enterprise security policies** | Multiple organizations under GitHub Enterprise | Controls feature availability, self-hosted/Actions runner policies, and org-wide defaults | Restricts or mandates baseline capabilities across orgs |
| **Dependabot auto-triage rules** | Organization-wide alert stream | Auto-dismisses or flags alerts matching CVE, CWE, severity, EPSS, or scope criteria | Automates consistent triage rules without per-repo edits |
| **Repository rulesets** | Branches across selected repos or org | Requires `Dependency Review` status check before PR merge | Blocks merge until `actions/dependency-review-action` passes |

## Managing Dependabot permissions, secrets, and private registries

A frequent operational failure occurs when teams store Artifactory or private npm credentials under **Actions secrets** and expect Dependabot to authenticate with them. **Dependabot maintains its own isolated secrets store** so automated dependency updates do not share arbitrary CI deployment secrets:

1. **Dependabot secrets (`Settings` -> `Secrets and variables` -> `Dependabot`)**: Add credentials at the **repository** or **organization** level (scoped to selected private/all repositories). Reference them inside `.github/dependabot.yml` under the `registries` section using `${{secrets.ARTIFACTORY_TOKEN}}`.
2. **Untrusted PR token restrictions (`GITHUB_TOKEN`)**: When Dependabot opens a pull request, workflows triggered by `pull_request` receive a **read-only `GITHUB_TOKEN`** and do **not** receive access to regular GitHub Actions repository secrets (preventing a compromised upstream dependency's install script from exfiltrating deployment keys during PR CI). Workflows that explicitly need secrets on Dependabot PRs must store non-privileged test tokens in **Dependabot secrets** (accessible to Dependabot-triggered workflows only under specific secure configurations) or move privileged steps to `pull_request_target` with strict checkout safeguards.
3. **Private network access via self-hosted runners**: If your internal Artifactory or Nexus server sits inside a private VPC with no public endpoint, configure **Dependabot on Actions** using **self-hosted runners** (or GitHub Actions larger runners connected via Azure/AWS private networking) under repository or organization Dependabot settings so Dependabot update jobs run inside your private network perimeter.

Below is an example `.github/dependabot.yml` fragment authenticating to an internal Artifactory npm registry using an organization **Dependabot secret**:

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

:::warning Mixing up Actions secrets and Dependabot secrets
If a repository already has `ARTIFACTORY_NPM_TOKEN` saved under **Actions** secrets, `.github/dependabot.yml` will fail to authenticate with a `401 Unauthorized` or missing-secret error until you add `ARTIFACTORY_NPM_TOKEN` specifically under **Dependabot** secrets (or share an organization-level Dependabot secret with that repository).
:::

## Integrating supply chain events via webhooks, REST, and GraphQL

To feed Splunk, Jira, or ServiceNow automatically without polling every repository every five minutes, combine **GitHub webhooks** for real-time events with **REST** or **GraphQL APIs** for reconciliation:

- **Webhooks**: Subscribe an organization or GitHub App webhook to **`dependabot_alert`** (fires on `created`, `dismissed`, `fixed`, `reopened`, `auto_dismissed`, `auto_reopened`), **`repository_vulnerability_alert`**, and **`security_advisory`** events. Verify the `X-Hub-Signature-256` HMAC header on your ingestion service before creating Jira tickets or Splunk events.
- **REST API reconciliation**: Schedule a periodic reconciliation job querying `GET /orgs/{org}/dependabot/alerts` (or `GET /enterprises/{enterprise}/dependabot/alerts` at enterprise scale) using a **GitHub App** installation token granted **`Dependabot alerts: read`** permission rather than a broad personal access token.
- **GraphQL API**: Query `repository.vulnerabilityAlerts` when you need nested dependency manifest paths, security advisory details, and repository metadata in a single round trip.

:::exam-lens Least-privilege integration token choice
When GH-500 asks how to connect an external ticketing or SIEM platform to Dependabot alerts across 200+ repositories, prefer a **GitHub App** (with fine-grained read-only permissions such as `Dependabot alerts: read` and `Secret scanning alerts: read` plus webhook subscriptions) over a user **Personal Access Token (PAT)**. A GitHub App is not tied to an employee's account lifecycle, provides higher rate limits, and enforces narrow repository/organization permissions.
:::

## Auditing policies and alert integrations with the GitHub CLI

Administrators verify security configuration attachment, inspect Dependabot secrets, and test organization alert queries before handing endpoints over to the SOC automation team:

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

Notice that `orgs/{org}/dependabot/secrets` returns metadata (`name`, `visibility`, `updated_at`) without exposing secret values, letting auditors verify credential rotation hygiene safely.

:::predict Predict before checking: an organization creates a **Custom security configuration** with `Dependabot alerts: Enabled` and marks it **Enforced**, then applies it to all 240 repositories. A repository admin later opens repository Settings and tries to disable Dependabot alerts on one legacy microservice. What happens?
The toggle is **locked** in repository Settings (and blocked via the REST API). Because the organization security configuration enforces `Dependabot alerts: Enabled`, a repository administrator cannot disable it locally; only an organization owner or security manager modifying or unassigning the organization configuration can change that state.
:::

## Delivering the financial group's governance design

Bringing all four pieces together satisfies both Security Operations and Engineering:

- **Prevent drift with enforced Security Configurations**: Create an organization **Custom security configuration** with Dependency graph, Dependabot alerts, Dependabot security updates, and grouped security updates enabled and **Enforced**, and set it as the default for new repositories across all three organizations.
- **Keep Artifactory tokens isolated and reachable**: Store `ARTIFACTORY_NPM_TOKEN` and Maven credentials under organization **Dependabot secrets**, reference them in `dependabot.yml` `registries`, and run Dependabot on **self-hosted Actions runners** inside the corporate network.
- **Stream alerts to Jira and Splunk securely**: Install a dedicated **GitHub App** subscribed to `dependabot_alert` webhooks (verified via `X-Hub-Signature-256`) backed by scheduled reconciliation against `/enterprises/{enterprise}/dependabot/alerts` using least-privilege read permissions.
