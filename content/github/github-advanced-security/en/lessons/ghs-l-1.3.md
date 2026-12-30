---
id: ghs-l-1.3
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-1.3]
lang: en
title: "Detecting, triaging, and responding to security alerts across GitHub"
summary: "Navigate repository security tabs and organization Security Overview views, understand how secret, Dependabot, and code scanning alerts are triggered and resolved, and automate triage with the GitHub CLI."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/security-overview/about-security-overview
    title: "Security overview (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Security overview", "secret risk assessment"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
    title: "Secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Secret scanning", "entire Git history"]
  - url: https://docs.github.com/en/code-security/dependabot/dependabot-alerts/about-dependabot-alerts
    title: "Dependabot alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Dependabot alerts", "GitHub Advisory Database"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tuesday morning security operations triage
Your AppSec on-call engineer opens Slack to find three separate notifications from overnight activity: a newly disclosed advisory triggered 42 Dependabot alerts across internal Node services, a CodeQL PR scan flagged a path-traversal flaw in an API route, and a partner webhook reported an active token in an archived support repository. Treating all three alerts with the same dismissal workflow or checking only one repository tab misses related locations and delays containment.
:::

## How GitHub detects and groups security alerts

GitHub centralizes findings from all three protection engines under each repository's **Security** tab (also displayed as **Security and quality** in organizations with code quality views enabled) and aggregates them across organizations and enterprises in **Security Overview**. Although alerts appear in one unified workspace, each alert type differs in how it detects issues, what branches it monitors, and when it closes automatically:

- **Secret Protection alerts (secret scanning)**: Scan the **entire Git history across all branches**, plus issue titles/descriptions/comments, pull request titles/descriptions/comments, GitHub Discussions, wikis, and secret gists. Because a secret in an old commit remains readable even if a later commit deletes the line, removing the secret from HEAD does **not** automatically close a secret scanning alert. A human or API call must explicitly resolve the alert (after revoking the credential).
- **Dependabot alerts (supply chain)**: Monitor the **default branch** dependency graph. Alerts trigger whenever a new advisory enters the **GitHub Advisory Database** matching a tracked package or when commits update manifests/lockfiles on the default branch. Merging a fix that updates the vulnerable package to a patched version closes the Dependabot alert automatically.
- **Code Security alerts (code scanning / CodeQL / SARIF)**: Evaluate code analyzed by CodeQL or third-party tools uploading SARIF files. When a new commit on the analyzed branch fixes the flagged data flow or removes the vulnerable code and the next analysis runs, GitHub marks the alert as `fixed` automatically.

| Alert attribute | Secret Protection alert | Dependabot alert | Code Security alert (CodeQL/SARIF) |
|---|---|---|---|
| **Branch coverage** | All branches and full Git history, plus issues, PRs, wikis, discussions | Default branch dependency graph | Analyzed branches and pull requests |
| **Auto-closes on code fix** | No (credential stays in Git history; must revoke and close explicitly) | Yes (when default branch updates past vulnerable version) | Yes (when re-analysis on branch confirms flaw is gone) |
| **Duplicate handling** | Groups identical secret occurrences across commits/files as alert locations | Groups by manifest and vulnerable package | Fingerprints identical findings across commits/PRs |
| **Valid dismissal reasons** | `revoked`, `false_positive`, `wont_fix`, `used_in_tests` | `fix_started`, `inaccurate`, `no_bandwidth`, `not_used`, `tolerable_risk` | `false positive`, `won't fix`, `used in tests` |

:::exam-lens Why deleting a secret from HEAD leaves the alert open
A classic GH-500 question asks why a developer's secret scanning alert stays `open` after they committed a patch removing the API key from the config file. Unlike CodeQL or Dependabot, secret scanning inspects **every historical commit on every branch**. Removing the key in a new commit leaves the previous commit intact, so the secret is still exposed. The team must **revoke and rotate** the credential at the provider first, then close the alert as `revoked`.
:::

## Navigating Security Overview for organization-wide triage

Checking individual repository Security tabs does not scale past a handful of repositories. **Security Overview** aggregates alert posture, enablement coverage, and remediation trends across every repository you have permission to view in an organization or enterprise (with metrics reflecting default branches for code/dependency views and full-history alerts for secrets).

Key Security Overview perspectives include:

1. **Overview and Risk views**: Summarize open alerts across CodeQL, Dependabot, and Secret Protection, highlighting repositories with the highest concentration of critical/high vulnerabilities or active secrets. Note that you can filter by repository visibility, team ownership, custom properties, or alert severity.
2. **Coverage view**: Identifies blind spots where features are not yet enabled, showing which repositories lack push protection, secret scanning, Dependabot alerts, Dependabot security updates, or CodeQL.
3. **Detection, Remediation, and Prevention views**: Show trends over time, including how many secrets push protection blocked before reaching repositories, how many alerts were fixed versus dismissed, and mean time to remediate.
4. **Assessments view**: Hosts the free **Secret risk assessment** for organizations evaluating secret exposure before purchasing GitHub Secret Protection.

:::warning Permission scoping in Security Overview
Security Overview respects repository-level permissions. A developer only sees metrics and alerts for repositories they can access, whereas **organization owners** and users granted the **security manager** role see organization-wide coverage and alert summaries across repositories. When an engineer reports that Security Overview shows zero alerts for a critical service, verify their team role and alert access permissions before assuming the scanner failed.
:::

## Alert response workflow and dismissal hygiene

Consistent triage prevents alert fatigue while creating an auditable record for compliance reviews. Follow a four-step response loop when triaging new alerts:

1. **Verify exposure and reachability**: For secret alerts, check the **validity status** (`active`, `inactive`, or `unknown`) and inspect all **locations** attached to the alert (commit SHAs, file paths, or issue comments). For Dependabot alerts, inspect CVSS severity, **EPSS** exploitation probability, and whether the vulnerable function is reachable in your codebase. For CodeQL alerts, trace the source-to-sink data flow path in the alert view.
2. **Assign ownership and contain risk**: Assign the alert to a repository maintainer or group related alerts into a **Security campaign** with a target due date. For active secrets, rotate the credential immediately at the identity or cloud provider before attempting any repository cleanup.
3. **Fix at the source**: Merge a Dependabot security update PR, apply a CodeQL or Copilot Autofix patch, or remove hardcoded secrets and rewrite Git history with `git filter-repo` if organizational policy requires purging the blob after revocation.
4. **Document closures accurately**: Never close real vulnerabilities as `false_positive` just to clear a dashboard metric. GitHub records who dismissed each alert, the chosen dismissal reason, any optional dismissal comment, and the timestamp in the **organization audit log**. If an organization enables **alert dismissal requests** (for CodeQL or Dependabot/Secret Protection), developers can propose a dismissal that waits for a security reviewer's approval before closing.

:::predict Predict before checking: an alert for an AWS access key shows 14 locations across 3 branches. If you rotate the key in AWS IAM and close the single alert as `revoked`, do you need to close 13 more separate alerts?
No. GitHub groups identical secret occurrences across commits, branches, and files as **locations** under one secret scanning alert. Rotating the credential once and closing that alert resolves all 14 tracked locations together, though you should still inspect those locations if you plan to purge Git history across branches.
:::

## Querying and triaging alerts with the GitHub CLI

Security teams routinely pull alert inventories across repositories into tickets or daily triage reports using `gh api`. Note the distinct REST endpoints and query parameters for each alert engine:

```bash
# 1. List open secret scanning alerts with active validity in a repository
gh api "repos/octo-fintech/support-archive/secret-scanning/alerts?state=open&validity=active" \
  --jq '.[] | {number: .number, secret_type: .secret_type, validity: .validity, created_at: .created_at}'

# 2. List all locations (commits, files, lines) for secret scanning alert #12
gh api repos/octo-fintech/support-archive/secret-scanning/alerts/12/locations \
  --jq '.[] | {type: .type, path: .details.path, commit: .details.commit_sha}'

# 3. List critical or high open Dependabot alerts across an organization
gh api "orgs/octo-fintech/dependabot/alerts?state=open&severity=critical,high&per_page=100" \
  --jq '.[] | {repo: .repository.name, package: .security_vulnerability.package.name, severity: .security_vulnerability.severity, epss: .security_advisory.epss.percentage}'

# 4. List open CodeQL / code scanning alerts on the default branch
gh api "repos/octo-fintech/payments-api/code-scanning/alerts?state=open&ref=refs/heads/main" \
  --jq '.[] | {number: .number, rule: .rule.id, severity: .rule.security_severity_level, path: .most_recent_instance.location.path}'
```

Notice how each command targets a different triage need: filtering secret alerts by `validity=active` surfaces live credentials immediately, fetching `/locations` reveals every branch and commit holding that secret, and querying `orgs/{org}/dependabot/alerts` with `severity=critical,high` lets one security engineer inspect all 42 affected Node services in seconds.

## Closing the Tuesday triage queue

Applying these alert mechanics resolves all three overnight notifications cleanly:

- **Active partner token in the archived support repo**: Even if the repository is archived, an `active` secret remains valid until rotated. Revoke the token at the partner portal immediately, inspect `/locations` to verify no other systems depend on it, and mark the alert `revoked` (temporarily unarchiving only if API write permissions require it, then re-archiving).
- **Path-traversal CodeQL alert in the PR**: Because CodeQL flagged the flaw before merge, keep the PR blocked until the developer validates and canonicalizes the file path; once fixed and re-scanned, the alert closes automatically.
- **42 Dependabot alerts across Node services**: Query `/orgs/{org}/dependabot/alerts` sorted by severity and EPSS, enable Dependabot security updates on affected repositories, or bundle the highest-EPSS alerts into a **Security campaign** so service owners remediate them within the target SLA.
