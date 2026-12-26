---
id: cissp-l-7.9
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.9]
lang: en
title: "Understand and participate in change management processes"
summary: "How changes are requested, assessed, approved, tested, implemented, documented and reviewed, the types of change, the role of the change advisory board, and where security fits in each step."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_control
    title: "Configuration control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["configuration control"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management (NIST)"
    checked: 2026-11-25
    expect: ["configuration management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A Friday evening outage takes down an online retailer's checkout for three hours. The cause: a network engineer changed a firewall rule to help a developer test a new payment provider. The change was not recorded, nobody else reviewed it, it was made directly in production, and the old rule that protected the database was removed by mistake. When the engineer tried to undo it, he could not remember the exact previous setting. On Monday, the CIO asks the security and operations leads to explain how changes should be handled and how security takes part. The answer is a change management process that is fast enough to use and strict enough to matter.
:::

## What you need to know

### Why change management

Most outages and many security incidents follow a change. **Change management** makes changes visible, reviewed and reversible. NIST calls the related discipline **configuration control**: the process of controlling modifications to hardware, firmware, software and documentation so that systems are protected against improper modification before, during and after implementation. Security cares for two reasons: unreviewed changes can open holes, and unrecorded changes make it impossible to tell legitimate changes from an attacker's.

### The change process

| Step | What happens | Security role |
|---|---|---|
| Request | A requester describes the change, reason, systems affected, timing | Requests must be in the system; no "hallway changes" |
| Assess | Impact, risk, dependencies, resources, rollback plan | Security impact analysis for changes touching controls or data |
| Approve | The right authority approves based on risk | Security reviewer or CAB member for relevant changes |
| Test | Change tested in a non-production environment | Check controls still work; no new exposure |
| Schedule and communicate | Change window chosen; affected users informed | Avoid conflicts with security events or freezes |
| Implement | Change made by authorized staff, following the plan | Separation of duties: implementer is not the sole approver |
| Verify | Confirm the change worked and nothing broke | Verify security settings and monitoring |
| Document | Records updated: configuration, CMDB, diagrams | Baselines updated so drift detection stays accurate |
| Review | Post-implementation review, especially for failed or emergency changes | Lessons on security impact |

### Types of change

- **Standard changes**: low-risk, repeatable, pre-approved changes with a documented procedure, such as adding a user to a standard group or deploying a routine patch. They move fast.
- **Normal changes**: assessed and approved case by case, often by a **change advisory board (CAB)** for higher-risk items.
- **Emergency changes**: needed urgently to restore service or fix an active threat. They use a shortened approval path, often an emergency CAB of a few people, and are documented and reviewed afterward. Emergency does not mean unrecorded.

### The change advisory board

A CAB brings together operations, application owners, security, and business representatives to review significant changes. It checks risk, timing, resources and conflicts. A CAB should focus on risky changes; if it must approve every trivial change, people will bypass it.

### Security impact analysis

For changes that touch security-relevant parts of a system, a **security impact analysis** asks: does the change affect a control, expose a new interface, change data flows, alter access rights or require new monitoring? NIST SP 800-128 makes this a standard step of security-focused configuration management.

### Rollback plans

Every change needs a way back: a saved configuration, a snapshot, a previous version of the code, or a documented manual procedure. The plan includes a decision time: if the change is not working by then, roll back.

### Detecting unauthorized change

Change management works with configuration monitoring. File integrity monitoring, configuration drift detection and cloud audit logs show changes; comparing them with approved change records reveals unauthorized changes, which may be mistakes or attacks.

### Change management in DevOps

In automated pipelines, many controls move into the pipeline itself: changes are made as code, peer-reviewed in pull requests, tested automatically, approved by policy, and deployed with automatic rollback. The principles stay the same: visibility, review, testing and traceability.

### Metrics for change management

Useful measures show whether the process protects the business without slowing it down: the percentage of changes that caused incidents, the number of emergency changes compared with normal ones, the number of unauthorized changes detected, and the average time from request to implementation. A rising share of emergency changes often signals poor planning, while a long approval time pushes people to bypass the process.

## How it works in practice

### How the firewall change should have gone

```text
Request:   CHG-8812 allow payment provider test IPs to staging API (not production)
Assess:    security review notes: staging only; database rule must stay unchanged;
           rule expires in 14 days
Approve:   network lead + security reviewer (normal change, medium risk)
Test:      rule applied in staging firewall; developer confirms connectivity
Implement: Tuesday 19:00 window; engineer applies; second engineer checks the diff
Verify:    payment test works; scan confirms database not reachable from the internet
Document:  firewall rule baseline updated; rule has owner and expiry
Review:    none needed (successful, no incident)
Rollback:  saved configuration from before the change; restore command documented
```

### After the outage

The retailer adds automated detection: any firewall change without a matching ticket raises an alert to the SOC within minutes. Standard changes are expanded so routine work is fast, which removes the main excuse for bypassing the process.

:::predict A firewall update restored service during an outage, but its emergency ticket lacks the final rule set and the normal reviewer was unavailable. What should happen next?
The implementer should attach the actual configuration and outage evidence, identify the affected services, and request prompt retrospective review by the authorized owner. The team should compare the live rule with the minimum required access, remove any excess, and document follow-up actions and approval.
:::

A change record is useful only when it describes the real scope and gives reviewers enough information to make a decision. For the firewall change, the request should identify the business need, source and destination, service, owner, duration and systems that depend on the rule. The security impact review checks whether the proposed access is broader than required and whether logging can show its use. A test plan should name the expected result and the person who will verify it. A rollback plan must be practical under the same change window, with a known configuration version and authority to restore it. After implementation, compare the live configuration with the approved request and attach evidence. If an outage forces emergency action, record the reason and the actual change as soon as possible. A later review should check both service recovery and policy compliance. These steps make change governance a way to control risk while still allowing necessary work to proceed.

:::warning Common pitfalls
- **Unrecorded changes.** They cause outages and hide attacks.
- **No rollback plan.** Without the previous state, recovery takes hours.
- **CAB for everything.** Slow, bureaucratic processes get bypassed; use standard changes.
- **Emergency as an excuse.** Emergency changes still need records and review.
- **Ignoring security impact.** Changes to controls, access and data flows need a security look.
- **Not updating baselines and documentation.** Drift detection then flags approved changes or misses real ones.
:::

:::exam-lens Exam focus
- Put the change management steps in order and explain each.
- Distinguish standard, normal and emergency changes.
- Describe the CAB's role and security's role in change management.
- Explain security impact analysis and rollback planning.
- Relate change management to configuration management and detection of unauthorized change.
:::

## Summary

- Change management makes changes visible, reviewed, tested and reversible.
- Steps: request, assess, approve, test, implement, verify, document and review.
- Standard changes are pre-approved; normal changes are assessed; emergency changes are fast but still recorded.
- Security takes part through impact analysis, approvals and verification.
- Every change needs a rollback plan with a decision time.
- Compare detected changes with approved records to find unauthorized changes.
