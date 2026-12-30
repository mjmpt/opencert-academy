---
id: ghs-l-5.2
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-5.2]
lang: en
title: "Prioritizing alerts with severity rulesets, security campaigns, and auto-dismissal"
summary: "Enforce severity-based code scanning rulesets on pull requests, launch scoped security campaigns within GitHub limits, and manage bulk triage and automated dismissals."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/securing-your-organization/fixing-security-alerts-at-scale/about-security-campaigns
    title: "About security campaigns (GitHub Docs)"
    checked: 2026-12-30
    expect: ["about security campaigns"]
  - url: https://docs.github.com/en/code-security/code-scanning/managing-code-scanning-alerts/about-code-scanning-alerts
    title: "Code scanning alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["code scanning alerts"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Study guide for Exam GH-500: GitHub Advanced Security"
    checked: 2026-12-30
    expect: ["study guide for exam gh-500"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Taming a 2,400-alert security backlog
After enabling CodeQL and Dependabot across 90 repositories, an enterprise security team faces 2,400 open alerts, including 380 critical or high findings and hundreds of low-impact warnings inside test suites. Blocking every pull request on existing backlog debt halts feature releases, yet leaving alerts unowned means old vulnerabilities stay open indefinitely. Combining PR severity rulesets for new code with scoped security campaigns and automated dismissal rules separates forward prevention from structured backlog burn-down.
:::

## Enforcing severity and remediation rulesets

New vulnerabilities should be stopped before they merge, while legacy debt is scheduled systematically. GitHub **code scanning protection rulesets** (configured under repository or organization **Settings > Rules > Rulesets**, or within code scanning configuration) let you define exact severity gates on target branches such as `main` and `release/*`.

Instead of failing builds on every informational lint note, a code scanning ruleset separates thresholds across two alert classes:

- **Security alerts threshold**: Choose `Critical`, `High or higher`, `Medium or higher`, `All`, or `None`. Most production teams block pull requests on **High or higher** (or **Critical** during initial rollout) so SQL injection, command injection, and path traversal cannot merge unreviewed.
- **Standard alerts (code quality / errors)**: Choose `Errors`, `Errors and warnings`, `All`, or `None` for non-security SARIF or `security-and-quality` findings. Setting standard alerts to `None` or `Errors` keeps style warnings from stalling urgent hotfixes.

Remember a key operational rule: **pull request code scanning checks block on alerts introduced or modified by the pull request**, not unrelated legacy alerts sitting elsewhere in the default branch. To eliminate legacy alerts across existing codebases, security managers use **security campaigns**.

## Running security campaigns at scale

**Security campaigns** allow organization owners and security managers to group related open alerts across multiple repositories into a time-bound remediation drive, assign clear ownership, and help developers fix batches quickly with **Copilot Autofix**.

GitHub enforces two hard operational limits on security campaigns:

| Campaign parameter | Enforced limit | Operational implication |
|---|---|---|
| **Maximum alerts per campaign** | **1,000 alerts** | Narrow filters by CWE, rule ID, severity, team, or `autofix:supported` when backlog exceeds 1,000 |
| **Maximum active campaigns** | **10 active campaigns** per organization | Close or delete completed campaigns before launching new waves |

Every security campaign requires:

1. **Scope and selection**: Filter from **Security Overview** (for example, `severity:critical,high` or `cwe:89` or built-in campaign templates such as *SQL Injection* or *High-confidence Autofixable alerts*) covering up to 1,000 alerts across selected repositories.
2. **Campaign managers and due date**: Assign one or more campaign managers as points of contact and set a target due date so engineering managers can plan sprint capacity.
3. **Developer execution**: Repository teams see a dedicated campaign banner inside their **Security** tab and can generate Autofix pull requests across multiple alerts at once (or assign alerts to **Agentic Autofix** where enabled) rather than fixing one file per sprint.
4. **Progress tracking**: Security Overview displays completion percentage (`Fixed`, `Dismissed`, `In progress`, `Open`) across repositories without requiring manual spreadsheet exports.

:::exam-lens Security campaigns vs. PR rulesets
On GH-500, distinguish **preventing new alerts** from **burning down existing alert debt**. **Code scanning protection rulesets** enforce severity thresholds on incoming pull requests. **Security campaigns** group up to **1,000** existing open alerts (with up to **10** active campaigns) across repositories with due dates, manager contacts, and Autofix workflows to remediate historical backlog.
:::

## Bulk triage, auto-dismissal, and documented exceptions

High-volume alert feeds accumulate predictable noise from test directories, dev-only dependencies, or accepted architectural patterns. Handling them consistently prevents alert fatigue while preserving an audit trail.

For **Supply Chain Security (Dependabot)**, GitHub provides **Dependabot alert auto-triage rules** (including GitHub preset rules and custom organization rules). Auto-triage rules automatically dismiss low-risk alerts matching explicit criteria, such as vulnerabilities affecting **development dependencies only** (`scope: development`) or low/medium advisories meeting strict conditions, and can restrict automatic Dependabot security update PRs to high-priority targets.

For **Code Security (CodeQL and SARIF)**, bulk triage operates from the **Security** tab or via the **Code Scanning REST API** (`PATCH /repos/{owner}/{repo}/code-scanning/alerts/{alert_number}`). Always enforce two documentation standards whenever dismissing alerts in bulk:

1. **Use the exact `dismissed_reason`**: Choose `used in tests`, `won't fix`, or `false positive` accurately rather than defaulting every dismissal to `false positive`.
2. **Require a meaningful `dismissed_comment`**: Record the ticket ID, compensating control, or verification note (for example, `"Verified mock fixture only under tests/fixtures; excluded from prod bundle per SEC-412"`). Automated scripts and Security Managers should audit bulk dismissals regularly in Security Overview and the organization audit log.

:::warning Never auto-dismiss production critical or high alerts blindly
Writing a cron script that automatically dismisses all alerts older than 90 days or all alerts in a specific severity tier destroys risk visibility and violates compliance audit controls. Automate dismissal only for clearly scoped, verified non-exploitable categories (such as dev-only dependency rules or verified non-production test fixtures) with explicit comments.
:::

Practice triaging alerts and documenting a bulk-eligible dismissal using `gh api` in the guided terminal below.

```oca-lab
{
  "id": "ghs-l-5-2-gh-api-triage",
  "type": "terminal",
  "guidedCLI": true,
  "hostTitle": "secops@audit-ws: ~ (gh CLI)",
  "envBadge": "GitHub CLI",
  "promptText": "secops@audit-ws:~$",
  "inputLabel": "GitHub CLI command input",
  "placeholder": "Enter the gh api command for this step...",
  "welcome": "GitHub CLI v2.65 authenticated to org 'acme-fintech'.\nTarget repository: acme-fintech/checkout-api\nComplete the three alert triage tasks in order.",
  "title": "Triage and dismiss a test-fixture alert with gh api",
  "prompt": "Use gh api to list open critical code scanning alerts, inspect alert #42 instances, and dismiss alert #42 as 'used in tests' with a documented reason.",
  "trademark": "Browser simulation based on GitHub documentation. GitHub and GitHub Advanced Security are trademarks of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "tasks": [
    {
      "id": "list-critical",
      "prompt": "List open critical code scanning alerts in acme-fintech/checkout-api",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts?state=open&severity=critical",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts\\?state=open&severity=critical$"
      ],
      "output": "[{\"number\":42,\"rule\":{\"id\":\"js/sql-injection\",\"security_severity_level\":\"critical\"},\"most_recent_instance\":{\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19}}}]",
      "diagnostics": [
        {
          "match": "state=open",
          "why": "Include both state=open and severity=critical query parameters on /repos/acme-fintech/checkout-api/code-scanning/alerts."
        }
      ]
    },
    {
      "id": "get-instances",
      "prompt": "List all branch instances of code scanning alert #42",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api /repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances",
      "accept": [
        "^gh\\s+api\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42/instances$"
      ],
      "output": "[{\"ref\":\"refs/heads/main\",\"state\":\"open\",\"location\":{\"path\":\"tests/fixtures/mock_db.js\",\"start_line\":19,\"end_line\":19}}]",
      "diagnostics": [
        {
          "match": "alerts/42",
          "why": "Query the /instances sub-resource on alert 42 to verify every affected ref and path."
        }
      ]
    },
    {
      "id": "dismiss-alert",
      "prompt": "Dismiss alert #42 via PATCH with state=dismissed, dismissed_reason='used in tests', and a dismissed_comment",
      "promptText": "secops@audit-ws:~$",
      "hint": "gh api -X PATCH /repos/acme-fintech/checkout-api/code-scanning/alerts/42 -f state=dismissed -f dismissed_reason='used in tests' -f dismissed_comment='Mock fixture only, excluded from build'",
      "accept": [
        "^gh\\s+api\\s+(-X|--method)\\s+PATCH\\s+/?repos/acme-fintech/checkout-api/code-scanning/alerts/42\\b.*state=dismissed.*dismissed_reason=[\"']?used in tests[\"']?.*dismissed_comment="
      ],
      "output": "{\"number\":42,\"state\":\"dismissed\",\"dismissed_reason\":\"used in tests\",\"dismissed_comment\":\"Mock fixture only, excluded from build\"}",
      "diagnostics": [
        {
          "match": "PATCH",
          "why": "Include -f state=dismissed, -f dismissed_reason='used in tests', and -f dismissed_comment='...'."
        }
      ]
    }
  ]
}
```

## Designing sustainable triage workflows and SLA buckets

Large alert backlogs rarely shrink through one-off cleanup sprints alone. Security operations teams pair **protection rulesets** (stopping new regressions on pull requests) with **tiered remediation SLAs** tied to exploitability and exposure. A practical operating cadence groups alerts into three queues:

1. **Immediate containment (24 to 72 hours)**: Exposed valid production secrets detected by Secret Protection, Critical Dependabot alerts in internet-facing services with high EPSS scores, and Critical CodeQL findings on externally reachable endpoints.
2. **Scheduled campaign queue (7 to 30 days)**: High-severity code scanning patterns repeated across multiple services, grouped into targeted **security campaigns** under the 1,000-alert campaign cap so each owning team receives a clear deadline, remediation guidance, and Copilot Autofix pull request suggestions.
3. **Policy-driven hygiene (quarterly)**: Low-risk maintainability alerts, verified development-only dependencies covered by Dependabot auto-triage rules, and documented test fixtures closed with structured `dismissed_reason` values (`used in tests`, `false positive`, or `won't fix`) plus an audit comment referencing the controlling ticket.

Review dismissal rates in Security Overview every month. A sharp spike in `won't fix` or `false positive` closures inside one team usually indicates either a noisy query suite requiring tuning or missing developer guidance, not genuine risk reduction.

:::predict Predict before checking: your security team selects 1,450 open High-severity XSS alerts across 60 repositories in Security Overview and clicks **Create security campaign**. Will GitHub create one campaign with all 1,450 alerts?
**No.** A single security campaign holds at most **1,000 alerts**. You must narrow the filter (for example, split by organization team, repository group, or `autofix:supported`) into two separate campaigns, staying within the organization limit of **10 active campaigns**.
:::

Returning to the 2,400-alert enterprise backlog, the security team enables a code scanning protection ruleset blocking new **High or higher** security alerts on `main`, configures Dependabot auto-triage rules for verified development-only alerts, documents test-fixture exclusions via `used in tests`, and launches scoped **security campaigns** (under 1,000 alerts each) paired with Copilot Autofix to burn down the 380 critical and high findings.
