---
id: awsscs-l-015
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: en
title: Coordinate incident actions from triage through recovery
summary: Turn a cloud security alert into a scoped, authorized response with evidence
  and verified service restoration.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: Operations, Security Pillar
  checked: '2026-12-13'
  expect:
  - Operations is the core of performing incident response
  - these phases do not necessarily happen sequentially
- url: https://docs.aws.amazon.com/security-ir/latest/userguide/recover.html
  title: Recover, AWS Security Incident Response User Guide
  checked: '2026-12-13'
  expect:
  - restore systems to normal operation
  - AWS Security Incident Response does not directly help with recovery of systems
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
A healthcare software company receives several related security alerts across two AWS accounts. One alert concerns unusual access to a storage bucket, while another reports a new compute resource in an unfamiliar Region. The response commander needs teams to contain immediate harm, establish scope, preserve evidence, and restore service without assuming that every action follows a fixed sequence.
:::

## What you need to know

### Use the response phases as a working model

AWS describes incident operations through detection, analysis, containment, eradication, and recovery. Detection identifies a potential event. Analysis determines whether it is an incident and assesses scope. Containment limits impact. Eradication removes unauthorized resources or artifacts and addresses causes. Recovery restores systems to a known safe state and monitors them to verify the threat does not return. These phases help teams reason about the work, but they are not a rigid checklist that always advances once in order.

For example, new evidence during recovery may reveal that another account is affected. The team returns to analysis and containment. A first containment step may occur before the full scope is known if destructive activity is ongoing. The commander should state what is known, what remains uncertain, and why an action is time-sensitive. This avoids presenting a guess as a conclusion while allowing responders to reduce immediate risk.

### Establish scope and preserve useful evidence

Create a case timeline with the alert source, event times, account, Region, principal, resource identifiers, and actions taken. Distinguish event time from detection time. A delayed finding may arrive after an attacker has already moved to another resource. Use CloudTrail, service logs, network telemetry, configuration history, and application records that cover the relevant accounts and time range. Check whether each source was enabled and retained. If the record is unavailable, state that limitation instead of inferring that the event did not occur.

Scope beyond the resource named in the alert. Identify related identities, network paths, data stores, snapshots, images, and resources created by the same principal. Search across accounts and Regions the credentials or deployment mechanism can reach. Local account owners may know dependencies that a central team cannot see.

Preservation should be proportionate to the incident. Retain relevant logs, findings, resource policies, and configuration before making changes that overwrite them. Restrict access to evidence and record its custodian. Follow internal legal, privacy, and regulatory processes when sensitive data may be involved. A cloud service or support team can provide guidance within its service boundaries, but the customer remains responsible for deciding what evidence to retain and for implementing remediation.

### Choose containment based on impact and reversibility

Containment decisions balance ongoing harm, service availability, evidence needs, and how easily the action can be reversed. Examples include isolating an instance, revoking a role session, denying access to a bucket, disabling a key, or blocking a network route. The right action depends on the resource and the attacker’s current capability. A deny-all policy may stop a principal quickly but also stop legitimate workloads. A restrictive security group may block new network paths while an existing tracked connection remains active.

Prepare these controls before an incident. Keep break-glass access separate, test that responders can reach required accounts, and define who can authorize high-impact actions. An emergency action should name the affected resources and expected business effect. Record the approving authority and the result. If automation is used, make the target selection explicit and test it in a safe environment. A broad wildcard can turn one compromised resource into a widespread outage.

### Separate eradication from restoration

Eradication removes the threat and corrects the weakness that enabled it. This can involve deleting unauthorized resources, revoking credentials, patching vulnerable software, tightening trust policies, or replacing a compromised system. Preserve necessary evidence before removal. If the root cause remains unknown, avoid declaring eradication complete based solely on a successful command or a clean scan.

Recovery restores service from a trusted state and verifies security as well as availability. Consider whether to re-image a system, replace it from a known-good baseline, restore data, or roll forward through a fixed deployment. Test the restored service and its security controls. Confirm that logging is active and that monitoring can detect a return of the original behavior. A healthy endpoint response does not prove that the attacker cannot still use another credential or resource.

| Decision | Question to resolve | Evidence to record |
|---|---|---|
| Analyze | Is this activity unauthorized, and what else is in scope? | Finding, event timeline, affected identities and resources |
| Contain | Which action stops harm with acceptable impact? | Target, change, approval, validation result |
| Eradicate | What unauthorized access or artifact must be removed? | Root cause, cleanup evidence, remaining uncertainty |
| Recover | Can a trusted service return safely? | Build or restore source, functional checks, monitoring status |
| Review | What control or process failed, and who owns the fix? | Corrective action, owner, due date, retest result |

### Close with accountable follow-up

Post-incident work turns response observations into concrete improvements. Identify the detection gap, access-control weakness, logging limitation, or unclear ownership that delayed the response. Assign each action to an owner with a completion date and a way to verify the fix. Update playbooks and exercise the changed steps. A retrospective should not expose credentials or unnecessary personal data; it should preserve enough technical detail for the organization to improve controls and response time.

## How it works in practice

The bucket alert shows unusual reads from an assumed role. A separate detection reports a new instance in another Region. The commander opens one incident record and creates two workstreams: identity and data access, and compute resource investigation. The identity team first validates the access key and session issuer. The platform team checks whether the new instance came from an approved deployment. Neither team assumes that matching timestamps prove one alert caused the other.

The commander asks the storage owner to apply a scoped access restriction while preserving the original bucket policy and relevant CloudTrail records. The identity team revokes current sessions for the implicated role after confirming that the role is not needed for a critical active job. The platform team isolates the unfamiliar instance and records its original network attachments. These are containment actions. They do not yet establish how the credentials were exposed or whether any data was copied.

During analysis, investigators find that a build process wrote a temporary credential to a shared diagnostic artifact. They review the artifact’s access history, identify other roles available to that pipeline, and search for related API activity. The unfamiliar instance is not part of the same access sequence, so the teams document it as a separate event and validate its owner before removal. This prevents a plausible but unsupported link from driving destructive action.

For eradication, the owner removes the artifact, corrects the build output, rotates any long-term key exposed in it, and narrows the role’s trust and permissions. The team replaces the unknown instance with a validated deployment only after collecting the needed evidence. For recovery, they test the pipeline with a new session, confirm bucket access matches the approved use, and watch for repeated access from the suspicious source. The commander records recovery checks and leaves monitoring in place for the period defined by the incident plan.

A final review identifies owned actions: prevent credential-bearing artifacts, alert on unapproved role use, and rehearse session revocation. Each action has an owner, due date, and retest. Close after confirming threats are contained, evidence retained, and unresolved risks assigned.

:::predict One alert shows unusual bucket access and another reports new compute in an unfamiliar Region. Which response phase should the commander prioritize?
The commander should direct immediate analysis and targeted containment in parallel, based on the risk each resource presents. The team should preserve the relevant access records, confirm the compute owner and account, and restrict clearly unauthorized activity with reversible controls. It should not wait for a complete inventory before reducing active harm. At the same time, responders should avoid broad changes to the bucket or account until they understand legitimate dependencies. New evidence may send the team back to analysis, so keep decisions, owners, and timestamps in the incident record.
:::

:::warning Common pitfalls
- **Treating the phases as a one-way sequence.** Return to analysis when new evidence changes scope.
- **Assuming the alert’s named resource is the whole incident.** Follow identities and related API activity across the relevant accounts and Regions.
- **Waiting for certainty while active harm continues.** Use a proportionate, reversible containment step and document its basis.
- **Erasing configuration before preserving it.** Keep the original policy, resource state, and event records needed for analysis.
- **Calling a service check proof of security recovery.** Validate the root cause, identity controls, logging, and threat monitoring too.
- **Closing the case with vague lessons.** Assign specific corrective actions, owners, dates, and retest criteria.
:::

:::exam-lens Exam focus
- Apply detection, analysis, containment, eradication, and recovery to a changing incident.
- Balance containment speed against evidence, availability, and reversibility.
- Correlate findings with identity, resource, and event history to assess scope.
- Restore from a known safe state and verify that the threat does not return.
- Turn incident findings into owned, testable control improvements.
:::

## Summary

- Incident response phases guide work but may overlap or repeat.
- Scope identity, resources, Regions, and data access using retained telemetry.
- Select containment for the resource and threat, and record its operational impact.
- Eradication removes the cause; recovery verifies a trusted service state.
- Close with assigned improvements and a way to test each one.
