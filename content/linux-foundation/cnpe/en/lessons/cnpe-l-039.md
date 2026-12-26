---
id: cnpe-l-039
exam: cnpe
objective_ids:
- cnpe-5.5
lang: en
title: Gate dependency and source checks in pull requests
summary: Place dependency and source scanning before merge, define actionable failure rules, and preserve evidence
  for review.
origin: ai-draft
sources:
- url: https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/manage-your-dependency-security/configure-dependency-review-action
  title: Configuring the dependency review action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - catch vulnerabilities before they are added to your project
  - 'fail-on-severity: critical'
- url: https://docs.github.com/en/code-security/how-tos/find-and-fix-code-vulnerabilities/integrate-with-existing-tools/upload-sarif-file
  title: Uploading a SARIF file to GitHub (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - see code scanning alerts from third-party tools
  - 'security-events: write'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A platform team supports 40 product repositories and one shared Kubernetes delivery workflow. An application pull request upgrades a library and changes an authentication handler. The release manager needs evidence that newly introduced dependency risks and source defects were checked before the merge, with a clear path for a maintainer to resolve findings.
:::

## What you need to know

### Scan changes at the point where they are reviewable

A delivery pipeline should run checks while a proposed change is still a pull request. That timing lets the author revise a manifest or code change before it becomes part of a release branch. A dependency review compares dependency changes between revisions. It can expose newly added, updated, or removed packages and vulnerability information, including indirect dependencies represented in lock files. This is different from a periodic inventory scan: the pull request check answers what this change is introducing.

A source analyzer checks program text and data flow for patterns associated with defects. It complements dependency analysis because a project can use safe dependencies and still contain unsafe code. It also complements runtime tests. Tests check chosen behaviors; a static analyzer can identify risky paths that the selected tests do not exercise. None of these checks proves that a service is secure. Together they create review signals tied to a specific proposed revision.

### Make policy explicit and maintainable

A scanner finding is an observation. A gate is a policy decision about whether that observation blocks progress. Choose the decision before a busy incident forces an informal exception. A team might fail a pull request when a new dependency introduces a critical vulnerability, while reporting lower severities for triage. Another organization may block a particular license category. Keep these rules in reviewed configuration and ensure the check is required by branch protection. A red result that can be ignored without a recorded decision is not an enforcement control.

Severity is useful for prioritization, but it does not capture exposure by itself. A severe vulnerability in an unreachable development tool may be less urgent than a moderate issue in a public authentication path. The dependency review action supports severity and scope settings, but maintainers still need to assess reachability, affected versions, mitigations, and deployment context. The gate should prevent newly introduced unacceptable risk. Existing findings need an owned remediation plan so a repository is not permanently blocked by unrelated backlog.

### Keep findings attached to code and revision

Static analysis tools can emit SARIF, a standard format that carries rule and location information. A CI workflow can upload that result so reviewers can inspect alerts in the repository. The uploaded analysis must represent the code revision that was scanned. If a team uploads results from multiple tools or code slices for the same commit, use distinct categories so one upload does not replace another. Keep the workflow permissions narrow. A reporting step often needs `security-events: write`; it should not receive broader write access merely for convenience.

Make failure behavior and reporting behavior separate choices. A tool can create a machine-readable report and still return a nonzero status to stop a job. Avoid using `|| true` as a default around a scanner: it can turn both tolerated findings and scanner crashes into a green job. If an initial rollout uses report-only mode, label it temporary, assign an owner, and set a date for enforcing the gate. Preserve the report as a build artifact or code scanning record, and retain the commit identifier, tool version, policy revision, and job result.

### Comparison

| Check | Main question answered | Typical pipeline point |
|---|---|---|
| Dependency review | What dependency changes does this pull request introduce? | Pull request before merge |
| Static source analysis | Does changed source contain a detectable risky pattern? | Pull request or build job |
| Unit and integration tests | Do selected behaviors match expected outcomes? | Pull request and release validation |
| Runtime monitoring | What is happening in the deployed service? | After deployment |

A mature platform uses these checks together. Runtime monitoring cannot serve as a substitute for checking an unsafe dependency before release. Likewise, a clean static report does not demonstrate that production configuration is correct.

## How it works in practice

A platform engineer adds a pull-request workflow with read-only repository access and the dependency review action. The repository has an agreed rule to reject newly introduced critical findings. The workflow below shows the core shape. The exact action version should follow the organization’s dependency update and pinning policy.

```yaml
name: Dependency Review
on: [pull_request]
permissions:
  contents: read
jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: critical
```

The repository owner configures the check as required for merging. When a library update is proposed, the action compares the pull request dependency graph with its base. If the proposed version adds a known critical vulnerability, the check reports the package and blocks the required status. The author can choose a patched version or document why an approved exception is appropriate. The exception should identify the advisory, affected component, compensating control, owner, and expiry date. An exception is not a permanent replacement for upgrading.

The source-analysis job follows the same review path. It runs the chosen analyzer against the pull request revision and emits a SARIF report. A separate upload step publishes the report with a tool-specific category. Reviewers then see findings associated with source locations instead of searching a raw build log. If a repository uses several language or path analyses, give each analysis a stable distinct category. Confirm that the report belongs to the exact commit under review and that the upload step has only the required security event permission.

A safe operational sequence is: validate workflow syntax; create a test pull request with a known benign change; confirm the scanner starts and produces a report; verify that a deliberately vulnerable fixture in a nonproduction branch makes the intended status fail; then remove the fixture. The test verifies both result generation and enforcement. A check that runs but is not a required merge status may provide visibility without preventing a release.

For a real finding, the reviewer records its package or source location, affected revision, severity, and disposition. The author updates code, dependency lock files, or policy, then reruns the workflow. Reviewers inspect the new result rather than relying on an old green run. If a scanner service is unavailable, the pipeline should fail closed for a release gate or use an explicitly approved alternate procedure. It should not silently skip the step while reporting success.

### Evidence record

Retain a compact record for audits: repository and commit, workflow run, scanner identity and version, policy version, report location, finding disposition, approver, and any exception expiry. For a centralized platform, publish the workflow as a maintained template and monitor repositories for drift. A template does not guarantee adoption if teams can remove it or make its status optional. Branch protection and periodic configuration checks close that gap.

### Diagnostic follow-up

A pull request is marked green, but the dependency change was pushed after the displayed scan completed. The green status belongs to an earlier revision and is not evidence that the current patch passed. Compare the check's commit SHA with the PR head, confirm the changed manifest or lockfile is within scanner paths, and inspect report timestamp and policy version. If stale or excluded, rerun the required check against the current revision and block merge until the expected result is attached. Do not treat a local scan as equivalent to the required gate unless workflow records the same inputs and policy. Preserve the report alongside the commit identity.

:::predict The PR status is green, but its latest dependency commit was pushed after the scan completed. What should the reviewer verify before approving merge?
Compare scanned commit SHA with current PR head, inspect path coverage and report time, and confirm active policy version. Require a completed result for the current revision, then retain the report with that commit.
:::

:::warning Common pitfalls
- **Scanning only after deployment.** Run introduction checks on the pull request so authors can fix a change before it merges.
- **Treating a green test suite as dependency evidence.** Tests do not establish that a newly added package has no known advisory.
- **Ignoring lock files.** Review the resolved transitive dependency changes, not just the top-level manifest edit.
- **Making every finding an unreviewed hard block.** Define severity and scope rules, assign backlog owners, and document exceptions with expiry.
- **Swallowing scanner failures.** Preserve nonzero exit behavior for required checks and report infrastructure errors as failures.
- **Uploading ambiguous reports.** Associate results with the scanned commit and give distinct analyses unique categories.
:::

:::exam-lens Exam focus
- Place vulnerability and compliance checks before a change is merged or released.
- Distinguish dependency review from source analysis, testing, and runtime monitoring.
- Explain how a policy threshold turns a scan result into a delivery gate.
- Identify the least privilege needed to upload a scan report.
- Preserve enough metadata to connect a finding and its resolution to a specific revision.
:::

## Summary

- Pull-request dependency review identifies risk introduced by a proposed package change.
- Source analysis finds code patterns that dependency checks and tests may not detect.
- A required status and an explicit policy make a scanner an enforceable gate.
- SARIF can connect third-party results to code scanning alerts.
- Record the revision, tool, policy, report, and disposition for later review.
