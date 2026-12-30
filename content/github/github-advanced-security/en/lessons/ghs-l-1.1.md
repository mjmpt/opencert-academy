---
id: ghs-l-1.1
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-1.1]
lang: en
title: "GitHub Security suites, licensing tiers, and scanning architecture"
summary: "Distinguish baseline GitHub plan features from GitHub Secret Protection and GitHub Code Security, understand active committer licensing, and map where scanning workloads execute."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "About GitHub Advanced Security (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub Code Security", "GitHub Secret Protection"]
  - url: https://docs.github.com/en/code-security/getting-started/github-security-features
    title: "GitHub security features (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub security features", "Available for all GitHub plans"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["Study guide for Exam GH-500"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday morning procurement and audit review
A fintech engineering director is migrating 180 private repositories and 12 public SDK repositories onto GitHub Enterprise Cloud. Finance wants to limit paid add-on licenses to teams that actually need secret blocking and CodeQL analysis, while Compliance assumes every security tab feature is included automatically in the base Enterprise seat price. Before assigning repositories to security configurations, you need to separate what runs on every GitHub plan from what requires GitHub Secret Protection or GitHub Code Security.
:::

## How GitHub packages security capabilities

GitHub splits its security catalog into three tiers: baseline features included with every GitHub plan, **GitHub Secret Protection**, and **GitHub Code Security**. Historically, organizations purchased a single bundled license called GitHub Advanced Security (GHAS). As of the current product packaging, GitHub separates secret security and application code security into two standalone products available for GitHub Team and GitHub Enterprise Cloud organizations, while continuing to provide many scanning features at zero charge for public repositories on GitHub.com.

Understanding the boundary between baseline features and paid suites prevents architecture mistakes during repository onboarding. Baseline features such as `SECURITY.md` security policies, the **dependency graph**, **Dependabot alerts**, **Dependabot security updates**, and **Dependabot version updates** work across all GitHub plans, including private repositories on GitHub Free, GitHub Team, and GitHub Enterprise. You do not need to purchase either paid Advanced Security product to receive Dependabot vulnerability alerts or automated security update pull requests.

**GitHub Secret Protection** covers credential leak prevention and detection for private and internal repositories. It provides secret scanning across Git history, issues, pull requests, discussions, and wikis, along with push protection, partner validity checks, generic pattern detection, AI-powered secret detection, custom regex patterns, and delegated bypass workflows. **GitHub Code Security** covers vulnerability discovery and supply chain enforcement, including CodeQL code scanning, third-party SARIF uploads, Copilot Autofix for code scanning alerts, **dependency review** on pull requests, and premium Dependabot capabilities such as custom auto-triage rules.

| Capability | All GitHub plans (public and private) | Public repos on GitHub.com (free) | GitHub Secret Protection | GitHub Code Security |
|---|---|---|---|---|
| **Security policy (`SECURITY.md`) and advisories** | Included | Included | Included | Included |
| **Dependency graph and Dependabot alerts** | Included | Included | Included | Included |
| **Dependabot security and version updates** | Included | Included | Included | Included |
| **Secret scanning alerts and push protection** | Public only | Included | Included (private/internal) | Not included |
| **Custom secret patterns and delegated bypass** | Public (limited) / Paid orgs | Partial | Included | Not included |
| **CodeQL code scanning and SARIF upload** | Public only | Included | Not included | Included (private/internal) |
| **Dependency review and PR enforcement** | Public only | Included | Not included | Included (private/internal) |
| **Security Overview dashboards and campaigns** | Risk assessment only | N/A | Secret views and campaigns | Code and supply chain views and campaigns |

:::exam-lens Recognizing product boundaries on GH-500
Exam scenarios often test whether a requirement needs **GitHub Secret Protection**, **GitHub Code Security**, or no add-on license at all. If a private repository only needs dependency vulnerability alerts and automated version bumps, baseline Dependabot handles it on every plan. If a team wants pull request dependency review checks, CodeQL SAST, or SARIF ingestion in a private repository, they need **GitHub Code Security**. Blocking hardcoded tokens before they land in a private branch requires **GitHub Secret Protection**.
:::

## Repository visibility and licensing mechanics

Repository visibility directly changes what is enabled and what consumes a paid license. On GitHub.com, public repositories receive CodeQL analysis, dependency review, and secret scanning alerts without consuming paid add-on seats. In addition, GitHub runs partner secret scanning across all public repositories and public gists automatically to notify credential providers when keys leak in the open, and users have push protection enabled by default for their personal pushes to public repositories.

For private and internal repositories inside an organization on GitHub Team or GitHub Enterprise Cloud, GitHub bills **GitHub Secret Protection** and **GitHub Code Security** per **active committer**. An active committer is a user who authored a commit pushed to at least one repository with that product enabled during the past 90 days. A single developer who commits to ten protected repositories in the same enterprise consumes only one license for each enabled product they touch. Conversely, archiving or disabling the feature on a repository stops new commits from counting toward active committer totals after the 90-day sliding window ages out, while read-only reviewers, issue commenters, and security managers who inspect alerts without pushing code do not consume committer seats.

Organizations can also run a free **Secret risk assessment** from the organization Security tab before buying licenses. That assessment scans accessible repositories and reports the volume of exposed historical secrets without enabling ongoing push protection or alert workflows, giving leadership concrete evidence for license budgeting.

:::warning Licensing surprise with bots and multiple email aliases
Active committer metering tracks unique Git commit author email addresses linked to GitHub accounts (or unlinked commit emails when counting enterprise seats). Automated CI bots that push version bumps with separate author emails, or developers pushing with unverified personal email addresses in local Git config, can inflate active committer consumption if they are not mapped to their GitHub user accounts or consolidated.
:::

## Where scanning engines execute

GHAS features do not all run in the same compute environment. Separating **GitHub-managed service scans** from **runner-executed CI jobs** explains why some features start working within seconds of toggling a setting while others require workflow minutes and build tooling.

1. **GitHub-hosted platform services**: The dependency graph parser, Dependabot alert matching against the GitHub Advisory Database, Dependabot pull request creation, secret scanning across commits and non-code surfaces (issues, PRs, wikis, discussions), and push protection pre-receive checks execute directly on GitHub's managed infrastructure. Push protection evaluates incoming Git objects synchronously during `git push` before updating remote refs, so it adds no GitHub Actions workflow wait time and requires no `.github/workflows/*.yml` file.
2. **GitHub Actions and external CI runners**: **CodeQL code scanning** (both default setup and advanced setup), third-party static analysis tools emitting **SARIF** files, the **Dependency Review Action** (`actions/dependency-review-action`), and build-time **Dependency Submission API** snapshots execute inside CI runners. Compiled languages such as Java, C#, C/C++, Go, and Swift often require a full build step during CodeQL analysis so the extractor can trace compiler invocations, which consumes Actions minutes or self-hosted runner capacity.

:::predict Predict before checking: an organization enables GitHub Secret Protection on a private monorepo, and a developer asks why no `.github/workflows/` file appeared and whether the scan will consume their monthly GitHub Actions runner minutes. What is the accurate answer?
Secret scanning and push protection run as **GitHub platform services**, not as GitHub Actions workflows. No workflow YAML file is required, and secret scanning or push protection checks consume zero GitHub Actions minutes. By contrast, enabling CodeQL default or advanced setup or the Dependency Review Action does run jobs on GitHub Actions runners (or external CI) and consumes runner capacity.
:::

## Inspecting security status with the GitHub CLI

Administrators audit repository visibility, plan features, and current security enablement programmatically using the `gh` CLI and the REST API before applying organization-wide policies. The commands below inspect an organization's repository security settings and update a single repository's configuration.

```bash
# Inspect security_and_analysis status for a repository
gh api repos/octo-fintech/payments-api \
  --jq '{visibility: .visibility, security_and_analysis: .security_and_analysis}'

# Check whether vulnerability alerts (Dependabot alerts) are active (HTTP 204 = enabled, 404 = disabled)
gh api -i repos/octo-fintech/payments-api/vulnerability-alerts

# Enable secret scanning and push protection on a private repository via REST API
gh api --method PATCH repos/octo-fintech/payments-api \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled'
```

In the JSON response from `repos/{owner}/{repo}`, the `security_and_analysis` object exposes individual keys such as `secret_scanning`, `secret_scanning_push_protection`, `secret_scanning_non_provider_patterns`, `secret_scanning_ai_detection`, and `dependabot_security_updates`. Notice that `vulnerability-alerts` uses a separate dedicated endpoint returning `204 No Content` when enabled because Dependabot alerts belong to the baseline platform tier rather than a paid Advanced Security product.

## Resolving the Monday procurement review

Applying this architecture to the fintech migration gives finance and compliance a clean deployment plan:

- **12 public SDK repositories**: Leave paid licenses unassigned because public repositories on GitHub.com receive CodeQL, dependency review, and secret scanning at no add-on cost.
- **All 180 private repositories**: Enable baseline Dependabot alerts and Dependabot security updates across the entire organization at zero additional license cost.
- **Private repositories holding cloud keys, payment tokens, or regulated code**: Apply **GitHub Secret Protection** to stop hardcoded credentials at push time and **GitHub Code Security** where teams need CodeQL SAST and pull request dependency review gates.
- **Runner capacity planning**: Budget GitHub Actions minutes or self-hosted runners specifically for CodeQL builds and `dependency-review-action` checks, while relying on GitHub's native platform infrastructure for push protection, secret scanning, and Dependabot alerts.
