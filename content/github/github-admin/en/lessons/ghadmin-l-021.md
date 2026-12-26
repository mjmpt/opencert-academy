---
id: ghadmin-l-021
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.5
lang: en
title: Triage Dependabot alerts and manage security advisories
summary: Prioritize dependency alerts, use security updates carefully, and coordinate vulnerability disclosure through
  advisories.
origin: ai-draft
sources:
- url: https://docs.github.com/en/code-security/concepts/supply-chain-security/dependabot-security-updates
  title: Dependabot security updates
  checked: '2026-12-13'
  expect:
  - Dependabot automatically tries to fix it
  - minimum version that includes the patch
  - specified in a manifest or lock file
- url: https://docs.github.com/en/code-security/how-tos/manage-security-alerts/manage-dependabot-alerts/view-dependabot-alerts
  title: Viewing and updating Dependabot alerts
  checked: '2026-12-13'
  expect:
  - You can also audit actions taken in response to Dependabot alerts
  - The dismissal comment will be added to the alert timeline
  - Unfixed dismissed alerts can be reopened later
- url: https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/report-privately
  title: Privately reporting a security vulnerability
  checked: '2026-12-13'
  expect:
  - Some public repositories configure security advisories
  - anyone can submit a private vulnerability report to the repository maintainers
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A software company’s product team receives a Dependabot alert for an outdated authentication library shortly before a release freeze. The alert offers a patched version, but the team has not tested that version against its integration suite. At the same time, a researcher privately reports a separate vulnerability in a public repository. The administrator must preserve a triage trail, make a controlled dependency change, and route the report through a private disclosure process.
:::

## What you need to know

### What a Dependabot alert means

Dependabot alerts identify vulnerable dependencies discovered in a repository’s dependency graph. Each alert contains details that help the team understand the affected package and vulnerability. The alert does not itself prove that the vulnerable code path is reachable or that exploitation occurred. Review the ecosystem, manifest or lockfile, affected version range, patched version, severity information, and any available reachability evidence before deciding what action is appropriate.

Alerts can be viewed and filtered in the repository’s Dependabot tab. Repository administrators, organization owners, and users with appropriate write or maintain access can manage alerts, subject to repository permissions. Keep access limited to people who must investigate or remediate the finding. Organization policy can define escalation targets and service expectations without giving every user administrative rights.

### Security updates and pull requests

When Dependabot security updates are enabled and a vulnerable dependency is represented in the dependency graph, Dependabot can attempt a compatible update. If it finds a path to a fixed version, it can open a pull request that updates the dependency to the minimum version containing the patch. The pull request links to the alert. Security updates require the dependency graph and Dependabot alerts, and the dependency must be specified in a manifest or lockfile for the update process.

An automated pull request is a proposed change, not authorization to release it. Review the dependency diff, compatibility notes, lockfile changes, tests, and build results. Follow the same branch protection and approval requirements used for other code. If no compatible update is produced, the alert remains a team problem requiring a manual upgrade, mitigation, or documented disposition.

### Dismissal and audit trail

A team may dismiss an open alert when it has assessed the finding and selected a documented reason. A dismissal closes the alert for triage purposes, but does not patch the dependency. Unfixed dismissed alerts can be reopened later. A comment added to the dismissal becomes part of the alert timeline and helps explain the decision during an audit. Use a concise justification that names the evidence, owner, and review condition. Avoid vague comments such as “not applicable” when the reason is not recorded.

An auto-triage rule can change alert handling at scale. Administrators should review the rule’s target criteria and behavior before enabling it. A rule that automatically dismisses too broadly may hide newly relevant vulnerabilities. Prefer scoped rules that are tested against existing alert metadata, reviewed by security owners, and monitored for unexpected outcomes. A dismissal policy should preserve a route for reopening or reassessing alerts when package usage changes.

### Security advisories and private reporting

GitHub security advisories support coordinated vulnerability handling. A public repository can enable private vulnerability reporting so a researcher can send a report directly to maintainers without posting technical details publicly. This capability is separate from the repository’s `SECURITY.md` policy. A security policy provides guidance for contacting maintainers, but it does not by itself enable GitHub’s private reporting form.

Administrators should establish who receives reports, how access to the report is restricted, how impact and affected versions are validated, and how a fix and disclosure timeline are coordinated. Do not place unpatched vulnerability details in a public issue or pull request. If the repository lacks private reporting, follow the contact method in its security policy or identify an appropriate maintainer contact. For an internal response, keep the advisory draft and remediation discussion in approved private channels until disclosure is coordinated.

## How it works in practice

The authentication-library alert appears in the repository’s Dependabot tab. The maintainer opens the alert, checks the package ecosystem and affected versions, confirms the dependency is direct or transitive, and reviews the recommended fixed version. The team checks whether a Dependabot security update pull request exists. If it does, the maintainer runs the normal tests and confirms the lockfile changes only the intended dependency graph. The security lead tracks the alert to the pull request and release.

If the update is unsafe during the release freeze, the team does not silently dismiss the alert. It records why immediate adoption is deferred, who owns the upgrade, what compensating control applies, and the review date. If an authorized user dismisses the alert, they select the accurate reason and add that context to the dismissal comment. The team keeps the alert visible in its risk register until the fixed version is deployed. If circumstances change, an unfixed dismissed alert can be reopened.

Separately, a researcher uses the public repository’s private reporting feature. The maintainer acknowledges receipt through the private workflow, restricts discussion to the response group, reproduces the issue in a controlled environment, and identifies affected releases. The maintainers prepare a patch and coordinate testing and disclosure with the researcher. The public announcement should wait until the fix and release plan are ready, following the organization’s policy and applicable commitments.

At the enterprise level, administrators can enable security features across eligible repositories and define alert ownership. They should measure open alerts by severity and age, monitor update pull request outcomes, and sample dismissed findings to ensure decisions remain valid. A dashboard that counts only closed alerts is misleading because closures may represent either a fix or a dismissal. Report those outcomes separately.

### Escalation decisions

A high-severity dependency alert in an internet-facing service should be routed according to the response plan, even if a patch pull request is available. The response team assesses exposure, reachability evidence, available mitigations, and release timing. A private vulnerability report should go to the maintainers authorized to assess and coordinate it, not to a public issue queue. In both cases, the administrator provides a clear owner and next action rather than assuming an automated feature completes the response.

## Comparison

| Mechanism | What it does | What remains for the team |
| --- | --- | --- |
| Dependabot alert | Identifies a vulnerable dependency in the dependency graph | Assess impact and assign remediation |
| Dependabot security update | Proposes an update to a patched dependency version | Review tests, compatibility, approval, and deployment |
| Alert dismissal | Records that an open finding was assessed and closed from the active list | Preserve rationale and reopen if the decision changes |
| Private vulnerability reporting | Gives a researcher a private route to repository maintainers | Validate, fix, coordinate, and disclose responsibly |
| `SECURITY.md` | Tells people how to report security issues | Does not itself enable GitHub private reporting |

:::predict The alert names package `northstar-auth` in the production lock file at version 4.2.1. A merged update pull request changes a development manifest only, and the alert timeline has no fixed event. The release manager says the merge closed the work. What is the next best action?
A release owner reports that a Dependabot alert remains open after a security update pull request merged. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

```oca-lab
{
  "id": "github-admin-021-case-branch",
  "type": "branch",
  "title": "Triage the dependency alert",
  "prompt": "Read the complete evidence at each node before choosing. Each decision has one best action and one action to avoid.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A dependency alert names `northstar-auth` 4.2.1 in the production lock file. The merged pull request changed only a development manifest, and the alert timeline still has no fixed event. Choose the next triage action.",
      "choices": [
        {
          "label": "Close the alert because any merged dependency pull request proves the vulnerable production path is fixed.",
          "verdict": "avoid",
          "outcome": "The alert closes without verifying the affected dependency.",
          "explain": "The unresolved alert and production lock file remain evidence that the exposure is not yet fixed."
        },
        {
          "label": "Keep the alert open, compare the affected production dependency path with the proposed patched version, and test the update before merging.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The production dependency path remains under review.",
          "explain": "The alert’s affected path is unchanged, so the merge does not demonstrate remediation."
        }
      ]
    },
    "verify": {
      "prompt": "A tested update changes the production resolution to the patched version, and the alert now reports fixed. What should the administrator do about the separate researcher report?",
      "choices": [
        {
          "label": "Publish the report details in a public issue so all maintainers can review it quickly.",
          "verdict": "avoid",
          "outcome": "The issue exposes report details before coordinated disclosure.",
          "explain": "The report is not evidence that the dependency alert is fixed and public disclosure is unnecessary for coordination."
        },
        {
          "label": "Continue the private reporting workflow, document the resolution and verification, and keep vulnerability details out of public discussion.",
          "verdict": "best",
          "outcome": "The reporter receives the verified result through the private workflow.",
          "explain": "The private report has its own disclosure path and should remain private while maintainers coordinate."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming an alert means the vulnerable code was exploited. Treat it as a finding to assess, not an incident conclusion.
- Merging an automated security update without review. Run tests and follow normal approval and release controls.
- Dismissing an alert because a patch is inconvenient. Record the rationale, owner, mitigation, and review point.
- Assuming dismissal removes the vulnerable dependency. It changes alert status, not package contents.
- Treating `SECURITY.md` as equivalent to private vulnerability reporting. Enable the feature separately when appropriate.
- Publishing a report before maintainers coordinate a fix. Keep vulnerability details in the private response path until disclosure is ready.
:::

:::exam-lens Exam focus
- Explain how dependency graph alerts differ from code scanning and how they are triaged.
- Identify the prerequisites for Dependabot security updates and the role of manifests or lockfiles.
- Distinguish proposing an update from approving and deploying it.
- Use dismissal reasons and comments to preserve a reviewable record.
- Distinguish GitHub private vulnerability reporting from a repository security policy.
:::

## Worked case: evidence to decision

A release owner reports that a Dependabot alert remains open after a security update pull request merged. The alert names the vulnerable package and affected manifest; the merged pull request changes the lock file, but the latest default-branch check is still red. One explanation is that the fix did not reach the affected dependency path. Another is that the merge has not yet produced a clean alert evaluation. A third is that the pull request changed a related package without satisfying the minimum patched version. The administrator compares the alert’s affected dependency and manifest with the merged diff, then checks the alert timeline and current branch result. The evidence shows the lock file still resolves the vulnerable version, so merge status alone is not proof of remediation. The owner reopens the dependency update, verifies the proposed version against the alert, and asks the service team to run the integration suite before merging. The alert remains assigned and visible until GitHub reports it fixed. The separate researcher report stays in the repository’s private reporting workflow. No public issue or broad channel is used to discuss details. This response preserves a clear distinction between an alert dismissal, a tested fix, and a private disclosure.

## Summary

- Dependabot alerts identify vulnerable dependencies visible in the dependency graph.
- Security updates can propose a minimum patched version through a linked pull request.
- Teams still review, test, approve, and deploy the proposed change.
- Dismissal records a triage decision but does not fix the dependency.
- Private vulnerability reporting is separate from `SECURITY.md` and supports private coordination.
