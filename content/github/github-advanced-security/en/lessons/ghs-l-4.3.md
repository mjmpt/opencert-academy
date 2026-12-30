---
id: ghs-l-4.3
exam: github-advanced-security
exam_version: "skills measured as of July 2026"
objective_ids: [ghs-4.3]
lang: en
title: "Analyzing code scanning results, dataflow paths, alert lifecycles, and Autofix"
summary: "Interpret CodeQL dataflow paths and severity classifications, manage alert lifecycle states and dismissals in pull requests, and apply Copilot Autofix safely."
origin: ai-draft
sources:
  - url: https://docs.github.com/en/code-security/code-scanning/managing-code-scanning-alerts/about-code-scanning-alerts
    title: "Code scanning alerts (GitHub Docs)"
    checked: 2026-12-30
    expect: ["code scanning alerts"]
  - url: https://docs.github.com/en/code-security/code-scanning/managing-code-scanning-alerts/triaging-code-scanning-alerts-in-pull-requests
    title: "Triaging code scanning alerts in pull requests (GitHub Docs)"
    checked: 2026-12-30
    expect: ["triaging code scanning alerts in pull requests"]
  - url: https://docs.github.com/en/code-security/code-scanning/managing-code-scanning-alerts/about-autofix-for-codeql-code-scanning
    title: "Application card: GitHub security and quality AI features (GitHub Docs)"
    checked: 2026-12-30
    expect: ["github security and quality ai features"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pull request triage during a release freeze
A SaaS team opens a pull request refactoring a Node.js file-download endpoint two hours before a release cut. The **Code scanning results / CodeQL** check fails with a High severity Path Injection alert (`js/path-injection`), plus a Medium severity ReDoS alert (`js/polynomial-redos`). The developer thinks the file path is safe because an internal helper validates the file extension, and wants to dismiss the alert to unblock the merge. Reviewing the full dataflow trace and Autofix suggestion reveals why the check caught a real bypass.
:::

## Interpreting alert metadata, severity, and categories

Every code scanning alert in the **Security > Code scanning** tab (or inline on a pull request) bundles rule metadata, location context, and severity ratings so reviewers can judge impact without opening an IDE.

Each alert displays:

- **Rule name and ID**: For example, `Uncontrolled data used in path expression` (`js/path-injection`), linked to CWE tags such as `CWE-22` or `CWE-73`.
- **Alert severity and `security-severity` score**: CodeQL security queries carry a CVSS-derived numeric `security-severity` score (`0.1` to `10.0`) that maps to **Critical** (`9.0` to `10.0`), **High** (`7.0` to `8.9`), **Medium** (`4.0` to `6.9`), and **Low** (`0.1` to `3.9`). Non-security code quality queries (from `security-and-quality`) map to workflow problem levels (**Error**, **Warning**, **Note**) instead of CVSS security severities.
- **Category and tool**: Identifies which analyzer and workflow `category` (for example, `CodeQL /language:javascript-typescript` or `Trivy`) reported the finding, along with the branch where the alert is active.

When **code scanning protection rulesets** or repository branch settings are active, alerts meeting the configured threshold (such as **Security alerts: High or higher** or **All alerts**) cause the pull request's `Code scanning results` check to fail and block merge until fixed or formally dismissed.

## Tracing dataflow analysis insights

CodeQL's highest-value diagnostic view is **Show paths** on taint-tracking alerts. Rather than showing only the line where a dangerous function executes, CodeQL renders a step-by-step **dataflow graph** across files and helper functions:

1. **Source**: Where untrusted input enters the application, such as `req.query.reportId` in an Express route handler.
2. **Intermediate steps (propagators)**: Variable assignments, object property wraps, string interpolations, or helper return values that carry taint across modules without neutralizing it.
3. **Sink**: The sensitive API where tainted data triggers an exploit, such as `res.sendFile(fullPath)` or `fs.readFileSync(target)`.

```javascript
// Source: req.query.file (line 14 in routes/export.js)
function buildExportPath(fileName) {
  if (!fileName.endsWith(".csv")) {
    throw new Error("Invalid format");
  }
  // Propagator: path.join resolves "../" segments without confining to baseDir
  return path.join("/srv/exports", fileName);
}

// Sink: res.sendFile receives "../../etc/passwd?.csv" or "../../secrets.csv"
app.get("/download", (req, res) => {
  const safeName = buildExportPath(req.query.file);
  res.sendFile(safeName);
});
```

In the release-freeze scenario, clicking **Show paths** shows immediately why the `.endsWith(".csv")` check failed to stop the alert: an attacker submitting `../../config/keys.csv` passes the extension check, and `path.join("/srv/exports", "../../config/keys.csv")` walks out of `/srv/exports` to `/config/keys.csv`. Because CodeQL models `path.resolve` + `startsWith(baseDir + path.sep)` (or `fs.realpathSync` containment checks) as recognized **sanitizers**, only adding a canonical prefix check breaks the taint path and resolves the alert.

:::exam-lens Reading dataflow paths in triage
When an exam scenario asks how a developer can confirm whether a CodeQL injection or traversal alert is a true positive versus a false positive across multiple helper functions, the key capability is inspecting **Show paths** (the source-to-sink dataflow trace). Checking only the sink line hides upstream validation or missing sanitization.
:::

## Alert lifecycle, states, and responsible dismissal

GitHub tracks each code scanning alert through three lifecycle states:

| State | How the alert enters this state | Effect on PR checks and reappearance |
|---|---|---|
| **`open`** | Detected on an analyzed branch or pull request | Blocks PR merge if severity matches ruleset threshold |
| **`fixed`** | Subsequent scan on the same branch/category no longer detects the alert (or code is removed) | Automatically closed by GitHub; clears blocking check |
| **`dismissed`** | Manually closed by an authorized user with a documented reason (or approved under delegated dismissal) | Clears PR check for that alert fingerprint; remains hidden on default `open` filter unless reopened |

GitHub requires selecting one of three dismissal reasons whenever an alert is dismissed:

1. **`False positive`**: The alert does not represent a real vulnerability (for example, a custom sanitizer function neutralizes input before the sink, and CodeQL does not yet model that custom sanitizer).
2. **`Won't fix` (or acceptable risk / not used in production context)**: The behavior is intentional or mitigated by compensating controls, and the team formally accepts the risk.
3. **`Used in tests`**: The flagged pattern exists strictly in test fixtures, mock servers, or benchmark harnesses that never ship to production.

Dismissing an alert in a pull request suppresses it across that branch's alert view, and if **delegated alert dismissal** is enabled on the repository or organization, a developer with write access can only submit a *dismissal request* that a Security Manager or designated reviewer must approve before the PR check turns green. If someone later accidentally deletes the alert's fix or re-introduces the exact finding after it was marked `fixed`, GitHub **reopens** the alert (or creates a new alert if the fingerprint changed) on the next scan.

:::warning Dismissing alerts without root-cause verification
Marking a true positive as `False positive` solely to clear a red pull request check leaves the underlying vulnerability in production and removes it from default `open` Security Overview dashboards. Always verify the dataflow trace, fix true positives in code, and record an explicit justification comment in `dismissed_comment` whenever you dismiss an alert as `Used in tests` or `Won't fix`.
:::

## Accelerating remediation with Copilot Autofix and Agentic Autofix

When CodeQL raises an alert on a supported language, **Copilot Autofix** uses CodeQL's dataflow context plus large language model reasoning to generate a concrete remediation directly inside the pull request conversation or alert view.

Each Autofix suggestion includes:

- **A plain-language explanation** describing why the vulnerability is exploitable and how the proposed code edit blocks the attack path.
- **A multi-file diff preview** showing exact line edits (for example, switching string concatenation to parameterized SQL queries, or adding canonical `path.resolve` containment checks) across the source, intermediate helpers, or dependency imports (`package.json`, `pom.xml`) if a helper library is needed.
- **One-click `Commit suggestion` or `Edit` controls** so the developer reviews the patch, adjusts variable naming or error handling if necessary, commits to the PR branch, and lets the next CodeQL run verify that the alert transitions to `fixed`.

For backlog remediation outside active pull requests, **Agentic Autofix** extends this workflow: an engineer or security manager can assign one or more open CodeQL alerts (often batched inside a **security campaign**) to Copilot, which analyzes repository context, validates tests/builds where available, and opens a draft pull request with the proposed remediation for human review.

:::predict Predict before checking: Copilot Autofix proposes a commit on PR #88 that adds `path.resolve` containment validation. You click **Commit suggestion**. Does the CodeQL alert immediately transition to `fixed` the instant the commit lands?
**No.** Committing an Autofix patch updates the branch and triggers a new pull request workflow run. The alert transitions to `fixed` (and clears the pull request check) only after **CodeQL finishes re-scanning** the updated commit and confirms the vulnerability path is gone. Furthermore, Copilot Autofix can occasionally introduce subtle logic regressions or miss business-rule edge cases, so developers must always review the diff and run unit tests before merging.
:::

Returning to the release-freeze pull request, the engineer inspects **Show paths**, sees that `path.join` still allows `../` traversal past the `.csv` check, rejects the premature dismissal, applies and reviews the Copilot Autofix `path.resolve` containment check, and watches the subsequent CodeQL scan mark `js/path-injection` as resolved so the release ships cleanly.
