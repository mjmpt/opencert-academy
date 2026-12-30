---
id: ghs-l-6.3
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-6.3]
lang: en
title: "Enforcing enterprise governance, bypass boundaries, and security manager access"
summary: "Define enterprise and organization security policies, configure ruleset and push protection bypass boundaries, audit security exceptions, and scope security manager teams."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/managing-security-managers-in-your-organization
    title: "Managing security managers in your organization (GitHub Docs)"
    checked: 2026-12-30
    expect: ["managing security managers in your organization"]
  - url: https://docs.github.com/en/code-security/securing-your-organization/enabling-security-features-in-your-organization/applying-a-custom-security-configuration
    title: "Applying a custom security configuration (GitHub Docs)"
    checked: 2026-12-30
    expect: ["applying a custom security configuration"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["push protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Preparing enterprise GitHub governance for financial compliance
A banking group runs six GitHub organizations under one GitHub Enterprise Cloud account. Internal auditors require strict enforcement boundaries: no organization owner may disable GitHub Code Security or Secret Protection on Tier-1 banking repos, pull requests to protected branches must enforce High+ CodeQL gates without self-approval bypasses by feature developers, and every Push Protection bypass or alert dismissal must generate an immutable audit log entry reviewed by the AppSec team. Defining enterprise policies, ruleset bypass lists, and scoped Security Manager access establishes verifiable control.
:::

## Enterprise and organization policy hierarchy

Governance in GitHub Security spans **enterprise policies**, **enforced security configurations**, and **repository rulesets**. Each layer constrains a different part of the administrative boundary:

| Governance layer | Scope | What it controls | Who can override |
|---|---|---|---|
| **Enterprise security policies** | All organizations in an enterprise | Whether orgs are `Allowed`, `Disallowed`, or `No policy` for Code Security / Secret Protection features and enterprise configurations | Enterprise owners only |
| **Enforced security configuration** | Attached repositories inside an org (or across orgs if enterprise-managed) | Feature enablement (`Enabled`/`Disabled`), default setup, delegated bypass, delegated alert dismissal | Org owners (for org configs) or Enterprise owners (for enterprise configs) |
| **Repository / Org rulesets** | Targeted branches (`main`, `release/*`) and tags across selected repos | PR merge gates: code scanning severity thresholds, required CodeQL/Dependency Review checks, linear history, signed commits | Explicitly listed **bypass actors** only (or none) |

Notice how **enterprise policies** act as the outer guardrail. Setting an enterprise policy for Code Security or Secret Protection to **`Disallowed`** blocks organization owners from enabling or consuming licenses in sandbox or contractor organizations. Conversely, deploying an **enforced enterprise security configuration** prevents even Organization Owners from weakening baseline controls on regulated Tier-1 organizations.

## Configuring enforcement boundaries, bypass actors, and exceptions

Strict enforcement without a controlled exception path stalls emergency hotfixes during production outages. GitHub avoids ad-hoc rule disabling by building explicit, auditable **bypass boundaries** into both rulesets and security configurations:

1. **Repository ruleset bypass lists**: Inside an organization or repository **Ruleset** (`Settings > Rules > Rulesets`), administrators specify which roles, teams, or GitHub Apps appear on the **Bypass list** (for example, `Organization admin`, a dedicated `release-emergency` team, or a deployment GitHub App), and whether bypass applies **Always** or **Pull requests only**. Any team **not** on the bypass list cannot push directly to `main` or merge a PR failing the **Code scanning results** threshold gate.
2. **Delegated bypass for Push Protection**: Rather than allowing every developer to click "It's used in tests" during a `git push`, organizations enable **delegated bypass** inside their security configuration and designate **Security Managers** or a specific review team to approve or deny bypass requests.
3. **Delegated alert dismissal**: Prevents developers with `Write` access from unilaterally dismissing open CodeQL or Dependabot alerts to turn a failing PR check green. Dismissal requests route to Security Managers or designated reviewers.

:::exam-lens Separating ruleset bypass from delegated exceptions
On GH-500, distinguish the three bypass mechanisms carefully:
- **Ruleset bypass actors** allow emergency PR merges or branch pushes past branch/code-scanning ruleset checks.
- **Delegated bypass** controls who can approve overriding a **Secret Protection Push Protection** block at `git push` time.
- **Delegated alert dismissal** controls who can approve closing a **Code Security** or **Dependabot** alert.
Never put broad developer teams on a ruleset bypass list just to clear occasional false positives; use **delegated alert dismissal** for verified false positives so the bypass boundary stays intact.
:::

## Defining administrator, security manager, and developer roles

Granting least-privilege permissions across enterprise, organization, and repository levels ensures security teams have full operational reach without unintended infrastructure powers:

- **Enterprise Owner**: Manages enterprise licensing, enterprise security policies, enterprise-wide security configurations, and enterprise audit log streaming. Does not automatically hold code write access to every organization repository unless also added as an org owner or collaborator.
- **Organization Owner**: Manages organization membership, creates org-level security configurations and rulesets, assigns the Security Manager role, and retains administrative authority over organization repositories.
- **Security Manager**: An organization role (assigned to up to 10 teams per organization, or scoped via custom organization roles where supported) granting **read access to all repositories**, **write access to all security alerts** across the organization, full access to **Security Overview** and **Security campaigns**, and review authority for **delegated alert dismissal** and **delegated push protection bypass** requests.
- **Repository Admin / Maintainer**: Configures local repository workflows (`.github/workflows/codeql.yml`), reviews PRs, and adjusts repository settings that are not locked by an enforced configuration.
- **Developer (`Write` / `Maintain`)**: Authors code, views alerts in assigned repositories, applies Copilot Autofix patches, and submits dismissal or push-bypass requests when delegated controls are active.

Enterprise and organization administrators can also compose **custom repository roles** or **custom organization roles** when teams need narrower slices of security visibility (for example, granting read-only access to code scanning alerts for an external compliance auditor without granting alert dismissal write permissions). Aligning these role grants with team membership ensures access automatically revokes when engineers rotate off a product group.

## Auditing exceptions and enforcing compliance visibility

Every administrative change, alert dismissal, ruleset bypass, and push-protection override emits structured events to the **GitHub Audit Log** (searchable in UI, via REST API, or streamed continuously to an external SIEM such as Splunk, Microsoft Sentinel, or Datadog).

Key audit events security governance teams monitor weekly include:

- **`org.enable_code_scanning` / `security_configuration.*`**: Detects who created, modified, detached, or relaxed an enforced security configuration.
- **`repository_ruleset.*`**: Alerts when a ruleset is edited or when a bypass actor merges a PR past a failing CodeQL severity gate.
- **`code_scanning_alert.dismissed` and `secret_scanning_alert.resolved`**: Records the actor, timestamp, alert number, `dismissed_reason`, and `dismissed_comment`.
- **`git.push_protection_bypass` / `secret_scanning_push_protection_bypass_request.*`**: Tracks who requested and who approved overriding Push Protection.

```bash
# Query organization audit log for Push Protection bypass and ruleset changes
gh api "/orgs/acme-bank/audit-log?phrase=action:secret_scanning_push_protection_bypass_request+action:repository_ruleset" \
  --jq '.[] | {timestamp: .created_at, actor: .actor, action: .action, repo: .repo}'
```

:::warning Unmonitored bypass actors erode ruleset integrity
If an organization adds an entire engineering department team to a ruleset **Bypass list** or leaves **delegated alert dismissal** turned off, developers can routinely bypass failed CodeQL gates under sprint pressure. Keep ruleset bypass lists restricted to break-glass release teams or automated release bots, and review bypass audit events on a fixed cadence.
:::

:::predict Predict before checking: an organization enables an **enforced** custom security configuration requiring **Delegated alert dismissal** and assigns the **Security Manager** role to the `appsec-core` team. A Repository Admin (who is **not** an Organization Owner and **not** in `appsec-core`) opens a PR where CodeQL flags a High vulnerability, and tries to dismiss the alert directly to merge. Does the Repository Admin role override delegated alert dismissal?
**No** when delegated alert dismissal is enforced without adding Repository Admins to the designated reviewer list. Under an enforced configuration with delegated alert dismissal active, **Organization Owners** and **Security Managers** (plus any explicitly configured reviewer roles/teams) approve dismissal requests, preventing unilateral dismissal even by local maintainers.
:::

Returning to the banking compliance rollout, the Enterprise Owner applies an enterprise policy locking Code Security and Secret Protection on Tier-1 organizations, assigns `appsec-team` as **Security Managers** with delegated dismissal and delegated push-bypass approval rights, restricts ruleset bypasses to a tightly audited break-glass actor, and streams all bypass and dismissal audit events to the bank's SIEM.
