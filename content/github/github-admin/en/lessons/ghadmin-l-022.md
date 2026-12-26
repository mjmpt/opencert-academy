---
id: ghadmin-l-022
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.6
lang: en
title: Coordinate a GitHub security response
summary: Use GitHub investigation signals in a documented response plan, with owners for containment and recovery.
origin: ai-draft
sources:
- url: https://docs.github.com/en/code-security/reference/security-incident-response/investigation-tools
  title: Investigation tools for security incidents
  checked: '2026-12-13'
  expect:
  - Triage what GitHub has already detected
  - identify which repositories are affected
- url: https://docs.github.com/en/code-security/concepts/security-at-scale/security-overview
  title: Security overview
  checked: '2026-12-13'
  expect:
  - All views show information and metrics for the default branches
  - If there are no alerts shown in security overview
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
A regional health services company receives a report that a developer credential may have been committed to a repository. The security lead asks the GitHub administrator to coordinate containment across 140 repositories, preserve a clear record, and avoid declaring the incident closed merely because one alert disappears. The response plan must use the signals GitHub provides while assigning human owners for actions outside GitHub.
:::

## What you need to know

### Turn an alert into a response workflow

A response plan defines who makes decisions, which evidence is collected, what containment actions are approved, how affected services are checked, and who communicates status. GitHub provides investigation tools and alert histories, but a product view does not replace the organization's incident command process. Define an incident lead, repository owner, security analyst, and communications contact before an event. Assign backups so a single unavailable administrator cannot stall containment.

Start with the report's confidence and scope. A secret scanning alert identifies a detected credential pattern, but it does not prove that the credential was used. Conversely, an absence of an alert does not prove that no secret was exposed. Alert availability depends on the relevant security features being enabled and configured before the incident. Logs and dashboards also have permission and retention boundaries. A response plan should state what evidence is available and record its retrieval time.

### Establish scope and evidence

Use security overview to locate repositories and review security alerts. The overview consolidates security alert information and supports filtering. Its views describe default branches and data visible to the current user. Members may have restricted visibility based on their repository access. At enterprise level, seeing aggregated information does not automatically grant repository level access. Identify the correct organization and request the appropriate owner or security manager to perform scoped review where needed.

Capture the alert URL, repository, branch or commit reference, alert type, timestamps, current status, assigned owner, and actions taken. The alert timeline records status changes. Many timeline events also create audit log events. Preserve the relevant context under the organization's evidence retention procedure. Do not copy the suspected credential into a ticket or chat. Record a safe fingerprint or provider identifier when available, and store any evidence in an approved restricted location.

### Contain without destroying useful evidence

For an exposed credential, coordinate with its issuer or owner to revoke or rotate it. Removing a string from the latest file does not invalidate a credential already copied. If it appeared in history, assess the repository and downstream systems that may have fetched it. Restrict access or pause automation only when the incident lead approves the impact. A broad organization setting can interrupt unrelated services, so record the target and expected effect before applying it.

Containment and remediation are related but separate. Revocation prevents further use of that credential. Removing it from source control reduces continued exposure. Reviewing logs at the credential issuer can help determine use, subject to that provider's capabilities. GitHub alert closure documents the alert state; it does not certify that every dependent system is clean. The owner should verify the replacement credential works only in its intended consumer and that the old credential fails.

### Use views with their limits

Security overview can help identify repositories with active alerts and whether security features are enabled. It cannot detect what a disabled feature never scanned, and its summaries omit some categories described in the documentation. The interface is useful for triage and prioritization, not as the only evidence source for a compliance conclusion. For historical consistency, use the audit log where appropriate because dashboard metrics may change when repositories or alert records change.

A useful plan maps signal to next action. A secret alert triggers credential owner contact and exposure review. A new burst of alerts can indicate spread or exploitation and requires escalation. A code scanning alert may need a maintainer to validate reachability and patch safely. In each case, record a decision, owner, due time, and evidence. Avoid treating every alert as equal severity; prioritize by credential privilege, repository sensitivity, observed use, and business impact.

### Close with explicit criteria

The incident lead should define closure criteria at the start. They may include credential revocation, consumer migration, affected repository review, audit log and provider log review, verified service health, and a documented risk decision for unresolved findings. A ticket marked resolved is only one part of closure. Record lessons that change policy, such as a new token approval requirement, a secret scanning rollout, or an escalation contact update.

| Response activity | GitHub can contribute | Human control still required |
|---|---|---|
| Identify affected repositories | Security overview and alert views | Confirm coverage and access gaps |
| Track alert history | Alert timeline and related audit events | Preserve evidence and build chronology |
| Limit credential exposure | Secret alert context and repository controls | Revoke with issuer and test old credential |
| Confirm recovery | Repository and workflow status | Validate application and business service |

## How it works in practice

A security analyst reports a likely deployment token in `payments-api`. The organization has secret scanning enabled in some repositories, not all. The administrator opens the alert, records its URL and commit reference in the restricted incident case, and tells the incident lead that detection coverage is partial. They do not paste the token into the case.

1. The incident lead assigns the credential owner and an application owner. The credential owner checks the issuing service's activity records while the application owner identifies consumers.
2. The credential owner revokes the exposed token and issues a replacement through the approved secret store. The team updates the workflow secret and confirms a deployment uses the replacement.
3. The administrator queries security overview for related secret alerts and repositories. They ask organization owners to review repositories outside their own access and document which repositories lack prior scanning coverage.
4. The response team reviews the alert timeline and relevant audit events, preserving timestamps and actor information in the restricted case. They separately request provider logs for evidence of token use.
5. The application owner confirms deployment health. The incident lead records whether any unscanned repositories require additional review and keeps the incident open until owners report completion.

The written record distinguishes verified facts from hypotheses. For example, “token appeared in commit `abc123`” is evidence. “No misuse occurred” is a conclusion that requires logs and a defined lookback period. Keep access to the case limited to responders. If the credential has broad privileges, include the relevant service owner and identity team because repository cleanup alone cannot establish that downstream systems are safe.

:::predict A report claims a workflow artifact exposed customer identifiers. Run records show two downloads, both by authorized maintainers, and the producing job is still identifiable. What should the response lead do first?
During a response exercise, the incident lead receives a report that a workflow artifact may contain customer identifiers. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

:::warning Common pitfalls
- **Treating a clean dashboard as proof of safety.** Confirm which features were enabled and which repositories are visible.
- **Deleting the visible string without revoking it.** A copied credential can remain valid after source cleanup.
- **Closing the alert as incident closure.** Verify credential use, consumers, and application recovery separately.
- **Pasting the credential into a ticket.** Preserve a safe reference and keep secrets out of ordinary collaboration systems.
- **Assuming enterprise visibility grants repository access.** Assign a user with the necessary organization role to inspect details.
:::

:::exam-lens Exam focus
- Build a response sequence with named decision makers, evidence, containment, recovery, and closure criteria.
- Use security overview and alert timelines as investigation aids while accounting for feature coverage.
- Distinguish an alert state change from confirmation that an exposed credential is harmless.
- Escalate when scope, permissions, or evidence sources are outside the administrator's access.
:::

## Worked case: evidence to decision

During a response exercise, the incident lead receives a report that a workflow artifact may contain customer identifiers. The first message says the artifact was downloaded by an unknown person, while the repository audit shows only two authorized downloads. Competing explanations include a mistaken interpretation of an internal test account, a broader access path not reflected in the initial review, or actual exposure through a copied artifact. The response lead records the report time, affected repository, artifact name, retention state, and known download actors. They preserve relevant run and repository evidence before changing retention or deleting the artifact. Access is limited through supported administrative controls while the team validates the identity and scope of each download. The team does not publish the suspected identifiers in an issue or paste them into a general incident channel. It asks the workflow owner to identify which job produced the artifact and whether the same data appears in logs or later artifacts. The incident record separates confirmed facts from hypotheses. Once the source and exposure scope are established, the owner removes or replaces the artifact as appropriate, addresses the workflow output, and records the verification that no equivalent exposure remains. Closure requires an owner, evidence, and a follow-up check.

## Summary

- A response plan assigns owners and closure criteria before a security event.
- Security overview helps find alerts but cannot show issues that enabled features did not detect.
- Revoke exposed credentials at their issuer and remove their exposure from repositories.
- Preserve alert and audit context without copying the secret into tickets.
- Confirm consumer migration and service health before closing the incident.
