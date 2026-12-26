---
id: sx-l-1.1
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-1.1]
lang: en
title: "Build a working security governance system"
summary: "Connect policies, operating procedures, configuration records, training, and oversight so enterprise security decisions have clear owners and evidence."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-19
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-12-19
    expect: ["Security and Privacy Controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2026-12-19
    expect: ["Risk Management Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional hospital is moving a scheduling service into a shared cloud platform. An audit found that security rules exist in several places, staff do not know which procedure is current, and nobody owns the inventory of data flows. The security director needs an operating model that assigns decisions, keeps configuration changes reviewable, and gives employees a consistent way to handle routine issues.
:::

## What you need to know

### Governance makes security decisions repeatable

Governance is the system used to set direction, assign authority, make decisions, and check whether those decisions work. It joins leadership commitments with day-to-day practices. A policy alone is not governance. The organization also needs an owner, supporting procedures, resources, communication, and evidence that people follow the rules.

A security program usually combines several document types. A policy states the outcome or rule the organization requires. A standard sets a specific minimum that can be checked, such as a minimum review period for privileged access. A procedure gives a person an ordered way to perform a recurring task. A guideline provides advice where context requires judgment. The distinction matters during an audit. If a team confuses advice with a mandatory standard, one department may treat a required safeguard as optional.

The document set should identify its owner, approver, scope, effective date, review cadence, and related records. Keep one authoritative copy. A repository with version history helps staff distinguish approved requirements from drafts. Communicate a change to the people who must apply it. Retire obsolete procedures so they do not remain in shared drives or local checklists.

### Frameworks help organize responsibilities

A framework gives an organization a structured way to describe control objectives, management activities, or service practices. It does not automatically make the organization compliant. Leaders select the parts that fit the organization, assign owners, and connect them to applicable obligations and risks.

Frameworks overlap in some areas but serve different purposes. A governance framework can help leadership oversee technology decisions. A service management framework can describe how changes, incidents, and service requests are handled. Security and privacy control catalogs provide a more detailed set of safeguards to select and assess. An organization can map its requirements across more than one framework, but it should maintain one clear implementation record. Copying an entire catalog without tailoring it can create a large checklist that hides the controls tied to actual risk.

### Asset and configuration records support control

An asset inventory answers what the organization owns or operates, who is responsible, where the asset is used, and whether it is supported. A configuration management database can connect assets to services, owners, dependencies, and change records. The database is useful only when teams maintain its information and agree on how updates occur.

The asset life cycle starts with acquisition or creation. Teams classify the asset, assign an owner, record its purpose and environment, configure it under an approved baseline, and track significant changes. At end of life, they remove access, preserve records where required, sanitize storage using an approved method, and update dependent services. Cloud resources can be short-lived, so inventory should be derived from reliable management records where possible and reconciled with owners.

Configuration management controls how a known baseline changes. A change request should state the business reason, affected services, security impact, test plan, rollback plan, approver, and maintenance window. Emergency changes may use an expedited path, but the organization still records the action and performs a follow-up review. Comparing approved configuration with actual state helps identify drift. The response is to establish whether the difference is authorized, correct it through change control, and update the record.

### Program management needs named owners

Security work crosses technical and business teams. A responsibility matrix can show who performs a task, who is accountable for its result, who provides input, and who needs updates. Keep one accountable owner for each decision. Two accountable owners can disagree, while no accountable owner leaves the decision unattended.

Training is part of the program when it addresses a real role or risk. New employees may need an overview of information handling and reporting channels. Administrators may need secure configuration and change procedures. Executives may need short decision exercises about risk acceptance and incident escalation. Record attendance and completion, but also check whether the intended behavior is understood. Training completion alone does not prove that controls work.

Governance, risk, and compliance tools can map requirements to controls, owners, evidence, and review dates. Automation can remind an owner that evidence is due or highlight a missing link in the record. A tool cannot decide whether a control fits a business process. Teams still validate the mapping, review exceptions, and keep evidence current.

## How it works in practice

The hospital security director receives an audit action to make the cloud scheduling service governable. She starts with the service owner and creates a small, reviewable record set.

1. Name the business owner and technical service owner. Record which decisions require approval from privacy, security, operations, and clinical leadership.
2. Link the service to its data classification, approved architecture, vendors, environments, and support contacts.
3. Identify the governing policy and the concrete standards the service must meet. Write procedures for access approval, change review, incident escalation, and recovery.
4. Put the requirements in the change workflow. A release cannot proceed until required checks and approvals have a recorded result.
5. Schedule a recurring review of owners, dependencies, exceptions, and evidence. Route overdue tasks to the accountable manager.
6. During the audit, show the approved document, its owner and revision, the linked service record, the review evidence, and the change history.

The workflow can be represented as a control record:

```text
Requirement: Approved changes are reviewed for security impact
Owner: Scheduling service owner
Operator: Cloud platform administrator
Evidence: Change record, test result, approval, rollback plan
Review event: Each production change and quarterly control review
Exception path: Written risk acceptance with expiry and compensating control
```

This example does not require a single commercial GRC product. A controlled repository and ticketing system can be sufficient if they preserve approvals, ownership, history, and evidence. A larger tool may improve reminders and crosswalks, but it does not replace clear operating rules.

## Comparison table

| Record or practice | Main purpose | Example in the hospital | Review question |
|---|---|---|---|
| Policy | States mandatory direction | Patient scheduling data must be handled under approved privacy controls | Is the rule approved and in scope? |
| Standard | Sets a measurable minimum | Production access requires named approval and periodic review | Can an assessor test the requirement? |
| Procedure | Describes repeatable steps | Administrator documents and reviews a production change | Can the assigned role follow it? |
| Guideline | Gives recommended practice | Team guidance for choosing a useful dashboard view | Is it clearly advice rather than a mandate? |
| Inventory or CMDB record | Connects assets, owners, and dependencies | Scheduling service linked to its cloud resources and support team | Is the record current and reconciled? |
| Governance tool | Tracks owners, evidence, and status | Dashboard flags a control review past due | Has a person confirmed the mapped evidence? |

:::predict A cloud scheduling service has an approved access policy, but its data-flow inventory names no owner and two procedures have conflicting revision dates. Which item should the security director resolve first?
Name an accountable service and data-flow owner, then establish the authoritative approved procedure and reconcile the records. The conflicting dates mean staff cannot reliably apply the control, while the missing owner prevents anyone from validating the flow. A fresh policy statement alone would not resolve either operational gap. Record the decision, approval, affected teams, and review trigger.
:::

:::warning Common pitfalls
- Treating a policy as a complete procedure. Write the operational steps separately and assign them to a role.
- Copying framework controls without deciding applicability. Map each requirement to a business need, owner, and evidence source.
- Keeping an inventory with no update process. Add discovery and reconciliation responsibilities to service onboarding and change workflows.
- Giving two teams accountability for one decision. Name one accountable role and identify supporting teams as responsible or consulted.
- Counting course completion as proof of effective training. Check understanding and observe the related work practice.
- Automating stale mappings. Assign a human owner to validate changes in obligations, systems, and control evidence.
:::

:::exam-lens Exam focus
- Distinguish mandatory policy and standards from procedures and nonbinding guidance.
- Choose governance records that make ownership, approval, and evidence traceable.
- Connect configuration changes to a known asset, baseline, approver, and rollback plan.
- Use a responsibility matrix to resolve gaps and overlaps in security work.
- Treat framework and GRC tools as management aids that require tailoring and review.
:::

## Summary

- Governance turns security direction into owned decisions and reviewable practices.
- Policies, standards, procedures, and guidelines have different roles.
- Inventories and configuration records need named owners and maintenance workflows.
- Change control links the business reason to testing, approval, and rollback.
- Training and automation support a program but do not prove that controls are effective.
