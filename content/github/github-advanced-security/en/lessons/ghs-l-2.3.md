---
id: ghs-l-2.3
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-2.3]
lang: en
title: "Secret Protection alert lifecycle, remediation, and dismissal workflows"
summary: "Execute end-to-end secret incident response from credential revocation to Git history cleanup, choose accurate alert resolution reasons, and drive backlog closure with Security campaigns."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-secret-scanning
    title: "Secret scanning (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Secret scanning", "entire Git history"]
  - url: https://docs.github.com/en/code-security/securing-your-organization/fixing-security-alerts-at-scale/about-security-campaigns
    title: "About security campaigns (GitHub Docs)"
    checked: 2026-12-30
    expect: ["About security campaigns"]
  - url: https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection
    title: "Push protection (GitHub Docs)"
    checked: 2026-12-30
    expect: ["Push protection", "Partner patterns"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Monday morning credential leak escalation
A security operations engineer discovers two open secret scanning alerts in a shared analytics repository. Alert #41 flags an `active` AWS IAM access key committed four months ago on `main` and still present across three release branches. Alert #42 flags a sample OAuth client secret inside `tests/fixtures/oauth_sample.json`. The engineering lead asks whether deleting both files in a new pull request will automatically clear both alerts and satisfy audit requirements.
:::

## Why secret remediation starts with revocation, not Git commits

Once a secret enters a remote Git repository, deleting the line in a subsequent commit does **not** neutralize the leak. Anyone with read access to the repository (or any CI runner, fork, mirror, or local developer clone that fetched the branch) already possesses the commit object containing the plaintext credential. Even rewriting Git history with `git filter-repo` cannot erase copies already cloned onto workstations or captured in pull request caches.

Therefore, Secret Protection incident response follows a strict operational sequence:

1. **Confirm validity and inspect all locations**: Open the alert to check its **validity status** (`active`, `inactive`, or `unknown`) and expand **locations** to see every commit SHA, branch, issue, pull request, or wiki page containing the credential.
2. **Revoke and rotate at the issuing provider FIRST**: Disable or delete the compromised key in AWS IAM, Azure, GitHub, Stripe, or the internal auth server, and issue a replacement credential stored in a secrets manager or **GitHub Actions secrets**.
3. **Audit provider access logs**: Check whether the leaked credential was used from unexpected IP addresses or user agents during the exposure window.
4. **Remove from current code and optionally purge Git history**: Remove any remaining reference from active branches. If compliance or company policy requires removing the blob from repository history, run `git filter-repo` and force-push rewritten branches, then coordinate team re-cloning and contact GitHub Support if cached pull request refs must be cleared.
5. **Resolve the GitHub alert with the accurate reason**: Update the alert state to `resolved` with the matching resolution reason (`revoked`, `false_positive`, `wont_fix`, or `used_in_tests`).

## Choosing the correct resolution state and dismissal reason

GitHub tracks two states for Secret Protection alerts: **`open`** and **`resolved`**. Unlike Dependabot or code scanning alerts, Secret Protection alerts never transition to `fixed` automatically when code changes on `main`. Every resolved alert carries one of four resolution reasons, each recorded permanently in the repository timeline and organization audit log:

| Resolution reason | Meaning and legitimate use case | Audit and operational follow-up |
|---|---|---|
| **`revoked`** | The secret was real and has been deactivated or rotated at the issuing provider | Verify validity shows `inactive` (when supported) and confirm log review is complete |
| **`used_in_tests`** | The detected string is a synthetic mock, dummy credential, or test-only fixture with zero access to real environments | Ensure the fixture uses clearly non-production values; consider excluding the fixture folder via `secret_scanning.yml` |
| **`false_positive`** | The string matched a regex pattern by coincidence (such as a hash, UUID, or documentation example) and is not a secret | Feed back to pattern owners so custom patterns or exclusions can be refined |
| **`wont_fix`** | The organization accepts the risk or cannot rotate a legacy static identifier | Requires documented exception approval; avoid using this for active credentials |

:::exam-lens Reopening behavior and dismissal governance
On GH-500, remember two nuances about resolved alerts. First, if an organization enables **alert dismissal requests** or restricts dismissal via fine-grained permissions (`Dismiss secret scanning alerts`), regular developers cannot unilaterally close alerts; they must submit a dismissal request for review by a security manager or designated approver. Second, if someone resolves an alert prematurely and the exact same secret is later pushed in a **new** commit or location without being excluded, teams can reopen the alert or review newly logged locations depending on configuration, while existing `revoked` alerts remain auditable in Security Overview.
:::

## Coordinating alert burndown with Security campaigns

When a large organization enables Secret Protection across hundreds of existing repositories, teams often face an initial backlog of hundreds of historical alerts. Fixing alerts repository by repository through spreadsheets is slow and hard to track. **Security campaigns** let security managers group related alerts (either code scanning alerts or secret scanning alerts) into a focused remediation initiative with a clear due date:

- **Campaign focus**: Security campaigns separate **code campaigns** (grouping CodeQL alerts by rule or severity) from **secret campaigns** (grouping secret scanning alerts so exposed credentials are rotated within SLA).
- **Developer visibility**: Creating a campaign notifies repository maintainers and surfaces the campaign banner directly inside the repository's **Security** tab and alert views, showing progress toward the campaign due date.
- **Role boundaries**: Organization owners and **security managers** create and manage campaigns across repositories, while repository teams execute the fixes and close or submit resolution requests for the assigned alerts.

:::warning Never combine git history rewrites before rotating
Running `git filter-repo` and force-pushing before revoking the key at the provider wastes critical response minutes while the leaked key remains usable, and risks breaking open pull requests across distributed developer clones while an attacker can still authenticate with the old token. Always **revoke first**, verify service continuity with the new credential, and only then scrub Git history if required.
:::

## Managing secret alerts through the GitHub CLI

Security automation pipelines inspect alert details, verify validity, and close alerts programmatically once a credential rotation workflow finishes:

```bash
# Inspect details of alert #41 including secret type, validity, and resolution state
gh api repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  --jq '{number: .number, state: .state, validity: .validity, type: .secret_type, push_protection_bypassed: .push_protection_bypassed}'

# Resolve alert #41 as revoked after AWS IAM key deactivation
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/41 \
  -f state=resolved \
  -f resolution=revoked \
  -f 'resolution_comment=IAM access key deactivated in AWS account 111122223333; CloudTrail verified clean.'

# Resolve alert #42 as used_in_tests for synthetic OAuth fixture
gh api --method PATCH repos/octo-analytics/etl-core/secret-scanning/alerts/42 \
  -f state=resolved \
  -f resolution=used_in_tests \
  -f 'resolution_comment=Verified synthetic fixture in tests/fixtures/oauth_sample.json; never issued in IdP.'
```

Notice the `resolution_comment` field: adding ticket IDs, cloud account verification notes, or rotation timestamps creates clear evidence for SOC 2 and ISO 27001 auditors inspecting closed alerts.

:::predict Predict before checking: a developer closes Alert #41 (`active` AWS IAM key) in GitHub as `revoked` via the UI, but forgets to deactivate the key in AWS IAM. If automatic validity checks run again or a responder clicks **Check validity**, what will GitHub report?
GitHub queries the AWS partner validation endpoint and continues to report **`active`** because marking an alert `revoked` in GitHub does **not** revoke the credential inside AWS IAM (unless the provider automatically revokes leaked public-repo credentials through partner notification). The team must deactivate the key inside AWS directly.
:::

## Decision lab: triaging mixed secret scanning alerts

Walk through the incident decision tree below to handle both Alert #41 and Alert #42 in the correct sequence without leaving credentials exposed or misclassifying findings.

```oca-lab
{
  "id": "ghs-l-2-3-secret-incident",
  "type": "branch",
  "title": "Secret scanning incident response triage",
  "prompt": "Decide the proper response sequence for an active AWS key in Git history and a synthetic OAuth secret in test fixtures.",
  "trademark": "Illustrative incident response workflow based on GitHub documentation. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub.",
  "start": "alert-41-first",
  "nodes": {
    "alert-41-first": {
      "prompt": "Alert #41 reports an active AWS IAM key committed four months ago across three branches. What is your FIRST action?",
      "choices": [
        {
          "label": "Run git filter-repo to purge the commit from main and three release branches before touching AWS IAM.",
          "verdict": "avoid",
          "outcome": "Active credential remains exploitable during history rewrite",
          "explain": "Copies may already exist in clones or caches, and rewriting history takes time while the key stays valid in AWS."
        },
        {
          "label": "Deactivate and rotate the key in AWS IAM, inspect CloudTrail logs, then remove references and resolve Alert #41 as revoked.",
          "verdict": "best",
          "outcome": "Exposure neutralized immediately",
          "explain": "Revoking at the provider cuts off unauthorized access immediately; afterward you clean code/history and close the alert as revoked.",
          "next": "alert-42-next"
        }
      ]
    },
    "alert-42-next": {
      "prompt": "Alert #42 flags a dummy OAuth secret in tests/fixtures/oauth_sample.json that has no corresponding entry in any identity provider. How should you handle Alert #42?",
      "choices": [
        {
          "label": "Verify it is strictly synthetic, resolve Alert #42 as used_in_tests with a comment, and evaluate excluding tests/fixtures/ in .github/secret_scanning.yml if fixtures recur.",
          "verdict": "best",
          "outcome": "Accurate classification and noise reduction",
          "explain": "Resolving as used_in_tests preserves audit accuracy, and secret_scanning.yml prevents repeated noise on approved mock fixture paths."
        },
        {
          "label": "Delete the alert as false_positive so the security dashboard count drops to zero.",
          "verdict": "avoid",
          "outcome": "Inaccurate audit record",
          "explain": "The pattern matched a valid-looking test credential rather than a non-secret string; used_in_tests is the accurate resolution reason."
        }
      ]
    }
  }
}
```

## Resolving the Monday escalation

To answer the engineering lead clearly:

- **Deleting files in a new PR does not close Alert #41 or Alert #42**: GitHub keeps secret scanning alerts open because historical commits still hold the values.
- **Alert #41 (`active` AWS key)**: Rotate and deactivate the key inside AWS IAM first, check CloudTrail logs, replace the secret with an environment variable or Actions secret, scrub Git history if company policy requires it, and resolve the alert as **`revoked`**.
- **Alert #42 (test fixture)**: Confirm the value is strictly synthetic, resolve the alert as **`used_in_tests`**, and exclude `tests/fixtures/**` via `.github/secret_scanning.yml` if teams intentionally maintain non-live test fixtures there.
