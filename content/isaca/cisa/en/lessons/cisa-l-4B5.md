---
id: cisa-l-4B5
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4B5]
title: "Assess disaster recovery planning"
summary: "A hosting failure triggers a recovery runbook, but teams discover that recovery credentials depend on the unavailable identity service and no one has rehearsed the alternate access path."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Disaster Recovery Plans"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "Contingency Planning Guide for Federal Information Systems"
    checked: 2026-12-31
    expect: ["information system contingency planning", "business impact analysis"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A hosting failure triggers a recovery runbook. Teams discover that recovery credentials depend on the unavailable identity service, and no one has rehearsed the alternate access path. The incident commander must decide whether to wait, use emergency credentials, or restore a different service first.
:::

## Define the recovery scope

A disaster recovery plan (DRP) organizes restoration of information systems and supporting capabilities after a disruptive event. It should reflect business priorities, approved recovery targets, dependencies, and available strategies. The plan is not a promise that every service will return instantly. It describes roles, order, procedures, communications, and validation for the conditions it covers.

Start by identifying the systems, facilities, data, suppliers, and operating teams within scope. Map each technology service to the business activities it supports. Confirm whether plans cover infrastructure, applications, identity, network, security tooling, data, and third-party components. A technically detailed runbook can still miss a critical dependency such as privileged access, software licensing, DNS, or external communications.

For the hosting incident, the identity service is a dependency of the recovery process itself. The auditor should determine whether emergency access is designed, protected, available, and tested. A procedure that assumes normal authentication during a failure of that authentication system contains a circular dependency.

## Review recovery authority and sequencing

Plans should define who declares a disaster, who coordinates recovery, who approves major decisions, and how roles are transferred when people are unavailable. Identify alternates and contact paths. Check whether authority covers activating a secondary environment, accepting degraded operation, invoking a supplier, and returning to normal service.

Recovery sequence should follow business impact and technical dependency. Some foundational services must be restored before applications, but sequence should be justified. Examine whether teams know the order and prerequisites, and whether parallel work is coordinated. Conflicting runbooks can create unsafe actions, such as restoring dependent systems against inconsistent data.

The plan should explain how recovery status is reported and escalated. Decision makers need a clear picture of services affected, target gaps, resource constraints, and choices. Status should separate confirmed facts from estimates. A recovery dashboard that shows infrastructure but omits business validation may mislead leaders into declaring service restored prematurely.

## Examine alternate capability and access

Assess the recovery strategy for each critical component. The alternate environment may be a separate facility, cloud region, provider, or rebuild approach. Determine its capacity, configuration, staff access, network paths, data availability, and supplier support. Verify that it is sufficiently independent from the failure scenario, while accounting for the cost and complexity of maintaining it.

Emergency accounts and recovery credentials require special attention. Review creation, custody, access approval, monitoring, rotation, and post-use review. Secrets should be available to authorized responders when normal services fail, but not broadly exposed or stored only inside the system they protect. Check that the recovery path preserves attribution and leaves evidence.

Consider dependencies such as encryption keys, certificates, configuration backups, build artifacts, licenses, and endpoint tools. A restored server may not serve users if a required certificate expired or an external route is missing. Inventory recovery prerequisites and test access from the alternate environment.

## Validate procedures and data

Recovery procedures should be accurate, ordered, and usable. Review command or console steps where relevant, but test them under controlled conditions. Check whether runbooks identify inputs, expected outcomes, error paths, decision points, and rollback. Procedures copied from an old environment can fail after architecture changes.

Data restoration requires a selected recovery point and integrity validation. Determine how teams prevent overwriting good data, reconcile transactions, and coordinate dependent systems. A replica may be current but contain corrupted changes. A backup may be valid but require lengthy transfer. Management should understand these tradeoffs for each scenario.

Restoration should include end-to-end testing. Confirm that applications start, identity and integrations work, records are consistent, monitoring is active, and business owners can perform priority transactions. Use safe test data or controls to avoid affecting customers. Define who accepts recovery and what evidence supports the decision.

## Exercise and maintain the DRP

Exercises should test plan objectives and realistic assumptions. A component restore, failover exercise, or coordinated scenario can reveal different weaknesses. Review scope, participants, constraints, timing, observed issues, and post-exercise actions. Where a live failover is too risky, table-top analysis can still test decision authority and dependencies, but its limits should be explicit.

In the scenario, an exercise should remove or simulate loss of the normal identity provider and ask responders to obtain controlled emergency access. It should verify monitoring and access records, then test the restoration sequence. Merely confirming that a sealed credential exists does not demonstrate that staff can retrieve and use it under pressure.

Plans should be updated after tests, incidents, and material change. Check ownership, review schedule, version history, distribution, and removal of obsolete copies. If a cloud provider changes recovery responsibilities or a system migrates regions, the DRP and contact information should be reviewed. Findings should have owners, due dates, and evidence of closure.

| Recovery evidence | Audit focus | Limitation to consider |
| --- | --- | --- |
| Runbook | Steps, prerequisites, owner | A current document may still be untested |
| Failover record | Defined alternate path operated | May omit business transaction validation |
| Restore evidence | Data was retrieved and loaded | Does not prove dependent services work |
| Emergency access review | Credentials are governed | May not prove availability during outage |
| Exercise action log | Gaps received ownership | Closure needs effectiveness evidence |

## Conclude on recoverability

Combine plan review with observations, technical evidence, exercise results, supplier information, and business validation. Confirm that procedures match architecture and that recovery targets are approved. Report unsupported assumptions, missing dependencies, and untested capabilities precisely. Avoid inferring disaster recovery effectiveness from a single successful infrastructure test.

For the hosting failure, management should resolve the identity dependency and demonstrate the alternate access path. It should also validate service recovery in the required sequence and retain evidence of emergency use. A recommendation can call for independent recovery credentials, controlled access procedures, and an exercise that proves both access and business restoration.

## Control the transition back to normal operations

Recovery plans should explain how responders decide that the primary environment is safe to use again. The decision may depend on cause removal, data reconciliation, security review, capacity, monitoring, and business acceptance. Switching back too early can reintroduce a fault or split transactions between environments. Staying on the alternate platform too long can exhaust its capacity or create licensing and support problems.

Review how teams preserve changes made during alternate operation. Identify the authoritative copy, transaction cutoff, reconciliation owner, and method to resolve conflicts. Sample an exercise or incident where systems operated in a degraded state. Confirm that the plan records who approved the transition, what validation occurred, and which unresolved risks remained.

:::exam-lens Test the path through failure
Assess recovery scope, authority, sequence, alternate capability, dependencies, access, data integrity, validation, and exercise follow-up. A plan must remain usable when ordinary services are unavailable.
:::
