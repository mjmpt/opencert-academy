---
id: ghs-l-1.4
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-1.4]
lang: en
title: "Managing alert access, roles, delegated bypass, and supply chain overview"
summary: "Assign least-privilege roles and fine-grained permissions for viewing and dismissing alerts, understand delegated bypass architecture for push protection, and connect GitHub's supply chain security pillars."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/using-advanced-secret-scanning-and-push-protection-features/delegated-bypass-for-push-protection/about-delegated-bypass-for-push-protection
    title: "Delegated bypass for push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Delegated bypass for push protection", "Requests expire after 7 days"]
  - url: https://docs.github.com/en/code-security/security-overview/about-security-overview
    title: "Security overview (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Security overview", "secret risk assessment"]
  - url: https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/about-the-dependency-graph
    title: "Dependency graph (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependency graph"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Audit finding on over-privileged security access
During an external SOC 2 audit, assessors flagged two access governance gaps in your GitHub Enterprise organization. First, eight application security analysts were added as **Organization Owners** solely so they could inspect Security Overview and manage Dependabot and secret alerts across repositories, giving them unintended permissions to delete repositories and modify SSO settings. Second, every developer with write access could unilaterally bypass push protection without review.
:::

## Role-based access and fine-grained alert permissions

GitHub separates **administrative control** over repositories and billing from **security visibility and triage**. Granting Organization Owner or Repository Admin rights just to view security dashboards violates least privilege. Instead, GitHub provides dedicated organization roles and fine-grained custom repository roles:

- **Security manager role (organization level)**: Assignable to teams or individual organization members (on GitHub Team and GitHub Enterprise Cloud). Security managers gain read access to all repositories in the organization for security management, full visibility into **Security Overview**, and permission to configure security features, view and manage code scanning, Dependabot, and secret scanning alerts, and review delegated bypass requests, **without** receiving organization owner rights over billing, member removal, or repository deletion.
- **Repository Administrators and Write/Maintain collaborators**: By default, repository administrators see all three alert types (secret scanning, Dependabot, code scanning). Collaborators with `Write` or `Maintain` roles can view **code scanning** alerts and **Dependabot** alerts, whereas **secret scanning** alerts are restricted to repository administrators, organization owners, and security managers by default so unprivileged contributors cannot harvest exposed credentials from the UI.
- **Custom repository roles with fine-grained permissions**: On GitHub Enterprise Cloud, organizations can build custom roles inheriting from `Read`, `Triage`, `Write`, or `Maintain` and selectively add fine-grained security permissions such as:
  - `View Dependabot alerts` / `Dismiss Dependabot alerts`
  - `View code scanning alerts` / `Dismiss code scanning alerts`
  - `View secret scanning alerts` / `Dismiss secret scanning alerts`
  - `Review and manage secret scanning bypass requests`

| Role or permission tier | Secret scanning alerts | Dependabot and code scanning alerts | Configure org security settings | Delete org repos or change SSO |
|---|---|---|---|---|
| **Organization Owner** | View and dismiss (all org repos) | View and dismiss (all org repos) | Yes | Yes |
| **Security Manager (org role)** | View and dismiss (all org repos) | View and dismiss (all org repos) | Yes | No |
| **Repository Admin** | View and dismiss (assigned repo) | View and dismiss (assigned repo) | Repo level only | No |
| **Write / Maintain** | Not visible by default | View (and dismiss unless restricted) | No | No |
| **Custom role (`View secret scanning alerts` only)** | View only (cannot dismiss) | Depends on base/added permissions | No | No |

:::exam-lens Choosing between Security Manager and Custom Roles
On GH-500, match the scope of the team to the right mechanism. If an AppSec team needs organization-wide alert visibility, Security Overview access, and the ability to roll out security configurations across **all repositories** without touching billing or SSO, assign the **security manager** organization role. If a senior developer on **one specific team** needs to triage secret scanning alerts or approve bypass requests in their team's repositories without gaining full Repository Admin control (such as deleting branches or changing webhooks), create a **custom repository role** with the matching fine-grained permissions.
:::

## Delegated bypass architecture for push protection

When push protection blocks a commit, the default setting allows anyone with push (write) access to click a bypass link, select a reason (`false_positive`, `used_in_tests`, or `will_fix_later`), and force the commit through. In regulated environments, self-bypass undermines preventive security because the developer who hardcoded a token can also waive the block.

**Delegated bypass for push protection** shifts bypass authority to a controlled review workflow:

1. **Bypass list (direct bypass privileges)**: Organization owners, security managers, and any teams, default roles, or custom roles added to the bypass list (plus users holding the `"review and manage secret scanning bypass requests"` fine-grained permission) can still bypass push protection immediately when needed.
2. **Bypass request and review cycle**: All other contributors whose push is blocked can submit a **bypass request** explaining why the secret is safe or temporary. Designated reviewers receive a notification and inspect the blocked secret context before approving or denying. Pending bypass requests **expire after 7 days** if not acted upon.
3. **Exemptions for automation**: Non-human actors such as repository migration bots, release automation accounts, or mirroring service accounts that push high-volume commits can be placed on an **exemption list**. Exempted actors skip push protection evaluation entirely rather than queuing manual review requests, so automated pipelines never stall.

:::warning Delegated bypass and web UI edits
Delegated bypass applies not only to local `git push` operations over HTTPS or SSH, but also to files created, edited, or uploaded directly in the **GitHub web interface**. However, granting an exemption skips push protection completely for that actor, so reserve exemptions strictly for tightly controlled service accounts and audit their activity regularly.
:::

## Supply chain security pillars on GitHub

Beyond access governance and secret controls, Domain 1 connects GitHub's supply chain capabilities into a single end-to-end architecture covered deeply in Domain 3:

- **Dependency graph**: Parses package manifests, lockfiles, and CI build submissions (via the Dependency Submission API) to build an inventory of direct and transitive dependencies and export **SPDX Software Bills of Materials (SBOMs)**.
- **Dependabot alerts**: Continuously matches the dependency graph against the **GitHub Advisory Database**, prioritizing remediation using CVSS severity, **EPSS** exploit prediction scores, and vulnerable call reachability.
- **Dependabot security updates and version updates**: Automatically open pull requests to patch vulnerable dependencies (`security updates`) or keep packages current on a schedule (`version updates` via `.github/dependabot.yml`).
- **Dependency Review**: Evaluates dependency changes inside **pull requests** before merge, surfacing new vulnerabilities, license conflicts, release age, and community adoption metrics, with automated blocking enforced via `actions/dependency-review-action`.

:::predict Predict before checking: an organization creates a custom repository role based on `Triage` and adds `View secret scanning alerts`, leaving `Dismiss secret scanning alerts` unchecked. Can a user with that role view secret alerts and close a false positive?
They can **view** secret scanning alerts on repositories where they hold that custom role, **not** dismiss them. Because viewing and dismissing are separate fine-grained permissions, security teams can allow read-only audit inspection without granting alert-closure authority.
:::

## Policy lab: least-privilege alert and bypass evaluation

Test how GitHub evaluates built-in roles, fine-grained permissions, and delegated bypass exemptions to fix the SOC 2 audit findings without blocking developers or AppSec analysts.

```oca-lab
{
  "id": "ghs-l-1-4-alert-rbac",
  "type": "policy",
  "evaluation": "deny-overrides",
  "title": "Audit least-privilege security access and delegated bypass",
  "prompt": "Enable or disable the rules below so AppSec analysts can view and manage alerts via Security Manager (without Org Owner rights), developers cannot self-bypass push protection, and the migration bot is exempted.",
  "trademark": "Illustrative RBAC evaluation based on GitHub documentation. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "rules": [
    {
      "id": "appsec-org-owner",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "enabled": true
    },
    {
      "id": "appsec-security-manager",
      "effect": "ALLOW",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "enabled": false
    },
    {
      "id": "dev-self-bypass-deny",
      "effect": "DENY",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "enabled": false
    },
    {
      "id": "dev-request-bypass",
      "effect": "ALLOW",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "enabled": true
    },
    {
      "id": "migration-bot-exempt",
      "effect": "ALLOW",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "AppSec analyst views Security Overview and dismisses a secret alert",
      "subject": "appsec_team",
      "action": "security:ManageAlertsAndOverview",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Assigning the Security Manager organization role grants full alert triage and Security Overview access."
    },
    {
      "label": "AppSec analyst attempts to delete an organization repository",
      "subject": "appsec_team",
      "action": "org:DeleteRepo",
      "resource": "AllOrgRepos",
      "expect": "DENY",
      "explain": "Removing Organization Owner rights eliminates destructive org admin capabilities while keeping security management."
    },
    {
      "label": "Feature developer attempts to bypass push protection directly without review",
      "subject": "feature_dev",
      "action": "pushProtection:BypassDirectly",
      "resource": "PaymentsRepo",
      "expect": "DENY",
      "explain": "Delegated bypass blocks direct self-bypass for regular write contributors."
    },
    {
      "label": "Feature developer submits a 7-day delegated bypass request for review",
      "subject": "feature_dev",
      "action": "pushProtection:SubmitBypassRequest",
      "resource": "PaymentsRepo",
      "expect": "ALLOW",
      "explain": "Contributors outside the bypass list submit bypass requests for Security Manager or reviewer approval."
    },
    {
      "label": "Migration service account pushes automated history import without blocking",
      "subject": "repo_migration_bot",
      "action": "pushProtection:ExemptActor",
      "resource": "AllOrgRepos",
      "expect": "ALLOW",
      "explain": "Adding the trusted migration bot to the delegated bypass exemption list prevents pipeline stalls."
    }
  ]
}
```

## Remediating the SOC 2 audit findings

To close both audit items cleanly:

- **Replace Organization Owner assignments with Security Manager**: Create an `appsec-analysts` team, grant it the **Security Manager** organization role, and downgrade those eight analysts from Organization Owners to regular organization members. They retain full access to Security Overview, alert triage, and security configurations without repository deletion or SSO administration privileges.
- **Enable delegated bypass on push protection**: Restrict the bypass list to Security Managers and designated team leads, require all other writers to submit bypass requests (expiring after 7 days), and add only verified non-human migration or automation accounts to the exemption list.
