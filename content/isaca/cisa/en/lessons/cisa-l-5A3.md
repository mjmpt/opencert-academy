---
id: cisa-l-5A3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A3]
title: "Audit identity and access management"
summary: "A finance employee transfers into a reporting role but retains old payment permissions, while a shared integration account has no documented owner or review history."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Identity and Access Management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Access Control", "Identification and Authentication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A finance employee transfers into a reporting role but retains old payment permissions. A shared integration account also has no documented owner or review history. Managers believe the annual access certification covers both issues, but the latest review did not include service identities.
:::

## Follow identity from request through removal

Identity and access management (IAM) governs who or what can access information and systems, for which purpose, and under what conditions. An audit should trace the lifecycle from identity proofing and request through approval, provisioning, authentication, authorization, review, change, and removal. Each step should have an owner and evidence suited to the risk.

Start with the organization's identity sources and account inventory. Identify employees, contractors, suppliers, customers, service identities, emergency accounts, and privileged users. Compare authoritative personnel and vendor records with directories and important applications. Incomplete inventories make access review unreliable because reviewers cannot see the full population.

The transferring finance employee's permissions should be evaluated against the current role, not just employment status. Review how role changes are communicated, whether old access is removed, and whether new access is approved. A user can remain employed and still hold entitlements that are no longer appropriate.

## Evaluate approval and least privilege

Access requests should state the resource, business purpose, requested role, duration when temporary, and accountable approver. Approval should come from someone able to judge the business need. For sensitive access, consider separate approval from a system or data owner. Compare requested rights with actual permissions after provisioning.

Least privilege means limiting access to what is needed for assigned duties. Role-based models can make permissions consistent, but role definitions must be maintained as work changes. Examine role membership, inherited groups, exceptions, and conflicting duties. A title alone does not prove that a role is appropriate.

Segregation of duties reduces the chance that one person can initiate and conceal an improper transaction. Identify critical combinations in the business process, such as creating a supplier and approving payment. Test whether technical permissions permit the conflicting actions and how exceptions are approved, monitored, and reviewed. Compensating controls need evidence of operation.

## Test authentication and privileged access

Authentication controls establish or verify identity. Review the methods used for important systems, remote access, administrative functions, and recovery. Evaluate factors, enrollment, recovery, session handling, and exceptions in relation to risk. A stronger login step does not compensate for broad authorization after sign-in.

Privileged access deserves focused testing because administrator capabilities can change controls, data, or system configuration. Identify privileged groups and direct assignments, including cloud consoles, databases, network devices, and endpoint management. Determine whether privileges are individually attributable, approved, monitored, and periodically recertified. Shared administrative access can impair investigation unless compensating attribution exists.

Emergency accounts should be controlled and tested. Examine custody, approval, use notification, logging, post-use review, and credential change. Determine whether emergency access can work during failure of the normal identity platform. A sealed credential is not useful if no authorized responder can retrieve it, while an unrestricted shared secret creates exposure.

## Review nonhuman and external identities

Service accounts, API credentials, workload identities, and integration users may have broad or persistent access. Each should have an owner, documented purpose, approved permissions, and lifecycle. Review credential storage, rotation or renewal processes, interactive login restrictions where appropriate, monitoring, and retirement when an integration changes.

The shared integration account in the scenario may be technically required, but the absence of an owner and review creates uncertainty. Trace the account to the application, process, and responsible team. Inspect logs to determine whether activity can be attributed to a workload or person. If several integrations share one identity, assess the effect on least privilege and incident investigation.

Third-party access should be approved for a defined purpose and period. Review onboarding, authentication, supervision, session records, access removal, and contract end dates. A supplier's assurance statement does not prove that the organization's own access is correctly configured. Sample actual accounts and compare them with current engagements.

## Examine access reviews and monitoring

Access certification should present reviewers with understandable, complete information and a clear decision. Check review scope, frequency, reviewer authority, role context, privileged and service accounts, exceptions, and evidence that removals were completed. A checkbox review with no meaningful identity or permission details is weak evidence.

Test a sample of review decisions. Verify that revoked access was removed from every relevant system and that exceptions have owners and expiration or reassessment dates. Compare access reviews with role changes, terminations, incident findings, and application inventories. Follow unresolved exceptions to management decisions.

Monitoring can identify unusual access, failed sign-ins, privilege changes, and account misuse. Evaluate the events collected, alert logic, response ownership, and evidence of investigation. Monitoring should be proportionate and respect applicable privacy and labor requirements. An alert that is never triaged does not provide effective detection.

| IAM evidence | Audit test | Potential weakness |
| --- | --- | --- |
| Joiner, mover, leaver records | Compare event date to access change | Role transfer leaves old entitlements |
| Approval and role map | Trace need to effective rights | Approval is broad or uninformed |
| Privileged account list | Inspect membership and activity | Shared access blocks attribution |
| Service identity inventory | Trace to owner and workload | Credential persists after integration change |
| Certification evidence | Test decisions and removal | Reviewer sees an incomplete population |

## Conclude on access risk

For the finance employee, compare payment rights with current duties and inspect whether the transfer process should have triggered removal. For the integration account, determine whether ownership, scope, and monitoring are adequate. Evaluate both design and actual operation. Do not conclude that access is excessive solely because an account has a technical role label; establish effective capability and business context.

A clear finding identifies the affected accounts or population, the process weakness, and the potential business consequence. Recommendations may address timely transfer processing, complete recertification populations, nonhuman identity ownership, or privileged monitoring. Follow-up should verify access changes in target systems and confirm that recurring review includes accounts beyond employees.

## Trace an access change across systems

Choose a recent transfer, termination, privileged request, and service identity change. For each, compare the authoritative request with directory membership, application permissions, cloud roles, and the date access actually changed. Record delays and systems that require separate action. A central workflow may mark a request complete while an application account remains active.

For the finance transfer, determine whether payment rights were removed before the employee began the reporting assignment. Check whether the manager's certification displayed the role change and explained the permission. If the review occurred later, establish what compensating monitoring covered the interim. Report the duration and capability precisely, without implying misuse when none is evidenced.

:::exam-lens Test identity lifecycle and effective access
Evaluate population completeness, approval, least privilege, authentication, privileged and nonhuman accounts, reviews, and monitoring. Access governance succeeds when current permissions match a documented need and changes are evidenced.
:::
