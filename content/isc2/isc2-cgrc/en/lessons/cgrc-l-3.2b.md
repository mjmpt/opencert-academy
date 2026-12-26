---
id: cgrc-l-3.2b
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-3.2]
lang: en
title: "Control families in governance context: selection tradeoffs"
summary: "Program controls make technical controls durable. Access, audit and configuration must operate together. Recovery capability is part of control selection. Process evidence spans periods, not single snapshots. Exercises unite incident and contingency duties."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "SP 800-39, Managing Information Security Risk (NIST)"
    checked: 2026-12-10
    expect: ["managing information security risk"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["cis controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A compliance review shows strong technical controls and weak program controls. Workstations are encrypted, yet joiner and leaver tickets lack approvals. Logs exist, yet nobody reviews them. Backups run nightly, yet restoration has never been tested. Leadership asks why the assessment still found major gaps. The answer is that control families form a system: technical settings without governance, review and recovery processes fail as a program.
:::

## What you need to know

### Program and management controls carry the system

Families such as planning, risk assessment, program management and security assessment exist to govern the technical families. Policies, roles, training, continuous monitoring and improvement processes determine whether technical controls stay effective. Exam scenarios often pair a shiny technical capability with a missing process. Encryption without key management, logging without review and access control without lifecycle approvals all fail the same way.

Governance controls need owners and metrics too. Training completion without role based content quality measures attendance, not competence. Risk assessment processes without updates measure paperwork production. CGRC selection should include measurable process controls with review cycles. Assessors sample process evidence across periods, so one good month does not prove operation.

### Access, audit and configuration form an evidence chain

Account management, audit and configuration management work together. Accounts define who can act. Audit records preserve what happened. Configuration keeps systems in the approved state that makes both meaningful. Review processes connect the chain by checking privileges, reading logs and investigating drift. Selecting one link without the others creates blind spots that incidents exploit.

Tradeoffs appear in review depth and retention. Reviewing every log line is impossible, so risk based sampling and alert tuning matter. Retention balances investigation value against privacy and cost. Document triage rules, retention periods and escalation paths. Assessors test whether reviews happen and lead to action, not whether storage is infinite.

### Contingency and recovery complete the picture

Contingency planning, backups and recovery testing address availability harm that preventive controls cannot eliminate. A program that selects prevention without recovery accepts long outages silently. CGRC selection ties recovery objectives to impact analysis: recovery time and point objectives should reflect mission harm, then backups and exercises must prove them.

Incident response and contingency overlap during real events. Roles, communications and decision rights should be rehearsed together. Selecting controls from both families with joint exercises prevents plans that contradict each other under pressure. Tabletop results then feed corrective actions into the same register used for assessment findings.

### Families form a system, not a shopping list

The compliance review scenario describes a familiar imbalance. Encryption is deployed and backups run, while joiner approvals are missing, logs go unreviewed and restores are never tested. Leadership asks why major gaps remain after buying strong tools. The answer is structural: control families form an evidence and operations chain. Technical settings without lifecycle processes, review duties and recovery proof produce risk that assessments correctly report as open.

Program controls carry the system in a literal sense. Governance, planning and awareness controls assign owners, set review cycles and create the records that technical controls depend on. Without them, encrypted workstations accumulate orphan accounts and unreviewed logs. With them, the same technical estate produces approvable evidence. Selections that fund tools before process owners invert the dependency and predict the finding.

Access, audit and configuration belong together because assessors trace actions through them. Who was granted access, what the system logged about their actions, and whether configuration matched the approved baseline form one story. A break at any link weakens the whole claim. Selection records should map those links explicitly, with owners for approvals, review and drift correction, rather than listing families as independent purchases.

Contingency completes the picture by proving recovery rather than assuming it. Backup job success is an operational signal, not a restoration capability. Impact based recovery objectives, tested restores and exercised roles convert contingency from a binder into a demonstrated function. Exam options that test recovery earn credit over options that celebrate backup completion.

Objective 3.2 decision pattern: select from the baseline, apply overlays, tailor parameters to operating context, and route weakenings as deviations requiring senior risk acceptance. Select coherent families with dependencies mapped, because encryption without lifecycle, logging without review and backups without restore tests fail as sets. Approval packs state residual risk per deviation in mission terms, operating compensating controls, alternatives and enforceable conditions, signed by the role authorized to accept that harm.

Selection records should read like decisions, not catalogs. For each addition, removal and parameter, the record states the input that justified it, the authority that approved it and the evidence that will prove it operates. Assessors trace those three elements per requirement during planning, and gaps between them explain most selection findings. Teams that write selection records as decision logs pass planning reviews with narrower samples and fewer surprises.

## How it works in practice

Rebalance the control set so families form a coherent program.

1. Map current selections by family and mark missing process controls.
2. Add lifecycle approvals, log review duties and configuration monitoring.
3. Set contingency objectives from impact analysis and test restoration.
4. Link incident and contingency roles in one exercise schedule.
5. Track corrective actions to closure with effectiveness checks.

```text
FAMILY BALANCE REVIEW (excerpt)
Technical strengths: Disk encryption, endpoint detection, MFA rollout
Program gaps: Leaver approvals missing, log review unticketed
Corrections selected:
  IA/AC lifecycle approvals with monthly evidence sample
  AU review duty with alert triage SLA and weekly report
  CP restoration test quarterly, RTO 4 hours, RPO 1 hour
Owner: Security program manager, system owners accountable locally
Evidence: Tickets, review reports, restoration test records
```

Rebalance the set by family. Map current selections, mark missing process controls, add lifecycle approvals, log review duties and configuration monitoring, set contingency objectives from impact analysis, test restoration, and link incident and contingency roles in one exercise schedule. Track corrective actions to closure with effectiveness checks, not activity counts. The table names the failure signature of each family group, which turns the review into a checklist.

### Comparison

| Family group | Program job | Failure signature |
| --- | --- | --- |
| Program and planning | Governance and roles | Policies without owners or metrics |
| Access and audit | Who acted, provably | Encryption with orphan accounts |
| Configuration | Approved state maintained | Hardened images drift silently |
| Contingency | Recovery under harm | Backups never tested for restore |

When a stem lists impressive technical controls beside missing process records, resist the tool answer. The missing family is usually the finding. Strong CGRC responses fund owners, review cycles and recovery tests before additional tooling, because the assessment gap lives in the chain between tools.


### Case review and decision evidence

Control families work as a chain across governance and operations. Planning establishes owners and review cycles; access controls restrict actions; audit records make those actions observable; configuration management keeps approved settings in place; contingency planning tests whether essential services can recover. A weakness in one family can limit the value of the others. Encryption, for example, cannot compensate for orphan accounts that retain authorized access, while a backup inventory cannot prove that a service can be restored. The competing explanation in a constrained budget is to choose the family with the most visible technology and defer governance work. That produces devices and dashboards without a durable operating model. A more defensible sequence starts with ownership and scope, then implements foundational access, logging and configuration duties, and tests recovery with responsible staff. Evidence must cross family boundaries: a privileged change ticket should connect approval, account identity, configuration record and audit event. Metrics should expose exceptions and overdue actions, not merely count installed tools. Review the chain after organizational change or a failed recovery exercise. This teaches the assessor to evaluate a coherent operating system rather than score each family as an isolated purchase.

:::predict The depot reports encrypted backups and a current backup inventory, but its last restore exercise has no result and the operator role is vacant. Can leadership claim contingency controls are effective?
No. Inventory and encryption establish useful safeguards, but they do not demonstrate recovery capability or accountable operation. Assign an operator, run and record a scoped restore exercise, and track failures to closure before making an effectiveness claim.
:::

:::warning Common pitfalls
- Buying technical tools while process controls stay missing.
- Collecting logs with no named review duty or triage rules.
- Testing backups by job success instead of restoration.
- Measuring training attendance instead of role competence.
- Letting incident and contingency plans contradict each other untested.
:::

:::exam-lens Exam focus
- Select coherent families, not isolated technical controls.
- Name owners, metrics and review cycles for process controls.
- Connect access, audit and configuration as one evidence chain.
- Prove recovery objectives through restoration exercises.
:::

## Summary

- Program controls make technical controls durable.
- Access, audit and configuration must operate together.
- Recovery capability is part of control selection.
- Process evidence spans periods, not single snapshots.
- Exercises unite incident and contingency duties.
