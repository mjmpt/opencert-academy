---
id: awsscs-l-010
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: en
title: Prepare the people, process, and technology for response
summary: Define responders, decision authority, access, and evidence handling before
  a security event occurs.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Design and test an incident response plan
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/aspects-of-aws-incident-response.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - All AWS users within an organization should have a basic understanding of security
    incident response processes
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/sec_incident_response_develop_management_plans.html
  title: SEC10-BP02 Develop incident management plans (AWS Well-Architected)
  checked: '2026-12-13'
  expect:
  - The first document to develop for incident response is the incident response plan.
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
A regional health services company has GuardDuty enabled in its production accounts, but an after-hours finding sat untouched for 47 minutes. The on-call engineer could not tell who could isolate the affected workload, where logs were retained, or whether the application owner could approve a shutdown. The security director asks for a response plan that can be used across accounts and tested before the next incident.
:::

## What you need to know

### Preparation is a designed capability

AWS frames incident response around preparation, operations, and post-incident activity. Preparation covers people, processes, and technology. These elements have to work together. An alert is not useful if nobody owns it. A named responder cannot act if access was never tested. A runbook is unsafe if it assumes an architecture that has changed. Build the response capability before an event, then check it as systems and staff change.

People preparation identifies the incident commander, security lead, workload owner, communications contact, and decision authority. Define primary and backup contacts, escalation rules, and handoff expectations. A small team may assign several roles to one person, but the plan should still state which decisions require another approver. For example, the security lead can quarantine a suspected instance while the service owner decides whether to stop a customer-facing service. Avoid relying on one employee or one mailbox.

Process preparation describes how a signal becomes a managed incident. It should define severity criteria, evidence handling, internal notifications, approvals, and closure. An incident plan is not a list of AWS products. It explains who does what when facts are incomplete. Keep concise runbooks for repeatable actions and a decision path for cases that need judgment. Include how the team records timestamps, affected account and Region, resource identifiers, and actions taken.

Technology preparation provides reliable visibility and authorized action. Confirm that detective controls generate findings, required logs reach a protected destination, and responders can query them. Confirm responders can access the accounts and tools needed for investigation. Use dedicated, least-privilege access paths. Test the actual access method, including role assumptions and emergency escalation, rather than assuming a policy is correct because it exists.

### Containment must preserve options

The plan should distinguish containment from eradication and recovery. Containment limits impact while preserving enough information to understand what happened. Disabling an exposed access key may be appropriate, but deleting a potentially compromised instance before collecting volatile evidence can destroy useful context. Network isolation, snapshots, credential revocation, and service shutdown have different effects. Match actions to the incident type and record the reason for choosing them.

Cloud response crosses account and Region boundaries. The plan should identify the central security account, workload accounts, log archive, and delegated administrator arrangements. It should explain how responders find the owner of an account and who can approve an action that affects shared infrastructure. A central team may coordinate response without having broad permanent write access in every account.

### Review after operations

Post-incident work turns response outcomes into changes. Record what worked, which handoffs stalled, and whether evidence was sufficient. Assign owners and dates to improvements. An exercise that reveals missing access is useful only when the gap is corrected and retested. Keep plan versions and architecture references current. Treat changes to account structure, services, and team ownership as triggers to review the plan.

## How it works in practice

The health company starts by mapping an alert path. GuardDuty finding delivery creates an event. The security queue assigns an analyst. The analyst validates the finding, opens an incident record, and pages the incident commander for a high-severity case. The commander confirms scope with the workload owner. A containment action is chosen from a documented decision table. The evidence custodian verifies the relevant logs and records identifiers before recovery begins.

The team writes a one-page contact and authority matrix. A security responder can disable a compromised access key and apply an approved quarantine control. A workload owner approves stopping a production database. The incident commander can declare an incident and coordinate a cross-team response. Legal and privacy contacts are notified according to the company’s internal thresholds. Every role has a backup and a tested contact route.

For each major service, the team stores a short architecture sheet: account ID, Region, owner, critical dependencies, data classification, log locations, and recovery path. The sheet does not contain credentials. It points responders to the protected log archive and to the documented role assumption procedure. The team checks that the log destination is available to responders but protected from routine modification by workload operators.

A response plan can use this decision sequence:

```text
Validate finding and affected resource
  -> classify severity and assign incident commander
  -> preserve relevant evidence
  -> select containment action with service owner
  -> verify containment and monitor for spread
  -> remove cause and recover from known-good state
  -> document decisions, gaps, and follow-up owners
```

This sequence is guidance, not a rigid waterfall. If containment fails or new indicators appear, return to analysis. AWS describes detection, analysis, containment, eradication, and recovery as phases that may not occur only once or in strict sequence. Record why the team moved back to an earlier phase.

During the first review, the analyst discovers the backup contact number is obsolete and the security role cannot read the log archive in one Region. The plan is not ready merely because the document is complete. The operations owner updates the contact directory; the cloud team grants the approved read path; a later exercise proves both changes work. Track these as operational readiness findings, separate from security findings about a real threat.

### Compare plan components

| Component | Answers | Evidence to keep current |
|---|---|---|
| People | Who leads, approves, investigates, and communicates? | Named primary and backup roles, escalation route |
| Process | How is an event classified and managed? | Severity rules, decision points, record template |
| Technology | Which data and actions are available? | Log paths, role access, tested tools and controls |
| Improvement | How are gaps corrected? | Findings, owners, due dates, retest results |

### Readiness review: make the authority path testable

The 47-minute delay is a coordination failure as well as a detection outcome. For each finding class, record who owns triage, who can approve containment, and who executes an approved change in the affected account. The application owner should understand what evidence responders will preserve and what service impact an isolation action may cause. The security account should provide the central finding and retained log location, but central visibility does not automatically grant the responder authority to change a workload. Define an escalation contact for an unavailable owner and a time-bound decision path. In a tabletop exercise, use a synthetic finding and walk through notification, account identification, evidence capture, containment approval, and post-action verification. The exercise should reveal missing permissions or unclear handoffs without isolating a real workload. Record the outcome and update the runbook, then repeat the scenario with the corrected roles. A plan is ready only when named people can explain their responsibilities and the evidence they need at each step.

:::predict A GuardDuty finding sat untouched for 47 minutes because ownership and authority were unclear; what must the response plan make explicit before another incident?
Name the on-call decision owner, the application and security contacts, containment authority, evidence locations, and escalation path across accounts. Rehearse a scoped response so responders can preserve logs and make an approved isolation decision without waiting for an undefined permission handoff.
:::

:::warning Common pitfalls
- **Treating a tool deployment as a complete plan.** A detector cannot assign authority or approve a disruptive action. Define roles and decisions alongside technology.
- **Assuming the management account can do everything.** Cross-account access depends on role and policy configuration. Test the exact approved responder path.
- **Writing one response for every event.** Credential exposure, malware, and public data exposure require different containment choices. Use branches and decision criteria.
- **Destroying context during containment.** Deleting or rebuilding a resource too early can remove evidence. Preserve relevant artifacts when the situation permits.
- **Leaving improvements as meeting notes.** Assign owners and retest important fixes. Otherwise the same access or contact gap remains.
:::

:::exam-lens Exam focus
- Relate people, process, and technology preparation to operational readiness.
- Distinguish preparation, incident operations, and post-incident improvement.
- Choose containment that reduces impact while preserving investigation options.
- Recognize that cloud incident response spans accounts, Regions, teams, and evidence sources.
:::

## Summary

- A response plan connects people, processes, and technology before an event.
- Named roles need tested access, current contacts, and clear decision authority.
- Containment should reduce harm while preserving useful evidence where feasible.
- Response phases can repeat as new information changes the investigation.
- Track readiness gaps through ownership, correction, and retesting.
