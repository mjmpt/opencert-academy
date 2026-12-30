---
id: ghs-l-6.1
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-6.1]
lang: en
title: "Rolling out GitHub Security suites across enterprise, organization, and repositories"
summary: "Plan staged rollouts of GitHub Code Security and GitHub Secret Protection across enterprise, organization, and repository tiers, accounting for GHEC and GHES architectural differences."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "About GitHub Advanced Security (GitHub Docs)"
    checked: 2026-12-30
    expect: ["about github advanced security"]
  - url: https://docs.github.com/en/code-security/security-overview/about-security-overview
    title: "Security overview (GitHub Docs)"
    checked: 2026-12-30
    expect: ["security overview"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security"
    checked: 2026-12-30
    expect: ["study guide for exam gh-500"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Enterprise security rollout across cloud and on-premises environments
A global manufacturing enterprise operates 14 organizations on GitHub Enterprise Cloud (GHEC) alongside an air-gapped GitHub Enterprise Server (GHES) appliance running proprietary embedded firmware repositories. Leadership purchased standalone **GitHub Secret Protection** seats for all 1,200 developers and **GitHub Code Security** seats for the 450 engineers building customer-facing platforms. The platform team needs a phased rollout plan that respects license boundaries, distinguishes public vs. private repository entitlements, and accounts for GHES infrastructure constraints.
:::

## Understanding GitHub Security suites and licensing scope

GitHub delivers its application security capabilities through two modular security products (previously bundled exclusively as **GitHub Advanced Security**, or GHAS):

- **GitHub Secret Protection**: Covers secret scanning alerts, push protection, validity checks for supported partner tokens, custom secret patterns, and AI-assisted generic password detection.
- **GitHub Code Security**: Covers CodeQL and third-party SARIF code scanning, Copilot Autofix, Dependabot security updates and auto-triage rules, and Dependency Review enforcement.

Both suites license consumption by **active committers** over a trailing **90-day** window across **private and internal repositories** where the product is enabled. If one developer commits to five enabled private repositories inside the same enterprise, GitHub counts that developer as a **single** licensed committer seat. On GitHub.com, **public repositories** receive core code scanning, secret scanning, and dependency security features at no additional license cost without consuming paid seats.

Because GitHub offers Code Security and Secret Protection independently, an enterprise can enable **Secret Protection** broadly across every organization (to stop credential leaks everywhere) while scoping **Code Security** to high-risk application organizations or phased rollout waves.

## Multi-tier rollout hierarchy: enterprise, organization, and repository

Rolling out security suites one repository at a time creates configuration drift and leaves newly created repositories unprotected. Instead, GitHub structures administration across three nested tiers:

1. **Enterprise level**: Enterprise owners monitor total active committer consumption, define **enterprise security policies** (controlling whether organizations may enable Code Security or Secret Protection, or disallowing them on specific orgs), and create **enterprise security configurations** that can be published to member organizations.
2. **Organization level**: Organization owners and **Security Managers** create or apply **security configurations** (such as *GitHub recommended* or custom configurations) across all repositories, selected repository groups, or newly created repositories by default. They track adoption, alert trends, and coverage gaps in **Security Overview**.
3. **Repository level**: Repository administrators enable or customize features (for example, switching CodeQL from default setup to an advanced `.github/workflows/codeql.yml` workflow) unless an organization or enterprise security configuration explicitly locks those settings via enforcement.

A proven enterprise rollout sequence runs in four stages:

1. **Baseline visibility (Week 1)**: Enable **Security Overview** and dependency graph across target organizations, and estimate active committer counts from **Enterprise Settings > Billing** (or via REST API) before flipping enforcement toggles.
2. **Push-time credential defense (Weeks 2 to 3)**: Roll out **Secret Protection** with **Push Protection** on private and internal repositories first so new leaks stop immediately while teams triage historical secret alerts.
3. **Non-blocking Code Security pilot (Weeks 4 to 6)**: Enable **Code Security** (starting with CodeQL **default setup** and `default` query suite) on pilot repositories without merge-blocking rulesets, verifying runner capacity and Autofix adoption.
4. **Enforcement and campaigns (Week 7+)**: Attach branch **rulesets** blocking High/Critical newly introduced alerts on `main`, enable **delegated alert dismissal**, and launch **security campaigns** to burn down legacy alerts.

:::exam-lens Public vs. private repository behavior
Remember how visibility changes feature availability and licensing on GH-500. On GitHub.com, **public repositories** include CodeQL scanning, secret scanning, and Dependency Review without paid seats, whereas **private and internal repositories** require active **GitHub Code Security** or **GitHub Secret Protection** licenses per 90-day active committer. Note also that **enterprise-only features** such as enterprise security overview and custom enterprise governance rulesets still require enterprise licensing tiers.
:::

## Comparing GitHub Enterprise Cloud (GHEC) and GitHub Enterprise Server (GHES)

While both GHEC and GHES share the same core CodeQL, Secret Protection, and Dependabot workflows, self-hosted GHES environments introduce operational dependencies that change how administrators roll out and maintain security features.

| Operational capability | GitHub Enterprise Cloud (GHEC) | GitHub Enterprise Server (GHES) |
|---|---|---|
| **Actions runner hosting** | GitHub-hosted standard and larger runners available immediately | Self-hosted Actions runners must be provisioned and sized for CodeQL RAM/CPU |
| **CodeQL CLI and query updates** | Automatic via `github/codeql-action` and default setup | Requires periodic CodeQL action bundle sync or offline bundle upload in air-gapped networks |
| **GitHub Advisory Database** | Live synchronization automatically | Syncs via **GitHub Connect**; fully air-gapped appliances require manual advisory bundle import |
| **AI-powered features (Copilot Autofix, AI secret detection)** | Available natively via GitHub cloud services (when enabled by policy) | Requires supported GHES version and cloud connectivity / Copilot integration policies; unavailable in strictly air-gapped offline appliances |
| **Standalone modular SKUs** | GitHub Code Security and Secret Protection available independently | Supported on recent GHES releases (3.17+); older GHES versions use unified GHAS licensing |
| **Secret scanning partner validity checks** | Enabled directly over HTTPS | Requires outbound connectivity (or GitHub Connect / proxy rules) to reach external partner verification endpoints |

On **GHES**, capacity planning is the single biggest rollout constraint. Enabling CodeQL default setup across 500 repositories simultaneously without provisioning enough self-hosted Actions runners queues builds for hours. Administrators stagger rollout across organization batches, size self-hosted runners with sufficient RAM (at least 16 GB to 32 GB for large C++ or Java monorepos), and pre-cache the CodeQL bundle on runner images or internal package registries when outbound internet access is restricted.

:::warning Air-gapped GHES and cloud-dependent features
In an isolated or air-gapped GHES deployment with no outbound HTTPS connection to GitHub.com, automatic **GitHub Connect** synchronization, live **partner validity checks** for secret scanning, and cloud-hosted **Copilot Autofix** services cannot reach external endpoints. Plan manual CodeQL bundle and Advisory Database sync schedules, and rely on deterministic CodeQL analysis and internal remediation guides on air-gapped appliances.
:::

## Tracking rollout coverage with Security Overview

During an organization or enterprise rollout, **Security Overview** serves as the central control plane. From **Organization > Security > Overview** (or **Enterprise > Code Security**), Security Managers inspect four primary views:

- **Coverage view**: Shows which repositories have Code Security (CodeQL default or advanced setup), Secret Protection, Push Protection, Dependabot alerts, and Dependency Review enabled versus disabled.
- **Risk view**: Displays open alert counts across all three pillars (`Code scanning`, `Secret scanning`, `Dependabot`) filterable by team, repository visibility, severity, or alert age.
- **Alerts views**: Lists cross-repository alerts so Security Managers can launch **security campaigns** or spot systemic weaknesses (for example, `CWE-79` across 20 frontend repos).
- **Metrics / Enablement trends**: Tracks alert open vs. close velocity, secret push-protection blocks, and bypass rates over time.

```bash
# Check organization Code Security coverage summary via GitHub CLI
gh api /orgs/acme-mfg/code-security/configurations \
  --jq '.[] | {id, name, target_type, code_scanning_default_setup, secret_scanning, secret_scanning_push_protection}'
```

:::predict Predict before checking: your enterprise has 300 developers committing to private repos in `org-web` (where only Secret Protection is enabled) and 100 of those same developers also commit to private repos in `org-core` (where both Secret Protection and Code Security are enabled). How many **Secret Protection** seats and how many **Code Security** seats are consumed across the enterprise?
The enterprise consumes **300** Secret Protection seats (counting unique active committers across both orgs without double-counting the 100 overlapping developers) and **100** Code Security seats (only the developers committing to repositories where Code Security is enabled).
:::

Returning to the global manufacturing rollout, the platform team enables **Secret Protection** across all 14 GHEC organizations first, staggers **Code Security** default setup across pilot repositories, and configures scheduled offline CodeQL and Advisory Database bundle imports alongside dedicated 32 GB self-hosted Actions runners for the air-gapped GHES firmware environment.
