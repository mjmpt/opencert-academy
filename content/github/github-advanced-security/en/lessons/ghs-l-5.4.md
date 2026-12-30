---
id: ghs-l-5.4
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-5.4]
lang: en
title: "Coordinating security roles, delegated exceptions, and cross-suite governance"
summary: "Assign least-privilege security manager and repository permissions, enforce delegated alert dismissal and push protection bypasses, and unify cross-suite governance."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/managing-security-managers-in-your-organization
    title: "Managing security managers in your organization (GitHub Docs)"
    checked: 2026-12-30
    expect: ["managing security managers in your organization"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["push protection"]
  - url: https://docs.github.com/en/code-security/securing-your-organization/enabling-security-features-in-your-organization/applying-a-custom-security-configuration
    title: "Applying a custom security configuration (GitHub Docs)"
    checked: 2026-12-30
    expect: ["applying a custom security configuration"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Separating engineering velocity from audit sign-off
During a SOC 2 audit at a medical software organization, auditors discover two governance gaps: developers with repository write access can dismiss CodeQL alerts directly without peer approval, and security engineers were previously granted full Organization Owner rights just so they could view Security Overview across 120 repositories. Granting Organization Owner to AppSec analysts violates least privilege, while unrestricted developer dismissal breaks separation of duties. GitHub's Security Manager role and delegated exception workflows close both gaps.
:::

## Security roles and least-privilege boundaries

Effective governance splits **code authoring**, **security oversight**, and **organization administration** across distinct GitHub roles so no single team holds unnecessary destructive power:

| Role | Code access across org | Security alert visibility and triage | Org security configs and billing | Typical assignee |
|---|---|---|---|---|
| **Organization Owner** | Full admin over all org repos (if enabled) | Full access across all org repos and Security Overview | Full org settings, billing, role assignment | Platform engineering leads (small group) |
| **Security Manager** | **Read access** on all org repos (cannot push code or delete repos by default) | **Write access** on all security alerts, Security Overview, campaigns, and dismissal/bypass approvals | Configure security settings, alert rules, and custom patterns (where permitted) | AppSec / SecOps teams (assigned via GitHub teams) |
| **Repository Admin** | Full admin on assigned repo only | View and manage alerts on assigned repo (unless constrained by enforced config or delegated dismissal) | Manage repo-level settings not locked by org enforcement | Tech lead or repo maintainer |
| **Developer (Write / Maintain)** | Push branches, open PRs on assigned repo | View alerts (if granted security alert access); cannot edit org configs | None | Feature engineers |

Assigning the **Security Manager** role to a dedicated AppSec team (under **Organization Settings > Security > Security managers**, or **Access > Organization roles**) gives analysts read access to repository code and write access to all code scanning, secret scanning, and Dependabot alerts across every repository in the organization, without giving them ability to delete repositories, alter billing, or modify organization-wide membership.

## Delegated exceptions: alert dismissal and push protection bypass

When governance policies forbid developers from silencing security gates unilaterally, GitHub provides two parallel **delegated exception** mechanisms:

1. **Delegated alert dismissal (Code Security)**: Configured inside security configurations or repository settings. When enabled, developers with `Write` or `Maintain` access **cannot dismiss code scanning or Dependabot alerts directly**. Instead, clicking **Dismiss** submits a **dismissal request** specifying the reason (`false positive`, `won't fix`, or `used in tests`) and justification comment. Designated reviewers, specifically **Organization Owners** and **Security Managers** (or custom-designated teams/roles), receive the request, review the evidence, and **approve** or **deny** the dismissal. Until approved, the alert remains open and the PR protection check stays blocked.
2. **Delegated bypass (Secret Protection Push Protection)**: Configured in security configurations under Secret Protection. When enabled, a developer whose `git push` triggers Push Protection cannot self-bypass with a casual click. They submit a **bypass request** explaining why the secret is a false positive, test credential, or temporary risk. A **Security Manager** or designated reviewer inspects the request in the repository's **Security > Requests** queue and approves or denies the temporary push bypass, creating a permanent audit-log entry.

:::exam-lens Delegated dismissal vs. delegated bypass
Both features enforce **two-person integrity** without halting legitimate work. **Delegated alert dismissal** governs closing **Code Security** (and Dependabot) alerts after detection; **delegated bypass** governs overriding **Secret Protection Push Protection** at `git push` time. In both workflows, **Security Managers** act as default central reviewers alongside Organization Owners.
:::

Test how role permissions and delegated policies interact in the policy evaluator below.

```oca-lab
{
  "id": "ghs-l-5-4-delegated-policy",
  "type": "policy",
  "title": "Evaluate delegated dismissal and Security Manager governance",
  "prompt": "Toggle the rules to enforce least privilege: Developers can read alerts and submit dismissal requests, Security Managers approve dismissal requests and manage security campaigns without deleting repos, and direct developer dismissal is explicitly blocked.",
  "trademark": "Browser simulation based on GitHub documentation. GitHub and GitHub Advanced Security are trademarks of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "rules": [
    {
      "id": "dev-submit-dismiss-req",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "dev-direct-dismiss",
      "effect": "ALLOW",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": true
    },
    {
      "id": "delegated-dismiss-lock",
      "effect": "DENY",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "enabled": false
    },
    {
      "id": "sec-mgr-approve-dismiss",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "enabled": false
    },
    {
      "id": "sec-mgr-delete-repo",
      "effect": "ALLOW",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Developer submits a code scanning dismissal request",
      "subject": "developer_write",
      "action": "alert:RequestDismissal",
      "resource": "repo:payments-api",
      "expect": "ALLOW",
      "explain": "Developers must still be allowed to submit justified dismissal requests for review."
    },
    {
      "label": "Developer attempts to dismiss an alert directly without review",
      "subject": "developer_write",
      "action": "alert:DismissDirectly",
      "resource": "repo:payments-api",
      "expect": "DENY",
      "explain": "Enable delegated-dismiss-lock to enforce explicit DENY over direct developer dismissal."
    },
    {
      "label": "Security Manager approves a pending dismissal request",
      "subject": "security_manager",
      "action": "alert:ApproveDismissal",
      "resource": "org:acme-med",
      "expect": "ALLOW",
      "explain": "Enable sec-mgr-approve-dismiss so Security Managers can review and approve exceptions."
    },
    {
      "label": "Security Manager attempts to delete a repository",
      "subject": "security_manager",
      "action": "repo:Delete",
      "resource": "org:acme-med",
      "expect": "DENY",
      "explain": "Disable sec-mgr-delete-repo so Security Managers keep least-privilege oversight without destructive admin powers."
    }
  ]
}
```

## Cross-team alert ownership and cross-suite rulesets

Governance fails when alerts sit unowned in a global dashboard. High-performing GitHub organizations connect three mechanisms to route responsibility cleanly:

1. **Team ownership and Security Overview filtering**: Map every repository to owning engineering teams (`admin`, `maintain`, or `write` team grants) and assign `CODEOWNERS` on critical paths such as `.github/workflows/`, `.github/codeql/`, and `auth/`. Security Managers filter **Security Overview** by team to measure alert exposure and mean time to remediate per business unit.
2. **Security campaigns for cross-team collaboration**: Campaign managers create scoped campaigns targeting a specific team's repositories, attaching guidance and Autofix prompts while engineering leads track due dates inside the repository Security tab.
3. **Cross-suite rulesets and enforcement**: Pair **Repository Rulesets** (requiring CodeQL status checks, code scanning severity thresholds, and signed commits or PR reviews before merging to `main`) with **Enforced Security Configurations** (locking Secret Protection, Push Protection, delegated bypass, Dependency Review, and CodeQL default setup across all organization repositories). Because an enforced configuration prevents individual repository admins from turning off Push Protection or Code Security, and repository rulesets prevent bypassing required status checks, both layers reinforce each other across Code Security, Secret Protection, and Supply Chain Security.

:::warning Repository admins can disable un-enforced features
If you apply a custom security configuration across your organization **without** selecting **Enforce configuration**, a Repository Admin can navigate to repository **Settings > Code security** and toggle off Push Protection or CodeQL default setup. Use **Enforce** on production and regulated repository tiers so settings stay locked.
:::

## Auditing exceptions and role boundaries over time

Even well-designed delegation workflows drift when teams reorganize or temporary exceptions outlive their originating incident tickets. Establish a lightweight monthly governance review using three concrete signals:

- **Delegated bypass audit log**: Export push protection bypass events and dismissal approvals from the organization audit log. Confirm every approved exception links to a valid change ticket, names the approving Security Manager, and triggers secret rotation when an actual credential was briefly exposed.
- **Role membership review**: Verify that the **Security Manager** role is assigned to dedicated AppSec or security engineering teams rather than broad developer groups, and confirm Organization Owner membership remains strictly limited to break-glass administrators.
- **Configuration drift check**: Query the organization's security configurations API to confirm newly created repositories automatically inherit the intended **Default for new repositories** configuration, whether public, private, or internal, with zero unmanaged production services left outside enforcement boundaries.

Pairing clear role separation with recurring exception audits gives auditors verifiable evidence that preventive controls stay effective as repositories, teams, and threat models evolve.

:::predict Predict before checking: an Organization Owner assigns the Security Manager role to the `appsec-analysts` team and enables **Delegated alert dismissal** in the enforced organization security configuration. A developer with `Write` access tries to dismiss a Medium SQL injection alert on `main` as `Won't fix`. What happens?
GitHub blocks the immediate dismissal and converts the action into a **dismissal request**. The alert stays `open`, and a member of `appsec-analysts` (as a **Security Manager**) or an Organization Owner must review and approve the request before the alert transitions to `dismissed`.
:::

Returning to the medical software audit, the organization replaces Organization Owner grants on AppSec analysts with the **Security Manager** role, enforces **delegated alert dismissal** and **delegated push protection bypass**, and locks Code Security and Secret Protection via an enforced custom security configuration paired with `main` branch rulesets.
