---
id: ghs-l-2.1
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-2.1]
lang: en
title: "Enabling and configuring GitHub Secret Protection across repositories and organizations"
summary: "Deploy GitHub Secret Protection at repository, organization, and enterprise levels, understand scanning coverage across Git history and non-code surfaces, and distinguish partner, generic, and AI-detected patterns."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
    title: "Secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Secret scanning", "entire Git history"]
  - url: https://docs.github.com/en/code-security/getting-started/github-security-features
    title: "GitHub security features (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub security features", "Available for all GitHub plans"]
  - url: https://docs.github.com/en/code-security/securing-your-organization/enabling-security-features-in-your-organization/applying-a-custom-security-configuration
    title: "Applying a custom security configuration (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Applying a custom security configuration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident postmortem on hidden credential sprawl
An enterprise platform team migrated 90 legacy repositories from an internal Git server into GitHub Enterprise Cloud. Developers had already scrubbed `.env` files from the default `main` branch, so leadership assumed no secrets remained. Two weeks later, a free **Secret risk assessment** uncovered 34 hardcoded cloud tokens inside old release branches, closed pull request descriptions, and an unmaintained repository wiki. Enabling secret protection only on `main` or only for new commits would have left every historical leak undetected.
:::

## What GitHub Secret Protection scans

**GitHub Secret Protection** (formerly bundled inside GitHub Advanced Security as secret scanning) detects hardcoded credentials across repositories before attackers can harvest them. Unlike static code analyzers that inspect only the latest snapshot of source files on a default branch, secret scanning evaluates a repository's **entire Git history across all branches**, plus non-code collaboration surfaces where engineers routinely paste configuration snippets during incident debugging:

- **Git commit history across every branch and tag**: Evaluates both active feature branches and orphaned or merged commits.
- **Issues**: Titles, descriptions, and comments across both open and closed historical issues.
- **Pull requests**: Titles, descriptions, and review comments.
- **GitHub Discussions and Wikis**: Markdown pages and discussion threads where setup instructions often include sample tokens.
- **Secret gists**: Evaluated for public/partner secret scanning protections where applicable.

When GitHub adds a new partner or generic secret pattern to its detector catalog, it periodically rescans enabled repositories automatically so older commits are checked against newly supported credential formats without manual re-triggers. Note that public repositories on GitHub.com also participate in **partner secret scanning** automatically, where GitHub scans commits, gists, and public artifacts and notifies the issuing cloud or SaaS partner directly so compromised public tokens can be revoked quickly. In private and internal repositories, Secret Protection surfaces those findings directly to repository administrators and security managers without sending private repository code externally.

## Partner patterns, generic patterns, and AI detection

Secret Protection relies on multiple complementary detection layers rather than one regex table. Each pattern family balances precision, false-positive rate, and provider support:

| Pattern category | How patterns are defined | Typical credentials detected | Availability and enablement notes |
|---|---|---|---|
| **Partner patterns** | Authored with cloud and SaaS providers in the GitHub secret scanning partner program | AWS keys, Azure tokens, GitHub PATs, Stripe keys, Slack tokens, npm tokens | Enabled automatically with Secret Protection; supports partner alerts on public repos and validity checks for participating partners |
| **Generic (non-provider) patterns** | High-entropy or structured formats not tied to a single vendor | Private keys (RSA, EC, SSH), database connection strings, bearer tokens | Requires enabling non-provider / generic pattern scanning in repository or organization security configuration |
| **AI-detected secrets** | Copilot-backed classifier detecting unstructured passwords and arbitrary secrets | Generic passwords, internal bearer strings lacking fixed prefixes | Opt-in toggle under Secret Protection settings for organizations with Secret Protection |
| **Custom patterns** | Organization, repository, or enterprise regex rules defined by your team | Internal service tokens, proprietary API keys, custom JWT prefixes | Configured manually or drafted with Copilot regex assistance; tested with dry runs before alert generation |

:::exam-lens Separating partner alerts from private secret protection
On GH-500, remember the distinction between **public repository partner scanning** and **GitHub Secret Protection for private/internal repositories**. GitHub scans public repositories and public gists automatically to notify **partners** (notifying the cloud provider so they can revoke or warn the customer) even without a paid license. User alerts on public repositories are free too, whereas scanning private and internal repositories with user alerts, generic patterns, AI detection, custom patterns, and delegated bypass requires **GitHub Secret Protection**.
:::

## Enabling Secret Protection at repository and organization scale

You can enable Secret Protection on an individual repository or govern hundreds of repositories consistently through **Security configurations** at the organization level:

1. **Repository level**: Navigate to the repository's **Settings** tab, open **Security and quality** (or **Code security** depending on UI view) then **Advanced Security**, and enable **Secret Protection** (and optionally **Push protection**, **Generic/non-provider patterns**, and **AI-detected secret scanning**).
2. **Organization Security Configurations**: Under organization **Settings** -> **Advanced Security** -> **Configurations**, administrators can apply the **GitHub-recommended** security configuration or create a **Custom security configuration**. A custom configuration specifies exact states (`Enabled`, `Disabled`, or `Not set`) for Secret Protection, Push Protection, Validity checks, Generic patterns, and AI detection, plus whether the configuration applies automatically as the default for **all newly created repositories** or only selected public/private/internal repositories.
3. **Secret risk assessment (pre-purchase or rollout audit)**: Before turning on organization-wide alerting, organization owners or security managers on GitHub Team or Enterprise can open the organization **Security and quality** tab -> **Assessments** -> **Scan your organization** to generate a free report quantifying exposed secrets across repositories.

:::warning Enabling alerts without enforcing policy across new repos
Turning on Secret Protection one repository at a time creates coverage gaps whenever a developer creates a new microservice repository on Friday afternoon. Always attach a default **Security configuration** for newly created private and internal repositories in organization settings, and mark critical settings as **Enforced** if repository admins should not be allowed to disable them locally.
:::

## Configuring Secret Protection with the GitHub CLI and REST API

Platform engineering teams automate repository onboarding and verify configuration drift across repositories using `gh api`. Note that disabling and re-enabling options through the REST API respects organization enforcement rules: if an organization security configuration enforces Secret Protection, a repository admin cannot turn it off locally.

```bash
# Enable Secret Protection, push protection, non-provider patterns, and AI detection on one repository
gh api --method PATCH repos/octo-platform/billing-service \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_non_provider_patterns][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_ai_detection][status]=enabled'

# Audit all repositories in an organization where secret scanning is currently disabled
gh api --paginate orgs/octo-platform/repos \
  --jq '.[] | select(.archived == false and .security_and_analysis.secret_scanning.status != "enabled") | {name: .name, visibility: .visibility, secret_scanning: .security_and_analysis.secret_scanning.status}'
```

When querying `orgs/{org}/repos`, filtering out `.archived == false` keeps remediation lists focused on active development repositories, though you should still scan archived repositories once during migration if they hold live production credentials.

:::predict Predict before checking: your organization creates a custom security configuration enabling Secret Protection and sets it as the default for new private repositories, but leaves **Non-provider patterns** set to `Not set`. What happens when a developer commits an unprefixed RSA private key (`-----BEGIN RSA PRIVATE KEY-----`) to a newly created private repository?
Because **Non-provider (generic) patterns** is `Not set` (disabled by default unless explicitly enabled), Secret Protection will detect partner-prefixed tokens (like `ghp_` or `AKIA...`) but will **not** flag generic structured secrets such as private keys or connection strings until non-provider pattern scanning is enabled in the security configuration or repository settings.
:::

## Closing the legacy migration gap

Applying Secret Protection systematically prevents the hidden sprawl found in the postmortem:

- **Scan the entire history once on onboarding**: Enabling Secret Protection automatically inspects every historical branch, commit, issue, PR description, and wiki in the 90 migrated repositories, surfacing the 34 hidden tokens immediately.
- **Turn on generic and AI patterns for high-risk apps**: Include non-provider patterns (for private keys and database URLs) and AI detection inside a custom security configuration targeted at backend and infrastructure repositories.
- **Enforce defaults for new repositories**: Assign the custom security configuration as the organization default for new private and internal repositories so no future service goes live unmonitored.
